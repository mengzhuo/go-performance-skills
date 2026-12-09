# 数据结构、切片、字符串与布局

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `D`）。

## 1. 先算法，后常数

复杂度决定上限，常数因子决定差距。常见建议（go-perfbook）：

| 复杂度 | 建议 |
|---|---|
| O(1) | 不用担心（但注意常数） |
| O(log n) | 只有出现在循环里才需关注 |
| O(n) | 常态 |
| O(n log n) | 仍然很快 |
| O(n·m) / 二次 | 约束集合大小 |
| 指数/阶乘 | 数据量超过十几个就要警惕 |

替换数据结构往往比微优化收益大一个数量级。但也要注意" fancy 算法常数大"：n 通常很小，简单结构可能更快（Rob Pike 的规则 3/4）。

## 2. 改变数据，而不只是改代码

优化有两条路：改代码，或改数据的表示。后者常被忽略：

- **增加字段**：缓存链表长度、存父指针、存常用查询结果。
- **增加索引**：主键之外再建一个 map；用空间换查询时间。
- **查找表**：预计算小域结果（如 popcount 的 256 项表）。
- **压缩**：内存中保持压缩格式，按块解压；减少内存带宽与缓存压力。
- **重排数据**：按访问顺序排序，提升缓存与分支预测命中率。
- **AoS → SoA**：只遍历需要的字段时，列式布局显著减少无用加载。

这些都是空间换时间；先估算收益，再决定是否值得。

## 3. 切片

```go
out := make([]int, 0, n)     // 预分配
clear(buf)                   // Go 1.21+：先清空元素，断开指针引用
buf = buf[:0]                // 再复用（s[:0] 本身不清底层数组）
window := s[i:j:j]           // 三索引：限制容量，防 append 覆盖相邻数据
```

- `append` 扩容有摊销成本，但也会复制；容量已知就一次分配。
- 复用的切片若元素含指针，截断后旧元素仍被引用：在 `s = s[:0]` **之前** `clear(s)`，或显式置零。
- `slices` 包（Go 1.21+）：`Clone`、`Grow`、`Sort`、`Contains`、`Compact` 等，优先于手写循环。
- `range` 会复制元素；大结构体遍历用索引取地址，避免复制。
- 二维切片按行遍历（行优先）缓存更友好；跨行访问代价高。

## 4. 字符串与 []byte

- `string(b)` 与 `[]byte(s)` 都复制。
- 子串保留整个底层数组：`strings.Clone(s[a:b])`（Go 1.18）断开引用。
- 拼接：`strings.Builder` + `Grow`；不要 `+=`。
- 切分：`strings.Cut`（1.18）、`strings.CutLast`（1.27）只切一刀，避免 `Split` 分配切片。
- 比较忽略大小写：`strings.EqualFold`，不要 `ToLower` 后再比。
- 数字转换：`strconv` 比 `fmt` 快约一个量级。
- 零拷贝：`unsafe.String` / `unsafe.Slice`（1.20+）仅在生命周期严格可控时使用；底层字节不能被修改或提前回收。官方态度是"能不用就不用"。

```go
s, ok := strings.Cut(line, ":") // 比 SplitN 少一次分配
```

## 5. map

- 预设容量：`make(map[K]V, n)` 减少扩容与 rehash。
- key 用小而可比较的类型；string key 常见，但哈希与比较有成本。
- 删除不缩容：`clear(m)`（1.21+）或重建。
- key/value 均无指针时，GC 不扫描其底层数组，适合大块纯数据。
- 并发：
  - `sync.Map` 适合 key 集合稳定、读远多于写、或各 goroutine 操作不相交 key 的场景；
  - 其余用 `RWMutex + map`，通常更快更可控。
- 小集合（约 < 8）：线性扫描切片或 `switch` 可能快于 map。
- `maps` 包（1.21+）：`Clone`、`Copy`、`Equal`、`Keys` 等。

## 6. 结构体布局

- 字段顺序影响 padding：`unsafe.Sizeof` 验证；`fieldalignment`（x/tools）可提示重排。
- 但可读性优先：只对热点结构体、且 profile 证明内存/缓存是瓶颈时重排。
- 指针字段集中在前部，GC 扫描到最后一个指针即停止。
- 注意三种目标会冲突：GC 想指针集中、padding 想按大小排序、缓存想热字段相邻。先按 profile 判断主导因素；只有指针密集且 GC 成本显著时才做指针前移，否则以内存占用与访问局部性为准。
- 小结构体按值传递通常比指针更缓存友好；大结构体（> 若干 cache line）用指针避免复制。
- 空结构体 `struct{}` 不占空间，可用于集合值。

```go
type Bad struct {  // 32 bytes（示意）
	a bool   // 1 + 7 padding
	b int64
	c bool   // 1 + 7 padding
}

type Good struct {
	b int64
	a bool
	c bool
}                 // 16 bytes
```

## 7. 缓存与内存层次

- cache line 通常 64 字节；跨行访问、伪共享都会显著掉速。
- 指针追逐（链表、树、`[]*T`）破坏预取；连续数组 + 索引更友好。
- 热数据放一起，冷数据分离；避免"一个结构体里既有热字段又有冷字段"。
- 并发写不同字段但落在同一 cache line：用 padding 隔离（见 `04-concurrency.md`）。
- 数据量大时，先考虑"能否顺序访问"，再考虑常数优化。

## 8. 分支与调用

- 分支预测失败代价高：把最常见分支放前面；热循环内避免难以预测的条件。
- 无分支写法（查表、算术选择）有时更快，但可读性差，必须基准验证。
- 排序可同时改善缓存局部性与分支预测，即使算上排序时间也可能净赚。
- 函数调用开销靠内联消除；把热路径小函数拆出来有助于内联（见 `06-compiler-build.md`）。
- 接口调用是间接调用，难以内联；热路径可用泛型或具体类型替代，但需实测。

## 9. 反模式

- 用 map 当小型集合（< 8 个元素）。
- 用 `[]*T` 存大量小对象，造成指针追逐与 GC 压力。
- 在热循环里做字符串拼接、`fmt` 格式化、反射。
- 为"省内存"把所有字段塞进一个巨大 struct，导致缓存行浪费。
- 依赖 `append` 的扩容策略做容量规划。
- 用 `container/list` 替代切片（几乎总是更慢）。

## 10 库实践：缓存、哈希与反射

> 以下手段来自常见库的官方文档，按本文件主题归类；编号 `D25`–`D35`，出处见 [11-method-index.md](11-method-index.md)。

### 10.1 缓存的数据结构

- **无指针索引表**：bigcache 用 `map[uint64]uint32`（哈希→偏移），GC 不扫描索引；代价是不处理哈希碰撞（[bigcache](https://github.com/allegro/bigcache#how-it-works)）。
- **字节块存储**：条目存进大 `[]byte`，GC 只看到一个指针；值需自行序列化，更新/删除有额外成本（[bigcache](https://github.com/allegro/bigcache#how-it-works)）。
- **分片**：按 2 的幂分片降低锁竞争；分片数按并发调（[bigcache](https://github.com/allegro/bigcache)）。
- **环形缓冲**：freecache 用 ring buffer + 自建索引实现零 GC 开销；需预估容量，满时覆盖旧数据（[freecache](https://github.com/coocood/freecache)）。
- **TinyLFU 准入**：ristretto 判断新条目是否值得进入，避免缓存污染；计数约 12 bit/key（[ristretto](https://github.com/dgraph-io/ristretto#features)）。
- **SampledLFU 淘汰**：用采样近似 LRU，降低锁与元数据成本；命中率是近似最优（[ristretto](https://github.com/dgraph-io/ristretto#features)）。
- **批量与最终一致**：ristretto 的 Set 走缓冲，可能被丢弃（更新不丢），需 `Wait()`（[ristretto FAQ](https://github.com/dgraph-io/ristretto#faq)）。
- **请求合并**：groupcache 用 singleflight 合并同 key 的并发回源，只适合可合并的读（[groupcache](https://github.com/golang/groupcache)）。

### 10.2 哈希与反射

- **快速非加密哈希**：xxhash 用汇编实现，适合哈希表/校验和；不能抗碰撞攻击（[xxhash](https://github.com/cespare/xxhash)）。
- **元信息缓存**：validator 缓存结构体字段/tag 解析结果，避免每次校验重复反射；动态类型需清理缓存（[validator](https://github.com/go-playground/validator)）。
- **热路径去反射**：高频映射/校验改为代码生成或手写，反射只留冷路径（[go-perfbook（社区）](https://github.com/dgryski/go-perfbook)）。


## 11. 固定宽度记录：布局、环形缓冲与比较

以下是终端/网格类数据结构的通用方法。

### 11.1 固定宽度记录布局

- 用 unsafe.Sizeof/Offsetof 固定关键记录尺寸。
- 大字段和指针放前面，小 bool 放后面；用 fieldalignment 找 padding。
- 不要把变长 slice 放进每个记录；用固定容量 payload（例如 [8]rune）或外部池。
- 字段重排后必须同步所有依赖 offset 的汇编/SIMD kernel，并用 offset 测试固定。

    Sizeof(Record{}) == 40
    Offsetof(Pointer) == 0
    Offsetof(Payload) == 8

- ABI 结构体（系统调用、Win32 结构）不要参与重排。

### 11.2 环形缓冲

- 固定容量 + head/n，Push O(1)，不要整体搬移。
- 索引避免取模：

    pos := head + i
    if pos >= len(buf) {
        pos -= len(buf)
    }

  因为 i < n <= len(buf)，最多跨一次边界。不要为了 & mask 把容量取整到
  2 的幂，可能多占近一倍内存。
- Reset 只清 live 行，不遍历整个配置容量。
- 裁剪保留配置 limit，避免 reflow 后下一次 Push 重新分配。

### 11.3 判空：状态位优先，word/SIMD 次之

- 先找已经维护的 Blank/Valid/Empty 标志，O(1) 判断。
- 必须扫时，按记录布局做 64-bit word OR；注意 padding 和可选指针字段语义。
- 逐字段比较链（7 个条件）通常可被 word OR 替代。
- 反向扫描一般第一个记录就命中，SIMD 反而慢。

### 11.4 版本号比较而不是 hash

逐字段比较长链可以用精确版本号：

- 记录增加 Gen，修改时递增；新记录分配新 Gen。
- 比较时 Gen 非 0 且相等 → 直接相等；否则回退内容比较。
- 用 per-owner 非原子计数器，给不同 owner 独立高位基址，避免碰撞。

hash（wyhash/xxhash）只能快速判不等；判等仍需全量比较，除非接受碰撞。
维护 hash 还要覆盖所有修改点，成本不低于 Gen，且引入依赖。

### 11.5 不可变快照与 copy-on-write

大数组（例如 256 项调色板，1 KiB）不要每帧复制：

- 默认值用包级 singleton。
- 所有者存指针，修改时复制数组、替换指针（COW）。
- 快照保存指针；旧快照不受后续修改影响。
- 比较先比指针，不同再比值。
- 文档明确快照不可变；调用方要改就先 clone。

### 11.6 固定 map → switch/数组

- 静态模式表：switch + bool 字段，或固定数组 + index switch。
- 收益：无 map 分配、无哈希查找、支持性检查编译期化。
- 大静态表（100+ 项）保留 map 更易维护。
- 动态集合（缓存、订阅、链接）保留 map。
