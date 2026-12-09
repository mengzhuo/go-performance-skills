# 来源索引

优先阅读官方文档；社区资料用于补充方法与经验，结论需自行验证。

> 完整的方法→链接映射（每条优化方法一行，机器可读）见 [11-method-index.md](11-method-index.md)。

## 官方：语言与风格

| 主题 | 链接 |
|---|---|
| Effective Go | https://go.dev/doc/effective_go |
| Go Code Review Comments | https://go.dev/wiki/CodeReviewComments |
| Go 语言规范 | https://go.dev/ref/spec |
| Go 内存模型 | https://go.dev/ref/mem |
| Go Modules 参考 | https://go.dev/ref/mod |
| Go 官方风格指南（Google） | https://google.github.io/styleguide/go/ |

## 官方：性能与诊断

| 主题 | 链接 |
|---|---|
| Diagnostics（工具总览） | https://go.dev/doc/diagnostics |
| A Guide to the Go Garbage Collector | https://go.dev/doc/gc-guide |
| Compiler And Runtime Optimizations | https://go.dev/wiki/CompilerOptimizations |
| Profile-guided optimization (PGO) | https://go.dev/doc/pgo |
| Profiling Go Programs | https://go.dev/blog/profiling-go-programs |
| More predictable benchmarking with testing.B.Loop | https://go.dev/blog/testing-b-loop |
| The Green Tea Garbage Collector | https://go.dev/blog/greenteagc |
| Flight Recorder in Go 1.25 | https://go.dev/blog/flight-recorder |
| Data Race Detector | https://go.dev/doc/articles/race_detector |
| runtime/pprof | https://pkg.go.dev/runtime/pprof |
| net/http/pprof | https://pkg.go.dev/net/http/pprof |
| runtime/trace | https://pkg.go.dev/runtime/trace |
| benchstat | https://pkg.go.dev/golang.org/x/perf/cmd/benchstat |
| testing 包（Benchmark / B.Loop） | https://pkg.go.dev/testing |

## 官方：版本说明（性能相关）

| 版本 | 关键变化 | 链接 |
|---|---|---|
| Go 1.24 | `testing.B.Loop` | https://go.dev/doc/go1.24 |
| Go 1.25 | 容器感知 GOMAXPROCS、Flight Recorder、`testing/synctest`、实验性 Green Tea | https://go.dev/doc/go1.25 |
| Go 1.26 | Green Tea 默认、cgo 开销 -30%、更多切片栈分配、`new(expr)` | https://go.dev/doc/go1.26 |
| Go 1.27 | `encoding/json/v2`、size-specialized malloc、`goroutineleak` profile、实验性 SIMD | https://go.dev/doc/go1.27 |

## 官方：数据结构与内存

| 主题 | 链接 |
|---|---|
| Go Slices: usage and internals | https://go.dev/blog/slices-intro |
| Arrays, slices (and strings): The anatomy of 'append' | https://go.dev/blog/slices |
| Strings, bytes, runes and characters in Go | https://go.dev/blog/strings |

## 官方 GitHub 仓库（维护者方法）

| 文件/仓库 | 内容 |
|---|---|
| [`golang/go/src/cmd/compile/README.md`](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) | 编译流程、`GOSSAFUNC`、`-d=ssa/*` 调试开关、benchstat/toolstash/perflock 验证 |
| [`golang/go/src/cmd/compile/internal/ssa/README.md`](https://github.com/golang/go/blob/master/src/cmd/compile/internal/ssa/README.md) | SSA pass 模型、`GOSSAFUNC` 指定 pass、rewrite rules |
| [`golang/go/src/runtime/HACKING.md`](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) | G/M/P、按 P 分片、原子操作纪律、trace/flight recorder/debuglog |
| [`golang/go/src/cmd/compile/internal/inline/inl.go`](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) | 内联预算 80、大函数 20、PGO 2000、闭包限制 |
| [`golang/go/test/codegen/`](https://github.com/golang/go/tree/master/test/codegen) | 编译器优化清单（汇编正则断言）与运行方式 |
| [`golang/perf`](https://github.com/golang/perf) | benchstat、benchfilter、benchsave、benchfmt/benchmath |
| [`golang/benchmarks`](https://github.com/golang/benchmarks) | macro-benchmarks：sweet、garbage、gc_latency、http、json 等；bent |
| [Go 执行追踪（2024）](https://go.dev/blog/execution-traces-2024) | trace 开销 1–2%、分段、flight recorder、trace reader API |
| [benchmark format 设计](https://github.com/golang/proposal/blob/master/design/14313-benchmark-format.md) | 基准输出格式与工具生态 |

## 官方：架构与平台

| 主题 | 链接 |
|---|---|
| 环境变量（`GOARM64`/`GORISCV64`/`GOAMD64`/`GOWASM`） | https://go.dev/doc/install/source#environment |
| 构建约束与 feature tags（`amd64.v2`、`arm64.v8.x`、`riscv64.rva20u64`） | https://pkg.go.dev/cmd/go#hdr-Build_constraints |
| 各架构最低要求 | https://go.dev/wiki/MinimumRequirements |
| CPU 特性检测（arm64/riscv64/x86） | https://pkg.go.dev/golang.org/x/sys/cpu |
| Go 内存模型 | https://go.dev/ref/mem |
| `os.Getpagesize` | https://pkg.go.dev/os#Getpagesize |
| gomote（Go 团队真机调度） | https://pkg.go.dev/golang.org/x/build/cmd/gomote |

## OS / 内核

| 主题 | 链接 |
|---|---|
| io_uring 总览 | https://man7.org/linux/man-pages/man7/io_uring.7.html |
| io_uring_setup / register | https://man7.org/linux/man-pages/man2/io_uring_setup.2.html |
| sendfile / splice / copy_file_range | https://man7.org/linux/man-pages/man2/sendfile.2.html · https://man7.org/linux/man-pages/man2/splice.2.html |
| MSG_ZEROCOPY | https://docs.kernel.org/networking/msg_zerocopy.html |
| AF_XDP（内核文档） | https://docs.kernel.org/networking/af_xdp.html |
| DMA-API（内核文档） | https://docs.kernel.org/core-api/dma-api.html |
| VFIO（用户态设备） | https://docs.kernel.org/driver-api/vfio.html |
| mmap / madvise | https://man7.org/linux/man-pages/man2/mmap.2.html |
| O_DIRECT | https://man7.org/linux/man-pages/man2/open.2.html |
| THP（透明大页） | https://docs.kernel.org/admin-guide/mm/transhuge.html |
| NUMA | https://man7.org/linux/man-pages/man7/numa.7.html |
| strace / perf / bpftrace | https://strace.io/ · https://perf.wiki.kernel.org/ · https://github.com/bpftrace/bpftrace |

## 官方：依赖与安全

| 主题 | 链接 |
|---|---|
| Go Vulnerability Management | https://go.dev/doc/security/vuln/ |
| govulncheck | https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck |
| Go 漏洞数据库 | https://vuln.go.dev |
| pkg.go.dev | https://pkg.go.dev |
| Go 模块索引 | https://index.golang.org |
| Go 官方项目列表 | https://go.dev/wiki/Projects |

## 社区：方法与经验

| 资源 | 说明 | 链接 |
|---|---|---|
| go-perfbook（Damian Gryski） | 系统性的 Go 性能优化手册：三问、数据/算法变更、GC、并发、汇编 | https://github.com/dgryski/go-perfbook |
| High Performance Go Workshop（Dave Cheney） | 基准、pprof、逃逸、GC 的经典工作坊 | https://github.com/davecheney/high-performance-go-workshop |
| 100 Go Mistakes | 常见错误与性能陷阱（书/站点） | https://100go.co/ |
| Uber Go Style Guide | 工程实践与可读性约定 | https://github.com/uber-go/guide |
| Go Performance Dashboard | 官方基准追踪 | https://perf.golang.org |
| gotraceui | 执行追踪可视化 | https://gotraceui.dev |
| awesome-go | 常见库分类清单（选库入口） | https://github.com/avelino/awesome-go |
| deps.dev | 依赖、许可证与漏洞 | https://deps.dev |
| OSV | 开源漏洞数据库 | https://osv.dev |

## 版本说明

- 基线 Go 1.24+；当前稳定版为 Go 1.27（2026-08）。只在 1.25/1.26/1.27 成立的结论已就地标注。
- 版本相关结论以官方 release notes 为准；性能结论随版本与硬件变化，升级后重跑关键基准与 PGO profile。
- 2026-12 复核：命令与示例在 Go 1.27.4 上验证；1.24–1.26 的差异按各版本 release notes 标注。
