# 测量与工具：benchmark、pprof、trace

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `P`）。

## 1. 基准测试

### 首选写法：`b.Loop`（Go 1.24+）

```go
var sink int // 包级变量，双保险

func BenchmarkParse(b *testing.B) {
	data := loadFixture(b) // setup 放循环外
	b.ReportAllocs()
	for b.Loop() {
		sink = Parse(data)
	}
}
```

官方博客说明了 `b.Loop` 的三个好处：

1. 阻止编译器删除循环体内的"无用"代码（DCE）；
2. 自动把 setup/cleanup 排除在计时之外（等价于内置 `ResetTimer`/`StopTimer`）；
3. 只调用基准函数一次，隐藏 ramp-up 过程，结果更稳定、更快。

约束：

- 一个基准函数里只能有一个 `b.Loop()` 循环。
- 每次迭代必须做同样的工作。
- 循环内若要排除造数据时间，用手动 `b.StopTimer()` / `b.StartTimer()`，且必须成对：只 Stop 不 Start，下一次 `b.Loop()` 会以 "B.Loop called with timer stopped" 失败。

```go
func BenchmarkSortInts(b *testing.B) {
	ints := make([]int, 10_000) // 固定规模，便于跨版本比较
	for b.Loop() {
		b.StopTimer()
		fillRandom(ints)
		b.StartTimer()
		slices.Sort(ints)
	}
}
```

### 旧写法（Go < 1.24）

```go
var sink int

func BenchmarkParse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = Parse(data) // 结果必须被使用
	}
}
```

### 子基准、并行与吞吐

```go
func BenchmarkEncode(b *testing.B) {
	for _, size := range []int{1 << 10, 1 << 20} {
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			data := make([]byte, size)
			b.SetBytes(int64(size)) // 输出 MB/s
			b.ReportAllocs()
			for b.Loop() {
				sink = Encode(data)
			}
		})
	}
}

func BenchmarkParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sink = Work()
		}
	})
}
```

### 运行与统计

```bash
go test ./pkg -run '^$' -bench 'BenchmarkParse' -benchmem -count 10 -cpu 1,4 > old.txt
# 修改后
go test ./pkg -run '^$' -bench 'BenchmarkParse' -benchmem -count 10 -cpu 1,4 > new.txt
benchstat old.txt new.txt
```

- 安装：`go install golang.org/x/perf/cmd/benchstat@latest`。
- `~` 表示差异不显著；看 geomean 与 p 值，通常 p < 0.05 才算有效。
- 样本至少 10 次；对差异敏感或接近噪声时用 20 次（官方编译器基准用法）；关注方差，必要时固定 CPU 频率、关闭后台任务。

### 基准常见坑

| 坑 | 现象 | 处理 |
|---|---|---|
| 结果没被使用 | sub-ns/op，明显不合理 | 赋给包级 `sink`；用 `b.Loop` |
| setup 计入计时 | ns/op 偏高 | `b.ResetTimer()` 或 `b.Loop` |
| 每次迭代造数据 | allocs/op 虚高 | 数据放循环外 |
| 基准共享可变状态 | 结果漂移 | 每轮重置 |
| 只跑一次 | 误判 | `-count` + benchstat |
| 测了 IO/网络 | 噪声巨大 | 隔离 IO 或用压测工具 |

> 经验：`0.5 ns/op` 往往意味着代码被优化掉了，不是真的这么快。

## 2. pprof

### 采集

```bash
go test -bench . -cpuprofile cpu.out -memprofile mem.out \
        -blockprofile block.out -mutexprofile mutex.out
go tool pprof -http=:0 cpu.out
```

### 看什么

- `top`：自身耗时；`top -cum`：累积耗时（定位调用链）。
- `list 正则`：源码行级成本；`peek 函数`：调用者/被调用者。
- `web`：调用图（需 Graphviz）；`-diff_base old new`：对比两次 profile。

### 选哪种 profile

| 问题 | Profile | 关键指标 |
|---|---|---|
| CPU 高 | CPU | 累积耗时、热点函数 |
| 分配多、GC 频繁 | heap | `alloc_space`、`alloc_objects` |
| 内存泄漏 | heap | `inuse_space`、`inuse_objects` |
| 锁竞争 | mutex | delay、contentions |
| goroutine 阻塞 | block | delay |
| goroutine 泄漏 | goroutine / goroutineleak（1.27+） | 数量与栈 |
| 调度/延迟抖动 | trace | 运行队列、GC、syscall |

```bash
go tool pprof -sample_index=alloc_space -http=:0 mem.out
go tool pprof -sample_index=inuse_space -http=:0 mem.out
```

需显式开启的 profile：

```go
runtime.SetBlockProfileRate(1)
runtime.SetMutexProfileFraction(1)
```

### goroutine 泄漏 profile（Go 1.27 GA）

`goroutineleak` 使用 GC 可达性判断"永远无法被唤醒"的 goroutine：

```bash
go tool pprof -http=:0 http://127.0.0.1:6060/debug/pprof/goroutineleak
```

它无法覆盖所有情况（例如阻塞原语仍可从全局变量或可运行 goroutine 的局部变量到达），但能发现大部分典型泄漏。

### 生产采样

```go
import _ "net/http/pprof"

go func() {
	log.Println(http.ListenAndServe("127.0.0.1:6060", nil))
}()
```

- 只监听本地/内网，加鉴权，绝不暴露公网。
- CPU：`curl -o cpu.pprof 'http://127.0.0.1:6060/debug/pprof/profile?seconds=30'`
- heap：`/debug/pprof/heap`；goroutine：`/debug/pprof/goroutine?debug=1`。
- 官方 Diagnostics 提醒：多个 profile 同时采集会互相干扰，一次只采一种。
- 例外：`trace` 与 CPU profiling 可以同时开启（CPU 采样点会作为带时间戳的事件写进 trace）；不要同时开 CPU + heap + mutex 等多个 pprof profile。
- 生产 profile 也是 PGO 的输入（见 `06-compiler-build.md`）。

## 3. 执行追踪与 Flight Recorder

```bash
go test -run '^$' -trace trace.out ./pkg
go tool trace trace.out
```

看：goroutine 调度、GC 事件、syscall 阻塞、并行度不足、锁竞争时间线。trace 不适合找 CPU 热点。

### Flight Recorder（Go 1.25+）

长驻服务无法预知何时出问题。Flight Recorder 把最近几秒的 trace 缓存在内存环形缓冲区，出错时再落盘：

```go
fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{
	MinAge:   200 * time.Millisecond, // 建议约为问题时间窗的 2 倍
	MaxBytes: 1 << 20,                // 1 MiB，限制内存
})
fr.Start()
defer fr.Stop()

start := time.Now() // 业务请求/健康检查的起点
if fr.Enabled() && time.Since(start) > 100*time.Millisecond {
	go func() {
		f, _ := os.Create("snapshot.trace")
		defer f.Close()
		fr.WriteTo(f)
	}()
}
```

- 繁忙服务大约每秒产生几 MB trace（官方博客举例约 10 MB/s），按需设置 `MaxBytes`。
- 典型用途：超时、健康检查失败、P99 毛刺的事后归因。
- 同一时刻只能有一个活动的 FlightRecorder（`NewFlightRecorder` 文档约束），与 `trace.Start` 可以并存。

## 4. GODEBUG 与运行时观测

```bash
GODEBUG=gctrace=1 ./app        # 每次 GC：堆大小、暂停、周期
GODEBUG=inittrace=1 ./app      # init 耗时与分配
GODEBUG=schedtrace=1000 ./app  # 每秒调度器状态
GODEBUG=checkfinalizers=1 ./app # 检查 finalizer/cleanup 问题（1.25+）
```

PowerShell：

```powershell
$env:GODEBUG="gctrace=1"; .\app.exe
```

运行时指标：`runtime/metrics`（低开销，适合持续导出）、`runtime.ReadMemStats`（会短暂 STW，不要高频调用）。

## 5. 逃逸与内联

```bash
go build -gcflags=-m=3 ./... 2>&1 | grep -E 'escapes|inline'
```

PowerShell：

```powershell
go build -gcflags=-m=3 ./... 2>&1 | Select-String -Pattern 'escapes|inline'
```

- `escapes to heap`：堆分配；`does not escape`：可栈分配。
- `can inline f with cost N`：可内联；超过预算（约 80 个 AST 节点）则不内联。
- `defer`、`recover`、`go` 会阻止内联；闭包与 `select` 在 Go 1.27 上可内联，旧版本更保守，以 `-m=2` 输出的理由为准。
- 想确认生成代码：`go build -gcflags=-S`，或 `go tool objdump -s 函数 二进制`。

## 6. 误读与陷阱

- **采样偏差**：heap profile 按 `runtime.MemProfileRate` 采样；没出现不等于没有。
- **内联改名**：热点函数被内联后 `list` 可能看不到原名；可用 `-gcflags=all=-l` 关闭内联复测。
- **GC 时间混入**：`runtime.mallocgc`、`runtime.gcAssistAlloc`、`runtime.gcBgMarkWorker` 占比高说明分配率是主因（经验阈值，非官方文档：mallocgc > 15%、gcAssistAlloc > 5%）。
- **单机单次**：30 秒 profile 不代表全天；跨实例采样后再合并。
- **双工具干扰**：CPU 与内存 profile 同时开会互相污染，分开采集。
