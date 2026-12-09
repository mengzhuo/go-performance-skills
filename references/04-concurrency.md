# 并发：goroutine、锁与原子操作

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `C`）。

## 1. 并发成本

- goroutine 初始栈很小（KB 级），按需增长；创建/切换远低于 OS 线程，但**不是零成本**。
- 调度、channel、锁、内存屏障都有开销；并发度不是越高越好。
- IO 阻塞型任务可远高于 CPU 数；CPU 密集型以 `GOMAXPROCS` 为上限。

### GOMAXPROCS（Go 1.25 起容器感知）

- Go 1.25 在 Linux 上会考虑进程所在 cgroup 的 CPU 带宽限制，默认取逻辑 CPU 与限制的较小值；并在运行期周期性地更新。
- 手动设置 `GOMAXPROCS` 或调用 `runtime.GOMAXPROCS` 会关闭这两项自动行为。
- 可用 `GODEBUG=containermaxprocs=0`、`updatemaxprocs=0` 分别关闭；`runtime.SetDefaultGOMAXPROCS` 可恢复默认。
- 含义：容器里不再需要手动按 limit 设置 GOMAXPROCS，但压测结果要注明设置。

## 2. 有界并发与背压

不要"来一个任务起一个 goroutine"：

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(runtime.GOMAXPROCS(0) * 2) // IO 型可 >GOMAXPROCS；CPU 型按 GOMAXPROCS 设
for _, job := range jobs {
	job := job
	g.Go(func() error { return process(ctx, job) })
}
if err := g.Wait(); err != nil {
	return err
}
```

- `errgroup.SetLimit` 限制并发数；`semaphore.Weighted` 适合带权重的限流。
- Go 1.25+ 可用 `sync.WaitGroup.Go` 简化"启动 + 计数"。
- 必须有背压：有界队列 + 有界 worker；否则未处理任务会撑爆内存。

```go
var wg sync.WaitGroup
for _, job := range jobs {
	wg.Go(func() { process(job) }) // Go 1.25+
}
wg.Wait()
```

## 3. channel / mutex / atomic

| 场景 | 首选 |
|---|---|
| 传递数据所有权、生产者/消费者解耦 | channel |
| 多路等待（select） | channel |
| 保护共享状态、短临界区 | `sync.Mutex` / `RWMutex` |
| 单变量计数、标志、指针替换 | `atomic` |
| 只执行一次 | `sync.Once` / `OnceValue`（1.21+） |
| 去重并发相同请求 | `singleflight`（x/sync） |

读多写少的选择顺序：单变量用 `atomic`；map 且键集合稳定用 `sync.Map`；通用 map 用 `RWMutex + map`（详见 `03-data-structures.md`）。

- channel 本身有锁与调度开销；极短临界区用 mutex 往往更快。
- 无缓冲 channel 是同步交接；缓冲用于削峰，不是默认的性能选项。
- `select` + `default` 是非阻塞轮询，不要在热循环里空转。

## 4. 锁优化

- 临界区只放必要操作；不要在锁内做 IO、JSON、日志、外部调用。
- `RWMutex` 适合读多写少且读临界区很短；写者可能饥饿，高写比例用普通 Mutex。
- 高竞争 map 分片（sharded map）：按 key 哈希取 N 个锁之一。
- 减少共享：把"共享可变"变成"各自计算、最后合并"。
- 减少可变：用不可变快照 + 原子指针替换（`atomic.Pointer[T]`）。
- 用 mutex/block profile 量化竞争，不要凭感觉加锁。
- 固定锁顺序避免死锁；不要持锁调用外部代码。

```go
type Sharded struct {
	locks [32]sync.Mutex
	maps  [32]map[string]int
}

func (s *Sharded) Inc(k string) {
	i := hash(k) % 32
	s.locks[i].Lock()
	s.maps[i][k]++
	s.locks[i].Unlock()
}
```

## 5. 原子操作

```go
var counter atomic.Int64
counter.Add(1)

var cfg atomic.Pointer[Config] // 读多写少的配置热更新
cfg.Store(newCfg)
```

- Go 1.19+ 提供 `atomic.Int64`、`Bool`、`Pointer[T]`、`Value` 等类型。
- CAS 循环在高竞争时自旋，可能不如 mutex。
- 32 位平台上 64 位原子操作要求 8 字节对齐（放在结构体首字段）。
- `atomic.Value` 存不可变快照；存入类型必须一致。

## 6. 伪共享（false sharing）

两个 goroutine 高频写同一 cache line 的不同字段，会造成缓存行来回失效：

```go
type padded struct {
	n atomic.Int64
	_ [56]byte // 补足 64 字节 cache line（按平台调整）
}
```

- 先确认是伪共享（perf、trace、对比实验），再 padding。
- 常见的"分片计数器"如果不 padding，可能比单锁还慢。

## 7. context

- 用于取消、截止时间、请求域值；不要传业务依赖。
- 不要存进结构体；作为第一个参数显式传递。
- `WithTimeout` 会创建 Timer；循环内高频创建有成本。
- 所有可能阻塞的操作都要响应 `ctx.Done()`。

## 8. 泄漏与陷阱

| 陷阱 | 后果 | 处理 |
|---|---|---|
| Ticker 未 `Stop` | Timer 泄漏 | `defer ticker.Stop()` |
| `resp.Body` 未关闭/未读完 | 连接不复用 | 读完并 `Close` |
| 向无人接收的 channel 发送 | goroutine 永久阻塞 | `select` + `ctx.Done()` |
| goroutine 内 panic 未 recover | 进程崩溃 | 入口按需 recover |
| `WaitGroup` 按值传递 | `go vet` 报错 | 传指针 |
| 持锁启动 goroutine 并等待 | 死锁 | 先释放锁 |
| 循环变量捕获（Go < 1.22） | 都用最后一个值 | 1.22+ 已修复；旧版显式复制 |

Go 1.27+ 可用 `goroutineleak` profile 自动发现"永远阻塞"的 goroutine：

```bash
go tool pprof -http=:0 http://127.0.0.1:6060/debug/pprof/goroutineleak
```

第三方方案：`go.uber.org/goleak` 在测试中检查泄漏。

## 9. 测量

- 正确性：`go test -race -count=100 ./...`。
- 并发性能：`b.RunParallel` + `-cpu=1,4,8`。
- 阻塞与调度：`go tool trace`；锁竞争：mutex profile；阻塞：block profile。
- 延迟问题优先看 trace / flight recorder，而不是 CPU profile。

## 10. 反模式

- 无界 goroutine、无背压队列。
- 用 channel 传小数据却忽视其开销；用 mutex 保护一切。
- 在锁内做网络/磁盘 IO。
- 用 `time.After` 在循环里做超时（每次新建 Timer）。
- 依赖 `runtime.Gosched()` 修复竞态。
- 用 `sync.Map` 替代普通 map，却没有读多写少/键稳定的前提。

## 11 库实践：池、并发合并与限流

> 以下手段来自常见库的官方文档，按本文件主题归类；编号 `C19`–`C24`，出处见 [11-method-index.md](11-method-index.md)。

- **goroutine 池**：ants 复用固定容量 worker，避免无界创建与调度抖动；任务不保证顺序，池大小要调（[ants](https://github.com/panjf2000/ants)）。
- **预分配队列**：ants `WithPreAlloc` 预分配 ring buffer，减少扩容分配；仅大容量 + 长任务划算（[ants](https://github.com/panjf2000/ants#pre-malloc-goroutine-queue-in-pool)）。
- **非阻塞提交**：ants 池满时可降级而非阻塞；需定义拒绝策略（[ants](https://github.com/panjf2000/ants)）。
- **结构化并发**：conc 的 `pool`/`WaitGroup` 封装限制并发并聚合错误，仍是库层封装（[conc](https://github.com/sourcegraph/conc)）。
- **请求合并**：`singleflight` 把同一 key 的并发调用合并成一次，只适用于幂等读（[singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight)）。
- **令牌桶限流**：`x/time/rate` 平滑限流，避免每请求起定时器；突发与速率按业务调（[x/time/rate](https://pkg.go.dev/golang.org/x/time/rate)）。


## 12. RWMutex 的适用边界

RWMutex 不是 Mutex 的通用替代：

- 只有读多写少、读临界区足够长、确实有并发读时才可能划算。
- RWMutex 有 reader count 原子操作；短临界区、单 reader、写多场景通常更慢。
- 临界区内不要做 IO/网络/磁盘。
- 读路径返回快照时，要保证被读对象在 RLock 期间不被写。

案例判断：

| 锁 | 选择 | 原因 |
|---|---|---|
| 终端快照锁 | RWMutex | Snapshot 可并发，Write/Resize 独占 |
| 订阅表锁 | RWMutex | 读 subscribers 频繁，订阅变更少 |
| PTY 指针锁 | Mutex | 只做几次指针读取，临界区纳秒级 |
| 退出状态锁 | Mutex | 读取少，临界区极短 |

检查清单：

- [ ] 读路径真的比写路径频繁？
- [ ] 读临界区包含足以抵消 RWMutex 开销的工作？
- [ ] 是否可以先缩小锁范围，而不是换 RWMutex？
