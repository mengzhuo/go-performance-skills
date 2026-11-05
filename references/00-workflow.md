# 优化方法论：先决定要不要做

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `W`）。

## 1. 三个问题

在写任何"优化"代码前，按顺序回答（来自 go-perfbook）：

1. **必须做吗？** 能否删除、缓存、异步、批量，或改变需求？
2. **算法对吗？** 复杂度是否已经最优；有没有 O(n²)、重复解析、重复排序。
3. **实现够好吗？** 在正确算法下，再谈分配、布局、内联这些常数因子。

大多数"性能问题"止步于第 1 或第 2 问；直接跳到第 3 问是最常见的浪费。

## 2. 经济学与优先级

- 每项优化都有成本：代码复杂度、可读性、维护成本、对数据分布的隐含假设。
- **Amdahl 定律**：把只占 5% 时间的代码加速 2 倍，整体只快 2.5%。先找占比最大的部分。
- 从上到下优化：系统结构（缓存、批量、异步、协议）> 算法与数据结构 > 内存与布局 > 指令级技巧。
- 警惕"过早悲观化"：默认写出不浪费的代码（预分配、避免无谓复制、批量 IO），但不要为 3% 的收益牺牲可读性。
- 编译器每年都在进步；依赖"某写法一定快"的微观技巧会过期，必须复测。

## 3. 优化即重构

- 先有**正确性测试**（含 `-race`），再有**可复现基准**；两者缺一不可。
- 每项优化都编码了一个关于数据的假设（大小、分布、并发度），必须写进注释，最好写成测试。
- 保留旧实现或 golden 输出用于对照；无法对照时不要改。
- 一次只改一类；改完用 benchstat 判定，无显著收益就回退。

## 4. 目标要可度量

把目标写成可验证的形式：

| 类型 | 示例 |
|---|---|
| 吞吐 | 在 8 核上处理 10 万条/秒 |
| 延迟 | P99 < 50 ms @ 2000 rps |
| 内存 | 常驻堆 < 200 MiB；allocs/op < 3 |
| 启动 | 冷启动 < 300 ms |
| 成本 | 单请求 CPU 时间下降 30% |

- 微基准用 ns/op、B/op、allocs/op；服务用延迟分布（P50/P99/P999）与饱和度。
- 明确停止条件：收益进入噪声、复杂度超过维护预算、或瓶颈已转移到外部系统。

## 5. 七步工作流

1. **建立基线**：`go test -bench . -benchmem -count 10`，或生产 30 秒 profile + 指标。
2. **定位**：CPU profile →（若分配高）heap profile →（若延迟/调度）trace。
3. **隔离**：把热点抽成独立函数与基准，确保测的是同一件事。
4. **单点修改**：只改一个变量（分配、算法、锁、批次大小）。
5. **验证**：benchstat 对比，关注 ns/op、B/op、allocs/op 与 p 值。
6. **回归**：`go test -race ./...`、集成测试、真实流量回放。
7. **记录**：PR 写明基线、证据、改动、复测与回退方案。

## 6. 按层次选择手段

| 层次 | 典型手段 | 详见 |
|---|---|---|
| 系统 | 缓存、批量、异步、连接池、减少往返、背压 | 本文、`05-io-network.md` |
| 算法/数据 | 复杂度、索引、预处理、数据结构替换 | `03-data-structures.md` |
| 内存 | 预分配、复用、逃逸控制、指针密度、GC 调优 | `02-memory-gc.md` |
| 并发 | 并行度、锁分片、原子操作、流水线 | `04-concurrency.md` |
| IO/序列化 | 缓冲、批量、零拷贝、JSON v2、二进制格式 | `05-io-network.md` |
| 编译期 | 内联、BCE、PGO、SIMD/汇编、cgo | `06-compiler-build.md` |
| 依赖 | 库选型、替代实现、供应链 | `07-libraries.md` |

## 7. 何时不该优化

- 代码不在热路径，profile 也没有显示其成本。
- 一次性脚本、测试辅助代码、启动期代码。
- 收益在噪声范围内，或需要牺牲关键可读性。
- 瓶颈在数据库、网络、外部服务——改本地代码无效。
- 没有可复现的基准，无法证明改动有效。

## 8. 常见错误

| 错误 | 后果 | 纠正 |
|---|---|---|
| 没有 profile 就改 | 优化错对象 | 先测量 |
| 只跑一次基准 | 被噪声误导 | `-count` + benchstat |
| 只看 ns/op | 忽略分配与延迟 | 同时看 B/op、allocs/op、P99 |
| 把 GOGC 调大当解法 | 内存上涨，问题延后 | 降低分配率与存活堆 |
| 优化后不删旧路径 | 代码膨胀、双份维护 | 保留开关一个版本后删除 |
| 用合成负载做 PGO | 生产无收益 | 用真实生产 profile |

## 9. 冲突与取舍（出现矛盾时按此裁决）

| 冲突点 | 裁决 | 依据 |
|---|---|---|
| 标准库 vs 更快的库（`net/http` vs fasthttp、`encoding/json` vs sonic、`slog` vs zap） | 先 profile；只有标准库确为瓶颈才替换，并接受兼容性与维护成本 | [Diagnostics](https://go.dev/doc/diagnostics) · [Go 1.27](https://go.dev/doc/go1.27) |
| 容器感知 GOMAXPROCS vs 手动 `GOMAXPROCS=1` | 单进程容器交给运行时；只有"多进程按核分片"才手动设置，且接受自动更新被关闭 | [Go 1.25](https://go.dev/doc/go1.25) · [fasthttp](https://github.com/valyala/fasthttp#performance-optimization-tips-for-multi-core-systems) |
| CPU profile + trace 同时开 vs profile 互相干扰 | trace 与 CPU profiling 可同时（采样内嵌 trace）；CPU + heap + mutex 等 pprof 不要同时 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) · [Diagnostics](https://go.dev/doc/diagnostics) |
| `sync.Pool` 用 vs 不用 | 仅"创建贵、可重置、生命周期短"的对象池化；小对象与低竞争不用 | [sync.Pool](https://pkg.go.dev/sync#Pool) · [GC Guide](https://go.dev/doc/gc-guide) |
| 指针前移（GC）vs 紧凑布局（padding）vs 热字段相邻（缓存） | 按 profile 判断主导因素；只有指针密集且 GC 成本显著时才前移 | [GC Guide](https://go.dev/doc/gc-guide) |
| `RWMutex` vs `sync.Map` vs `atomic` | 单变量用 atomic；键集合稳定/读多写少用 sync.Map；通用 map 用 RWMutex+map | [sync](https://pkg.go.dev/sync) |
| 基准 `-count` 10 vs 20 | 10 起步；对差异敏感或接近噪声时用 20 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| `GOGC=off` vs 内存上限 | 设置了 `GOMEMLIMIT` 时，接近上限仍会触发 GC；`off` 不等于永久停 GC | [GC Guide](https://go.dev/doc/gc-guide) |
| `WriteTimeout` vs 流式响应 | SSE/WebSocket/长轮询单独放宽或禁用写超时，不能照搬短超时 | [net/http](https://pkg.go.dev/net/http#Server) |
| `-m=2` vs `-m=3` | `-m=2` 看内联拒绝原因；`-m=3` 看更细的决策与内联体 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) |
| `encoding/json` v1 vs v2 严格性 | v1 API 行为保持兼容；严格默认只属于 v2 API | [Go 1.27](https://go.dev/doc/go1.27) |
| qemu/模拟器数据 vs 真机调优 | qemu 只验正确性；性能结论必须来自目标硬件与真实负载，缺真机先向用户索取 | [QEMU](https://www.qemu.org/) · [gomote](https://pkg.go.dev/golang.org/x/build/cmd/gomote) |
