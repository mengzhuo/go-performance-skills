# 方法索引：每条优化方法及其参考链接

本文件是 `00`–`10` 各参考文件中优化方法的**机器可读映射**：每条方法一行，包含编号、要点与参考链接。ID 前缀对应文件名（`W`=00 方法论，`P`=01 测量，`M`=02 内存，`D`=03 数据结构，`C`=04 并发，`I`=05 IO，`K`=06 编译期，`L`=07 依赖，`R`=08 审查，`G`=10 官方团队）。

引用约定：

- 每条方法至少给出一个官方或权威链接；社区来源在链接文本中标注「社区」。
- 链接指向方法所在文档或源码位置；版本相关条目标注最低 Go 版本。
- 其他 skill 可直接读取本表，按 ID 或前缀取用，无需解析正文。

## 00 方法论（`00-workflow.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| W01 | 优化三问 | 必须做/算法/实现 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| W02 | Amdahl 定律 | 先优化占比最大的部分 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| W03 | 自上而下 | 系统 > 算法 > 实现 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| W04 | 避免过早悲观化 | 默认不写浪费代码 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| W05 | 优化即重构 | 测试 + 基准 + 记录假设 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| W06 | 目标可度量 | P99/吞吐/分配量化 | [Diagnostics](https://go.dev/doc/diagnostics) |
| W07 | 七步工作流 | 基线→定位→隔离→改→验证→回归 | [Diagnostics](https://go.dev/doc/diagnostics) |
| W08 | 知道何时停止 | 收益递减与复杂度成本 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| W09 | 不用 GOGC 掩盖分配 | 先降分配率 | [GC Guide](https://go.dev/doc/gc-guide) |
| W10 | 冲突裁决 | 标准库/手动/布局等取舍 | [Diagnostics](https://go.dev/doc/diagnostics) · [GC Guide](https://go.dev/doc/gc-guide) |

## 01 测量（`01-profiling.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| P01 | `testing.B.Loop` | Go 1.24+，防 DCE、自动计时 | [Go 博客](https://go.dev/blog/testing-b-loop) · [Go 1.24](https://go.dev/doc/go1.24) |
| P02 | `b.N` + sink | 旧版本基准写法 | [testing](https://pkg.go.dev/testing#B) |
| P03 | `ReportAllocs`/`-benchmem` | 观察 B/op、allocs/op | [testing](https://pkg.go.dev/testing#B.ReportAllocs) |
| P04 | 子基准与 `SetBytes` | 多规模、吞吐单位 | [testing](https://pkg.go.dev/testing#B.Run) |
| P05 | `RunParallel`/`-cpu` | 并发基准与并行度 | [testing](https://pkg.go.dev/testing#B.RunParallel) |
| P06 | `-count` + benchstat | 官方建议 `-count=20` | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| P07 | 统计显著性 | p 值与 geomean | [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) |
| P08 | pprof 采集 | CPU/heap/block/mutex | [Diagnostics](https://go.dev/doc/diagnostics) · [runtime/pprof](https://pkg.go.dev/runtime/pprof) |
| P09 | `top -cum`/`list`/`peek` | 文本视图定位热点 | [Profiling Go Programs](https://go.dev/blog/profiling-go-programs) |
| P10 | heap 四视图 | alloc/inuse × space/objects | [GC Guide](https://go.dev/doc/gc-guide) |
| P11 | `-diff_base` 剖面对比 | 比较两次 profile | [pprof 文档](https://github.com/google/pprof/blob/main/doc/README.md) |
| P12 | 开启 block/mutex | `SetBlockProfileRate` 等 | [Diagnostics](https://go.dev/doc/diagnostics) |
| P13 | `goroutineleak` profile | Go 1.27 GA | [Go 1.27](https://go.dev/doc/go1.27) |
| P14 | 生产 `net/http/pprof` | 本地/内网 + 鉴权 | [net/http/pprof](https://pkg.go.dev/net/http/pprof) |
| P15 | 执行追踪 | 调度/阻塞/GC 时间线 | [runtime/trace](https://pkg.go.dev/runtime/trace) · [Diagnostics](https://go.dev/doc/diagnostics) |
| P16 | Flight Recorder | Go 1.25，事后抓 trace | [Go 博客](https://go.dev/blog/flight-recorder) |
| P17 | `GODEBUG=gctrace` 等 | gctrace/inittrace/schedtrace | [Diagnostics](https://go.dev/doc/diagnostics) |
| P18 | `-gcflags=-m=3` | 逃逸与内联决策 | [GC Guide](https://go.dev/doc/gc-guide) · [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| P19 | `GOSSAFUNC` | 逐 pass 查看 SSA | [SSA README](https://github.com/golang/go/blob/master/src/cmd/compile/internal/ssa/README.md) |
| P20 | `-d=ssa/check_bce` | 边界检查调试 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| P21 | trace + CPU profile | 采样事件进 trace | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| P22 | `debuglog` | 运行时低开销日志 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |

## 02 内存与 GC（`02-memory-gc.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| M01 | 分配成本模型 | 分配 + GC 扫描 + 缓存 | [GC Guide](https://go.dev/doc/gc-guide) |
| M02 | 逃逸原因 | 返回指针/装箱/闭包等 | [GC Guide](https://go.dev/doc/gc-guide) |
| M03 | `-gcflags=-m=3` | 查看逃逸结果 | [GC Guide](https://go.dev/doc/gc-guide) |
| M04 | 预分配 slice/map | `make(..., 0, n)` | [Go 切片博客（社区）](https://go.dev/blog/slices) |
| M05 | 复用缓冲 + `clear` | 防指针残留 | [builtin clear](https://pkg.go.dev/builtin#clear) |
| M06 | `strings.Builder` | 避免反复拼接 | [strings](https://pkg.go.dev/strings#Builder) |
| M07 | `strconv` 替代 `fmt` | 少一次格式化分配 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| M08 | `sync.Pool` | 临时对象，取回重置 | [sync](https://pkg.go.dev/sync#Pool) · [GC Guide](https://go.dev/doc/gc-guide) |
| M09 | 错误变量/结构化错误 | 减少错误路径分配 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| M10 | 降低指针密度 | 无指针对象不被扫描 | [Compiler Optimizations](https://go.dev/wiki/CompilerOptimizations) |
| M11 | 指针字段前移 | GC 扫到最后一个指针 | [GC Guide](https://go.dev/doc/gc-guide) |
| M12 | GOGC 目标公式 | 存活堆 × GOGC | [GC Guide](https://go.dev/doc/gc-guide) |
| M13 | `GOMEMLIMIT` | Go 1.19+ 软内存上限 | [GC Guide](https://go.dev/doc/gc-guide) |
| M14 | `gctrace` | 观察周期/堆/暂停 | [Diagnostics](https://go.dev/doc/diagnostics) |
| M15 | Green Tea GC | Go 1.26 默认，按页扫描 | [Go 博客](https://go.dev/blog/greenteagc) · [Go 1.26](https://go.dev/doc/go1.26) |
| M16 | 切片底层栈分配 | Go 1.25/1.26 扩大范围 | [Go 1.25](https://go.dev/doc/go1.25) |
| M17 | size-specialized malloc | Go 1.27，<80B 更快 | [Go 1.27](https://go.dev/doc/go1.27) |
| M18 | map 不缩容 | 重建或 `clear` | [Go maps 博客（社区）](https://go.dev/blog/maps) |
| M19 | finalizer/cleanup 注意 | 链长、可达性 | [GC Guide](https://go.dev/doc/gc-guide) |
| M20 | 子串/子切片保留 | `Clone` 断引用 | [strings.Clone](https://pkg.go.dev/strings#Clone) |

## 03 数据结构（`03-data-structures.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| D01 | 复杂度优先级 | 先算法后常数 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D02 | 增强数据结构 | 额外字段/索引/缓存 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D03 | 查找表/压缩 | 空间换时间 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D04 | AoS → SoA | 只读所需字段 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D05 | 排序提升局部性 | 缓存与分支预测 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D06 | 三索引切片 | `s[i:j:k]` 限容量 | [Go 切片博客](https://go.dev/blog/slices-intro) |
| D07 | `clear` 切片 | Go 1.21+ 断开引用 | [builtin clear](https://pkg.go.dev/builtin#clear) |
| D08 | `slices` 包 | Clone/Grow/Sort | [slices](https://pkg.go.dev/slices) |
| D09 | `range` 复制元素 | 大结构体用索引 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D10 | 字符串转换复制 | `string`/`[]byte` 都复制 | [Strings 博客](https://go.dev/blog/strings) |
| D11 | `strings.Clone` | 断开子串引用 | [strings](https://pkg.go.dev/strings#Clone) |
| D12 | `strings.Builder` | 拼接首选 | [strings](https://pkg.go.dev/strings#Builder) |
| D13 | `Cut`/`CutLast` | 只切一刀 | [strings.Cut](https://pkg.go.dev/strings#Cut) · [Go 1.27](https://go.dev/doc/go1.27) |
| D14 | `EqualFold` | 免去 ToLower 分配 | [strings](https://pkg.go.dev/strings#EqualFold) |
| D15 | `unsafe.String`/`Slice` | 零拷贝需严控生命周期 | [unsafe](https://pkg.go.dev/unsafe#String) |
| D16 | map 容量提示 | 减少扩容/rehash | [Go maps 博客（社区）](https://go.dev/blog/maps) |
| D17 | map 删除不缩容 | 重建或 `clear` | [Go maps 博客（社区）](https://go.dev/blog/maps) |
| D18 | `sync.Map` 适用场景 | 键稳定、读多写少 | [sync.Map](https://pkg.go.dev/sync#Map) |
| D19 | `maps` 包 | Clone/Copy/Equal | [maps](https://pkg.go.dev/maps) |
| D20 | 结构体 padding | 字段排序/fieldalignment | [fieldalignment](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/fieldalignment) |
| D21 | 指针集中 | 减少 GC 扫描 | [GC Guide](https://go.dev/doc/gc-guide) |
| D22 | 伪共享 padding | cache line 隔离 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D23 | 分支预测 | 热分支前置/无分支 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D24 | 不用 `container/list` | 切片几乎总更快 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| D25 | 无指针索引表 | bigcache `map[uint64]uint32` | [bigcache](https://github.com/allegro/bigcache#how-it-works) |
| D26 | 字节块存储 | 条目存大 `[]byte` | [bigcache](https://github.com/allegro/bigcache#how-it-works) |
| D27 | 缓存分片 | 2 的幂分片降锁竞争 | [bigcache](https://github.com/allegro/bigcache) |
| D28 | 环形缓冲 | freecache 零 GC 开销 | [freecache](https://github.com/coocood/freecache) |
| D29 | TinyLFU 准入 | ristretto 防缓存污染 | [ristretto](https://github.com/dgraph-io/ristretto#features) |
| D30 | SampledLFU 淘汰 | 近似 LRU 降成本 | [ristretto](https://github.com/dgraph-io/ristretto#features) |
| D31 | 批量与最终一致 | Set 可能被丢弃 | [ristretto](https://github.com/dgraph-io/ristretto#faq) |
| D32 | 请求合并 | groupcache singleflight | [groupcache](https://github.com/golang/groupcache) |
| D33 | 快速非加密哈希 | xxhash 汇编实现 | [xxhash](https://github.com/cespare/xxhash) |
| D34 | 元信息缓存 | validator 缓存结构体解析 | [validator](https://github.com/go-playground/validator) |
| D35 | 热路径去反射 | 代码生成/手写替代反射 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |

## 04 并发（`04-concurrency.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| C01 | goroutine 成本 | 栈与调度开销 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| C02 | 容器感知 GOMAXPROCS | Go 1.25 按 cgroup 限额 | [Go 1.25](https://go.dev/doc/go1.25) |
| C03 | `errgroup.SetLimit` | 有界并发 | [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup#Group.SetLimit) |
| C04 | `WaitGroup.Go` | Go 1.25 | [sync](https://pkg.go.dev/sync#WaitGroup.Go) |
| C05 | channel vs mutex | 传递所有权/保护状态 | [Effective Go](https://go.dev/doc/effective_go#concurrency) |
| C06 | 缩短临界区 | 锁内不做 IO | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| C07 | 分片锁 | 降低竞争 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| C08 | `RWMutex` 场景 | 读多写少、临界区短 | [sync](https://pkg.go.dev/sync#RWMutex) |
| C09 | `singleflight` | 并发请求去重 | [singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight) |
| C10 | 原子类型 | Go 1.19+ 类型化 atomic | [sync/atomic](https://pkg.go.dev/sync/atomic) |
| C11 | 原子使用纪律 | 受保护访问用普通读写 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| C12 | 伪共享 padding | 分片计数器隔离 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| C13 | context 取消 | 阻塞操作响应 `Done` | [context](https://pkg.go.dev/context) |
| C14 | Ticker 释放 | 循环内不用 `time.After` | [time.Ticker](https://pkg.go.dev/time#Ticker) |
| C15 | `goroutineleak` profile | Go 1.27 | [Go 1.27](https://go.dev/doc/go1.27) |
| C16 | `goleak` 测试检查 | 测试中查泄漏 | [goleak](https://pkg.go.dev/go.uber.org/goleak) |
| C17 | race detector | `-race` 必跑 | [Data Race Detector](https://go.dev/doc/articles/race_detector) |
| C18 | trace 定位阻塞 | 看"没在跑"的时间 | [Go 博客](https://go.dev/blog/execution-traces-2024) |
| C19 | goroutine 池 | ants 复用 worker | [ants](https://github.com/panjf2000/ants) |
| C20 | 预分配队列 | WithPreAlloc ring buffer | [ants](https://github.com/panjf2000/ants#pre-malloc-goroutine-queue-in-pool) |
| C21 | 非阻塞提交 | 池满时降级策略 | [ants](https://github.com/panjf2000/ants) |
| C22 | 结构化并发 | conc pool/WaitGroup | [conc](https://github.com/sourcegraph/conc) |
| C23 | singleflight | 合并同 key 并发调用 | [singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight) |
| C24 | 令牌桶限流 | x/time/rate 平滑限流 | [x/time/rate](https://pkg.go.dev/golang.org/x/time/rate) |

## 05 IO 与网络（`05-io-network.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| I01 | `bufio` 缓冲 | 减少 syscall | [bufio](https://pkg.go.dev/bufio) |
| I02 | Scanner 上限 | 默认 64KB token | [bufio](https://pkg.go.dev/bufio#MaxScanTokenSize) |
| I03 | `io.Copy` | 走 ReaderFrom/WriterTo | [io](https://pkg.go.dev/io#Copy) |
| I04 | `io.LimitReader` | 防未知大小 OOM | [io](https://pkg.go.dev/io#LimitReader) |
| I05 | `net.Buffers` | 批量写/writev | [net](https://pkg.go.dev/net#Buffers) |
| I06 | fsync 批量化 | 减少落盘次数 | [os.File.Sync](https://pkg.go.dev/os#File.Sync) |
| I07 | 复用 Transport | 连接池与 keep-alive | [http.Transport](https://pkg.go.dev/net/http#Transport) |
| I08 | 读完并关闭 body | 连接才能复用 | [http.Response](https://pkg.go.dev/net/http#Response) |
| I09 | 分层超时 | Client/Transport/阶段 | [http.Client](https://pkg.go.dev/net/http#Client) |
| I10 | 1.27 自动排空 body | Close 时保守排空 | [Go 1.27](https://go.dev/doc/go1.27) |
| I11 | Server 超时 | Read/Write/Idle | [http.Server](https://pkg.go.dev/net/http#Server) |
| I12 | `MaxHeaderValueCount` | Go 1.27 头部值限制 | [Go 1.27](https://go.dev/doc/go1.27) |
| I13 | 1.22 ServeMux | 方法与路径参数 | [http.ServeMux](https://pkg.go.dev/net/http#ServeMux) |
| I14 | `MaxBytesReader` | 限制请求体 | [http](https://pkg.go.dev/net/http#MaxBytesReader) |
| I15 | JSON 结构体优先 | 避免 `map[string]any` | [encoding/json](https://pkg.go.dev/encoding/json) |
| I16 | 流式 `Decoder` | 大输入逐条解码 | [json.Decoder](https://pkg.go.dev/encoding/json#Decoder) |
| I17 | `json.RawMessage` | 延迟解析 | [json.RawMessage](https://pkg.go.dev/encoding/json#RawMessage) |
| I18 | `DisallowUnknownFields` | 严格校验 | [json.Decoder](https://pkg.go.dev/encoding/json#Decoder.DisallowUnknownFields) |
| I19 | `encoding/json/v2` | Go 1.27 默认实现 | [json/v2](https://pkg.go.dev/encoding/json/v2) · [Go 1.27](https://go.dev/doc/go1.27) |
| I20 | `SetEscapeHTML(false)` | 减少转义开销 | [json.Encoder](https://pkg.go.dev/encoding/json#Encoder.SetEscapeHTML) |
| I21 | protobuf/二进制 | 跨语言、更小更快 | [protobuf.dev](https://protobuf.dev/) |
| I22 | flate 提速 | Go 1.27 压缩更快 | [Go 1.27](https://go.dev/doc/go1.27) |
| I23 | 数据库连接池 | MaxOpen/MaxIdle/Lifetime | [database/sql](https://pkg.go.dev/database/sql#DB.SetMaxOpenConns) |
| I24 | `filepath.WalkDir` | 少一次 stat | [filepath](https://pkg.go.dev/path/filepath#WalkDir) |
| I25 | 复用请求对象 | fasthttp 的 RequestCtx 回收 | [fasthttp](https://github.com/valyala/fasthttp#faq) |
| I26 | 面向 `[]byte` 的 API | 跳过 string 复制 | [fasthttp](https://github.com/valyala/fasthttp#switching-from-nethttp-to-fasthttp) |
| I27 | 零分配 handler | Append*/Acquire*，避免 fmt | [fasthttp](https://github.com/valyala/fasthttp#fasthttp-best-practices) |
| I28 | 多核部署 | reuseport/GOMAXPROCS=1/taskset | [fasthttp](https://github.com/valyala/fasthttp#performance-optimization-tips-for-multi-core-systems) |
| I29 | 基数树路由 | 参数切片引用路径 | [httprouter](https://github.com/julienschmidt/httprouter) |
| I30 | Context 池化 | gin/chi 复用请求上下文 | [gin](https://github.com/gin-gonic/gin) · [chi](https://github.com/go-chi/chi) |
| I31 | 框架轻量化 | echo 路由/中间件少反射 | [echo](https://github.com/labstack/echo) |
| I32 | 事件循环 | gnet 多路复用替代每连接 goroutine | [gnet](https://github.com/panjf2000/gnet) |
| I33 | 全程无锁 | 连接在 event-loop 内处理 | [gnet](https://github.com/panjf2000/gnet) |
| I34 | 弹性缓冲 | ring/linked/mixed buffer | [gnet](https://github.com/panjf2000/gnet) |
| I35 | 非阻塞 IO 框架 | netpoll 事件驱动 | [netpoll](https://github.com/cloudwego/netpoll) |
| I36 | 零拷贝升级 | gobwas/ws 接管连接 | [gobwas/ws](https://github.com/gobwas/ws) |
| I37 | JIT + SIMD | sonic 运行时编译解析器 | [sonic](https://github.com/bytedance/sonic) |
| I38 | 预编译大 schema | sonic Pretouch | [sonic](https://github.com/bytedance/sonic#pretouch) |
| I39 | 引用源缓冲 | 字符串零拷贝，可用 CopyString 关闭 | [sonic](https://github.com/bytedance/sonic#copy-string) |
| I40 | 跳过校验换速度 | NoValidateSkipJSON | [sonic](https://github.com/bytedance/sonic#faster-json-skip) |
| I41 | 代码生成 JSON | easyjson 免反射 | [easyjson](https://github.com/mailru/easyjson) |
| I42 | 兼容式加速 | json-iterator 近 stdlib API | [json-iterator](https://github.com/json-iterator/go) |
| I43 | 生成式二进制编码 | msgp 生成 MessagePack | [msgp](https://github.com/tinylib/msgp) |
| I44 | Protobuf 生成代码 | 二进制 wire format | [protobuf-go](https://github.com/protocolbuffers/protobuf-go) |
| I45 | 零拷贝访问 | FlatBuffers 按偏移读 | [flatbuffers](https://github.com/google/flatbuffers) |
| I46 | 反射无关编码器 | zap 直接写字段 | [zap](https://github.com/uber-go/zap#performance) |
| I47 | 两档日志 API | Logger 零分配 / Sugared 易用 | [zap](https://github.com/uber-go/zap#quick-start) |
| I48 | 链式零分配 | zerolog Event 来自 sync.Pool | [zerolog](https://github.com/rs/zerolog) |
| I49 | 级别判断开销 | `Event.Enabled()` 再构造字段 | [zerolog](https://github.com/rs/zerolog#leveled-logging) |
| I50 | 标准库结构化日志 | slog 作为零依赖对照 | [slog](https://pkg.go.dev/log/slog) |
| I51 | 二进制协议 | pgx 直接实现 wire protocol | [pgx](https://github.com/jackc/pgx#features) |
| I52 | 预编译缓存 | 自动 prepare/缓存计划 | [pgx](https://github.com/jackc/pgx#features) |
| I53 | 批量单往返 | pgx Batch | [pgx](https://github.com/jackc/pgx#features) |
| I54 | COPY 批量导入 | 大批量写入 | [pgx](https://github.com/jackc/pgx#features) |
| I55 | 编译期 SQL | sqlc 生成类型安全代码 | [sqlc](https://github.com/sqlc-dev/sqlc) |
| I56 | Pipeline | go-redis 合并命令降 RTT | [go-redis](https://github.com/redis/go-redis) |
| I57 | 汇编/SIMD | klauspost zstd/s2/flate | [klauspost/compress](https://github.com/klauspost/compress) |
| I58 | 对象池化 | 复用 encoder/decoder 与表 | [klauspost/compress](https://github.com/klauspost/compress) |
| I59 | 无状态压缩 | 大量低活跃 compressor | [klauspost/compress](https://github.com/klauspost/compress#stateless-compression) |
| I60 | 并行 gzip | pgzip 分块并行 | [pgzip](https://github.com/klauspost/pgzip) |
| I61 | io_uring 共享环 | SQ/CQ 批量提交 | [io_uring(7)](https://man7.org/linux/man-pages/man7/io_uring.7.html) |
| I62 | SQPOLL/注册缓冲 | 省 enter、少映射/查找 | [setup(2)](https://man7.org/linux/man-pages/man2/io_uring_setup.2.html) |
| I63 | Go 接入 io_uring | x/sys/unix 或第三方库 | [golang/go#31908](https://github.com/golang/go/issues/31908) |
| I64 | io_uring 注意事项 | seccomp/M 阻塞/缓冲生命周期 | [io_uring(7)](https://man7.org/linux/man-pages/man7/io_uring.7.html) |
| I65 | sendfile/splice | 文件↔socket/pipe 零拷贝 | [sendfile(2)](https://man7.org/linux/man-pages/man2/sendfile.2.html) · [splice(2)](https://man7.org/linux/man-pages/man2/splice.2.html) |
| I66 | MSG_ZEROCOPY | TCP 零拷贝+完成通知 | [kernel doc](https://docs.kernel.org/networking/msg_zerocopy.html) |
| I67 | AF_XDP | NIC↔用户态 UMEM | [AF_XDP](https://docs.kernel.org/networking/af_xdp.html) |
| I68 | mmap + madvise | 省复制、控制预读/回收 | [mmap(2)](https://man7.org/linux/man-pages/man2/mmap.2.html) |
| I69 | O_DIRECT | 绕过 page cache | [open(2)](https://man7.org/linux/man-pages/man2/open.2.html) |
| I70 | fadvise/fsync | 预读提示与批量落盘 | [posix_fadvise(2)](https://man7.org/linux/man-pages/man2/posix_fadvise.2.html) |
| I71 | 用户态 DMA | 固定/对齐/连续内存 | [DMA-API](https://docs.kernel.org/core-api/dma-api.html) |
| I72 | VFIO/IOMMU | 设备直通与 DMA 映射 | [VFIO](https://docs.kernel.org/driver-api/vfio.html) |
| I73 | 大页/THP | 降 TLB 缺失 | [GC Guide](https://go.dev/doc/gc-guide) · [THP](https://docs.kernel.org/admin-guide/mm/transhuge.html) |
| I74 | NUMA/CPU 亲和 | 多进程绑核绑内存 | [numa(7)](https://man7.org/linux/man-pages/man7/numa.7.html) |
| I75 | fd/socket 参数 | rlimit、REUSEPORT、缓冲 | [tcp(7)](https://man7.org/linux/man-pages/man7/tcp.7.html) |
| I76 | syscall 观测 | strace/perf/bpftrace | [strace](https://strace.io/) |

## 06 编译期与构建（`06-compiler-build.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| K01 | 内联预算 | 80 节点 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) |
| K02 | `-gcflags=-m=3` | 内联/逃逸输出 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| K03 | 大函数预算 20 | 拆小调用方 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) |
| K04 | 闭包阻止内联 | 默认不内联闭包 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) |
| K05 | BCE 提示 | 同时证明上下界 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| K06 | `check_bce` 验证 | 确认检查已消除 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| K07 | PGO `default.pgo` | 自动启用 | [PGO](https://go.dev/doc/pgo) |
| K08 | PGO 合并 profile | `pprof -proto` | [PGO](https://go.dev/doc/pgo) |
| K09 | PGO 收益 2–14% | Go 1.22 基准 | [PGO](https://go.dev/doc/pgo) |
| K10 | `-trimpath`/`-ldflags` | 可复现、减体积 | [go build](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies) |
| K11 | `GOAMD64` | 指令集级别 | [Go 源码安装](https://go.dev/doc/install/source#environment) |
| K12 | 汇编/objdump | `-S`、`go tool objdump` | [objdump](https://pkg.go.dev/cmd/objdump) |
| K13 | avo 生成汇编 | 降低汇编维护成本 | [avo（社区）](https://github.com/mmcloughlin/avo) |
| K14 | SIMD 实验包 | Go 1.26/1.27 | [Go 1.26](https://go.dev/doc/go1.26) · [Go 1.27](https://go.dev/doc/go1.27) |
| K15 | cgo 开销 | Go 1.26 约 -30% | [Go 1.26](https://go.dev/doc/go1.26) |
| K16 | `CGO_ENABLED=0` | 静态交叉编译 | [cgo](https://pkg.go.dev/cmd/cgo) |
| K17 | `GOEXPERIMENT` | 开关实验特性 | [Go 1.25](https://go.dev/doc/go1.25) · [Go 1.27](https://go.dev/doc/go1.27) |
| K18 | `inittrace` | 启动初始化成本 | [Diagnostics](https://go.dev/doc/diagnostics) |
| K19 | `compile -bench` | 编译阶段耗时 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| K20 | 目标架构与构建标签 | GOARCH/文件后缀/feature tags | [cmd/go](https://pkg.go.dev/cmd/go#hdr-Build_constraints) |
| K21 | `GOAMD64` | v1–v4，按部署机最低能力 | [Go 环境变量](https://go.dev/doc/install/source#environment) |
| K22 | `GOARM64` | v8.0–v9.5，可选 `,lse`/`,crypto` | [Go 环境变量](https://go.dev/doc/install/source#environment) |
| K23 | `GORISCV64` | rva20/rva22（1.25+ rva23） | [Go 1.25](https://go.dev/doc/go1.25) |
| K24 | 运行时特性检测 | x/sys/cpu 标志 + 回退 | [x/sys/cpu](https://pkg.go.dev/golang.org/x/sys/cpu) |
| K25 | 原子/对齐/内存序 | 弱内存序、未对齐原子会 fault | [内存模型](https://go.dev/ref/mem) |
| K26 | 页大小/缓存行 | 不假设 4K/64B | [os.Getpagesize](https://pkg.go.dev/os#Getpagesize) |
| K27 | FMA 数值差异 | GOAMD64=v3 融合，显式转换 | [Go 1.25](https://go.dev/doc/go1.25) |
| K28 | SIMD/汇编 | archsimd/portable simd，纯 Go 回退 | [Go 1.27](https://go.dev/doc/go1.27) |
| K29 | 硬件 crypto/hash | ARMv8 AES/SHA、SHA-NI、Zvk* | [x/sys/cpu](https://pkg.go.dev/golang.org/x/sys/cpu) |
| K30 | 跨架构验证 | qemu 测正确性、真机测性能 | [gomote](https://pkg.go.dev/golang.org/x/build/cmd/gomote) |
| K31 | 真机/负载前置 | 调优前索取目标机与负载 | [gomote](https://pkg.go.dev/golang.org/x/build/cmd/gomote) |

## 07 第三方库（`07-libraries.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| L01 | 标准库优先 | stdlib → x → 第三方 | [Effective Go](https://go.dev/doc/effective_go) |
| L02 | pkg.go.dev 检索 | 文档/示例/Imported By | [pkg.go.dev](https://pkg.go.dev) |
| L03 | Imported By 判断采用 | 比 star 可靠 | [pkg.go.dev/about](https://pkg.go.dev/about) |
| L04 | `golang.org/x` | 官方扩展库 | [x 仓库](https://pkg.go.dev/golang.org/x) |
| L05 | index.golang.org | 新模块/版本流 | [index.golang.org](https://index.golang.org) |
| L06 | deps.dev | 依赖/许可证/漏洞 | [deps.dev](https://deps.dev) |
| L07 | OSV 漏洞库 | 历史漏洞 | [OSV](https://osv.dev) |
| L08 | 评分卡 | 维护/依赖/API/安全/许可 | [deps.dev](https://deps.dev) · [OSV](https://osv.dev) |
| L09 | `go list -m -versions` | 可用版本 | [cmd/go list](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules) |
| L10 | `go mod why -m` | 依赖原因 | [Go Modules](https://go.dev/ref/mod#go-mod-why) |
| L11 | `go mod graph` | 依赖图 | [Go Modules](https://go.dev/ref/mod#go-mod-graph) |
| L12 | `go list -deps` | 依赖总数 | [cmd/go list](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules) |
| L13 | `go mod tidy -diff` | 1.23+ 检查整理 | [Go Modules](https://go.dev/ref/mod#go-mod-tidy) |
| L14 | `go doc` | 包文档/示例 | [cmd/doc](https://pkg.go.dev/cmd/doc) |
| L15 | `govulncheck` | 可达漏洞扫描 | [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) |
| L16 | `GOPRIVATE` | 私有模块路由 | [Go Modules](https://go.dev/ref/mod#private-modules) |
| L17 | `go mod vendor` | 依赖入库审计 | [Go Modules](https://go.dev/ref/mod#vendoring) |
| L18 | `go.sum` 校验 | 完整性 | [Go Modules](https://go.dev/ref/mod#go-sum-files) |
| L19 | MVS 最小版本选择 | 版本解析规则 | [Go Modules](https://go.dev/ref/mod#minimal-version-selection) |
| L20 | `go list -m -u all` | 可用更新 | [cmd/go list](https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules) |
| L21 | `replace` 临时替代 | 记录退出条件 | [Go Modules](https://go.dev/ref/mod#go-mod-file-replace) |
| L22 | 许可证核查 | 宽松 vs 传染 | [OSI licenses](https://opensource.org/licenses) |
| L23 | ADR 决策记录 | 背景/备选/后果 | [ADR（社区）](https://github.com/joelparkerhenderson/architecture-decision-record) |

## 08 审查清单（`08-checklist.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| R01 | 分配审查 | 循环内分配/预分配/Pool | [GC Guide](https://go.dev/doc/gc-guide) |
| R02 | CPU/算法审查 | 复杂度/反射/重复转换 | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| R03 | 并发审查 | 有界/锁内 IO/泄漏 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| R04 | IO 审查 | 缓冲/超时/连接复用 | [net/http](https://pkg.go.dev/net/http) |
| R05 | 依赖审查 | govulncheck/许可证/体积 | [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) |
| R06 | 版本审查 | 1.24–1.27 新特性复测 | [Go 1.27](https://go.dev/doc/go1.27) |
| R07 | 优化前后自检 | 基线/单点/显著性 | [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) |
| R08 | 反模式表 | 无基准/调 GOGC/滥用 unsafe | [go-perfbook（社区）](https://github.com/dgryski/go-perfbook) |
| R09 | 性能 PR 模板 | 基线→证据→复测→回退 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |

## 10 官方团队方法（`10-go-team.md`）

| ID | 方法 | 要点 | 参考链接 |
|---|---|---|---|
| G01 | 内联真实规则 | 80/20/2000/闭包 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) |
| G02 | 内联拒绝原因 | `-m=2` 输出 | [inl.go](https://github.com/golang/go/blob/master/src/cmd/compile/internal/inline/inl.go) |
| G03 | `GOSSAFUNC` 逐 pass | SSA 可视化 | [SSA README](https://github.com/golang/go/blob/master/src/cmd/compile/internal/ssa/README.md) |
| G04 | SSA 调试开关 | `-d=ssa/*` | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| G05 | codegen 优化清单 | 汇编断言测试 | [test/codegen](https://github.com/golang/go/tree/master/test/codegen) |
| G06 | 官方 `-count=20` | 统计对比 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| G07 | `toolstash -cmp` | 行为不变验证 | [compiler README](https://github.com/golang/go/blob/master/src/cmd/compile/README.md) |
| G08 | `perflock` | 锁定 CPU 频率降噪 | [perflock（社区）](https://github.com/aclements/perflock) |
| G09 | `bent` | 容器跑宏基准 | [golang/benchmarks](https://github.com/golang/benchmarks) |
| G10 | G/M/P 模型 | 调度三资源 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| G11 | 按 P 分片 | per-CPU 状态 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| G12 | 原子纪律 | 受保护访问用普通读写 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| G13 | 2K 初始栈 | 栈增长有成本 | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| G14 | trace 看"没执行" | 阻塞/延迟 | [Go 博客](https://go.dev/blog/execution-traces-2024) |
| G15 | trace + CPU profile | 采样事件进 trace | [runtime HACKING](https://github.com/golang/go/blob/master/src/runtime/HACKING.md) |
| G16 | Flight Recorder | 事后快照 | [Go 博客](https://go.dev/blog/flight-recorder) |
| G17 | perf 工具集 | benchstat/filter/save | [golang/perf](https://github.com/golang/perf) |
| G18 | macro 基准 | sweet/garbage/gc_latency | [golang/benchmarks](https://github.com/golang/benchmarks) |
| G19 | Green Tea | 按页扫描 GC | [Go 博客](https://go.dev/blog/greenteagc) |
| G20 | PGO 取舍 | 代表性 profile | [PGO](https://go.dev/doc/pgo) |
| G21 | GC 分配率 | 先降分配 | [GC Guide](https://go.dev/doc/gc-guide) |
| G22 | json/v2 | 解码更快；v2 更严格（v1 兼容） | [Go 1.27](https://go.dev/doc/go1.27) |
| G23 | size-specialized malloc | <80B 分配 | [Go 1.27](https://go.dev/doc/go1.27) |
| G24 | 容器感知 GOMAXPROCS | 按 cgroup 限额 | [Go 1.25](https://go.dev/doc/go1.25) |


## 案例方法补充（按主题归入 02/03/04/06/08）

| ID | 方法 | 要点 | 参考 |
|---|---|---|---|
| M26 | 长生命周期缓冲复用 | Clear 保留容量，淘汰切片回收，显式 Release | [02](02-memory-gc.md#10-长生命周期缓冲的复用) |
| M27 | 字节预算免分配 | rowByteLen 替代逐行 rowText | [02](02-memory-gc.md#10-长生命周期缓冲的复用) |
| D36 | 固定宽度记录布局 | 大字段/指针在前，offset 测试固定 | [03](03-data-structures.md#111-固定宽度记录布局) |
| D37 | 环形索引条件 wrap | 避免 % len，不强行 2 的幂 | [03](03-data-structures.md#112-环形缓冲) |
| D38 | 判空状态位优先 | Blank/Valid 标志先于扫描 | [03](03-data-structures.md#113-判空状态位优先wordsimd-次之) |
| D39 | 精确 Gen 比较 | 版本号替代逐字段；hash 不能替代相等 | [03](03-data-structures.md#114-版本号比较而不是-hash) |
| D40 | 不可变快照 COW | singleton + 指针 + 写时复制 | [03](03-data-structures.md#115-不可变快照与-copy-on-write) |
| D41 | 静态 map 改 switch | 动态集合保留 map | [03](03-data-structures.md#116-固定-map-switch数组) |
| C25 | RWMutex 边界 | 只用于读多写少/长临界区 | [04](04-concurrency.md#12-rwmutex-的适用边界) |
| K21 | SIMD offset 同步 | 字段重排后同步汇编 offset | [06](06-compiler-build.md#1011-simd-kernel-与结构体-offset-同步) |
| R13 | 复杂度门槛 | gocyclo 25 + 基线 allowlist | [08](08-checklist.md#g-长生命周期与比较链检查) |
