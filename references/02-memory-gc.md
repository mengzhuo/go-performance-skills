# 内存、分配与 GC

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `M`）。

## 1. 成本模型

一次堆分配的代价不止"分配"：

```text
总成本 ≈ 分配器成本 + 初始化 + GC 标记/扫描 + 缓存局部性下降
```

- **降低分配率**通常比调 GC 参数更有效；**降低存活堆**决定单次 GC 成本。
- 指针越多，GC 扫描越重；指针越分散，缓存越差。
- Go 1.26 起 Green Tea GC 默认启用，标记阶段按页扫描，缓存局部性更好（见第 6 节）。

## 2. 逃逸分析

### 常见逃逸原因

- 返回局部变量的指针；
- 赋值给接口（装箱）；
- 被会逃逸的闭包捕获；
- 存入全局变量，或经指针存入 map/slice；
- 大小在运行时确定（`make([]T, n)` 中 n 非常量）；
- 发送到 channel。

### 检查

```bash
go build -gcflags=-m=3 ./...
```

- `escapes to heap`：堆分配；`does not escape`：可栈分配。
- 返回指针不一定逃逸：若函数被内联，对象仍可能留在栈上。以编译器输出为准。
- 内联会改变逃逸结果：小函数拆出来常能同时获得内联与栈分配。

### 改进方向

- 小结构体按值返回、按值传参；
- 调用方提供缓冲：`func AppendTo(dst []byte, v T) []byte`；
- 热路径避免 `any`；
- 减少不必要的指针字段；
- 用固定大小数组替代运行时长度切片（可行时）。

不要为了"看起来不逃逸"而扭曲 API；先测量，再改。

## 3. 减少分配的手段

| 手段 | 适用场景 | 注意 |
|---|---|---|
| 预分配 `make([]T, 0, n)` | 已知上限 | 预估过大浪费内存 |
| 复用缓冲 | 循环内反复构造 | 含指针时先 `clear(s)` 再 `s = s[:0]`；`s[:0]` 只改长度，不清底层数组 |
| `strings.Builder` + `Grow` | 字符串拼接 | 不要 `+=` |
| `strconv` | 数字/字符串转换 | 比 `fmt` 快一个量级 |
| 传入缓冲的 API | 库/热路径 | 牺牲部分易用性 |
| `sync.Pool` | 临时对象（大缓冲、编码器） | GC 会清空，取回必须重置 |
| 错误变量/结构化错误 | 热路径错误返回 | 避免每错误一次分配 |
| 对象内联（值字段） | 小对象 | 复制成本 vs 指针成本 |

### sync.Pool 正确用法

```go
var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func handle() {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset() // 必须：Pool 不保证干净
	defer bufPool.Put(buf)
	// use buf
}
```

- Pool 不是缓存：任意 GC 都可能清空；不要依赖命中率。
- 适合"创建贵、生命周期短、可重置"的对象；小对象反而可能更慢。
- `sync.Pool` 的实现细节会随版本变化，但"可能被清空、取回需重置"的语义不变。

## 4. 指针密度与 GC 扫描

- **无指针的切片/map 底层数组不被 GC 扫描**（CompilerOptimizations）。大块纯数据（`[]byte`、`map[[32]byte]struct{...}`）对 GC 几乎无压力。
- 指针字段集中在结构体前部：GC 扫描到最后一个指针即停止（官方 GC Guide 建议，仅在 GC 成本显著时采用）。
- 用索引代替指针（`[]T` + `int32` 索引）可降低扫描量与缓存压力，代价是类型安全性下降。
- 链表/树等指针密集结构对 GC 最不友好；能扁平化就扁平化。

## 5. GC 调优

### 先做减法

1. 降低分配率（第 3 节）；
2. 降低存活堆（释放大缓存、断开长生命周期引用）；
3. 最后才调参数。

### GOGC

```text
Target heap = Live heap + (Live heap + GC roots) × GOGC / 100
```

- 默认 `GOGC=100`：堆增长到存活堆约 2 倍触发 GC。
- 翻倍 GOGC ≈ 堆开销翻倍、GC CPU 约减半；反之亦然。
- 运行时调整：`debug.SetGCPercent`。

### GOMEMLIMIT（Go 1.19+）

- 设置 Go 运行时可用内存的**软上限**，适合容器/有限内存环境。
- 与 GOGC 配合：GOGC 控制频率，GOMEMLIMIT 防止超限。
- 运行时调整：`debug.SetMemoryLimit`。
- 不要再用 ballast 技巧，GOMEMLIMIT 已覆盖该场景。

```go
debug.SetMemoryLimit(1 << 30) // 1 GiB 软上限
```

### 观测

```bash
GODEBUG=gctrace=1 ./app
```

关注：GC 周期频率、堆大小、STW 暂停、GC CPU 占比。若 `runtime.gcAssistAlloc` 在 CPU profile 中占比高，说明分配速度超过 GC 处理能力——优先降分配。

### 何时可以关 GC

- 仅限短生命周期批处理、内存充足、进程即将退出的场景：`GOGC=off`。
- 注意：`GOGC=off` 不等于永久停 GC——若设置了 `GOMEMLIMIT`，接近上限时仍会触发 GC。
- 长驻服务不要关闭 GC。

## 6. Green Tea GC（Go 1.25 实验，1.26 默认）

- 核心变化：**按页扫描而不是按对象**，把同一页上的对象集中处理，提升缓存命中并支持向量化。
- 官方数据：GC CPU 时间常见下降约 10%，部分负载可达 40%。
- 对"对象大小规则、图结构相似"的堆更有效；页上只有单个对象可扫描的负载可能不受益（实现有特例兜底）。
- 使用方式：Go 1.26+ 默认启用；需要关闭时 `GOEXPERIMENT=nogreenteagc` 构建。
- **对应用代码无 API 变化**；升级后应重跑 GC 相关基准与延迟指标。

## 7. 编译器带来的免费改进

- **切片底层数组栈分配**（Go 1.25/1.26 扩大范围）：更多局部切片不再堆分配。若使用 `unsafe` 越界引用，可能暴露潜在 bug。
- **size-specialized malloc**（Go 1.27）：小于 80 字节的分配最多快约 30%，整体约 1%，二进制增大约 60 KB；`GOEXPERIMENT=nosizespecializedmalloc` 可关闭（计划 1.28 移除）。

升级 Go 版本后，先复测再决定是否保留手写优化。

## 8. 内存泄漏排查

| 现象 | 检查 | 常见原因 |
|---|---|---|
| `inuse_space` 持续上涨 | heap profile | 全局缓存无上限、map 只增不减 |
| goroutine 数上涨 | goroutine profile / `goroutineleak` | 阻塞在 channel、未取消的 context |
| 堆不降但分配正常 | 保留链 | 子切片/子串持有大数组 |
| 周期性好几次 GC 才回收 | finalizer/cleanup | 引用链过长 |

- map 删除不缩容：清理后重建，或 `clear(m)`（Go 1.21+）。
- 子串/子切片会保留底层数组：`strings.Clone`、`slices.Clone`，或复制到新缓冲。
- Go 1.27+ 可用 `goroutineleak` profile 自动发现"永远阻塞"的 goroutine。

## 9. 分配改造清单

| 代码模式 | 问题 | 改法 |
|---|---|---|
| 循环内 `fmt.Sprintf` | 格式化 + 分配 | `strconv`、`strings.Builder` |
| 循环内无预分配 `append` | 多次扩容复制 | `make(..., 0, n)` |
| `[]byte(s)` 反复转换 | 每次复制 | 统一类型；必要时零拷贝（严格约束） |
| 返回 `any` | 装箱 | 泛型或具体类型 |
| 闭包捕获大对象 | 整体逃逸 | 只捕获必要字段 |
| 每个请求新建 buffer | 分配 + GC | `sync.Pool` |
| 大 map 反复增删 | 不缩容、rehash | 定期重建或分片 |


## 10. 长生命周期缓冲的复用

固定容量行缓冲、scrollback、历史记录这类结构，释放后立刻重建会造成大块分配/GC 抖动。

方法：

1. **清空但保留容量**：清历史只清逻辑行，保留 ring 的 buf 和 limit；下次填充不再 make。
2. **回收记录切片**：被淘汰/裁剪的行 Cells 放入 spare 池；不要直接交给 GC。
3. **显式释放 API**：需要真正归还内存时调用 Release；不要假设 Clear 一定释放。
4. **字节预算用无分配长度**：逐行 rowText 会造字符串；用 rowByteLen 只统计 UTF-8 长度。
5. **裁剪回调**：Truncate/KeepLast 接收 drop 回调，调用方决定回收还是释放。

验证方式：

- 断言 Clear 前后 ring capacity 不变。
- 用 testing.AllocsPerRun 包住"清空 + 重填"循环，目标 0 allocs/op。
- 用 ESC 清历史的路径必须和 API Clear 走同一实现，否则其中一个仍会整块释放。

反模式：

- Clear 里 buf = nil、limit = 0。
- 裁剪时只置 Row{}，Cells 丢失。
- 为了保留容量无限增长 spare 池，却没有显式释放入口。
