# IO、网络与序列化

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `I`）。

## 1. 基础 IO

- `bufio.Reader/Writer` 默认 4 KB；按负载调大，减少 syscall。
- `bufio.Scanner` 单 token 默认上限 64 KB（`bufio.MaxScanTokenSize`）；超长行用 `ReadString('\n')` 或调大 `Buffer`。
- `io.Copy` 会自动使用 `WriterTo`/`ReaderFrom`；文件到 socket 可走 sendfile。需要指定缓冲用 `io.CopyBuffer`。
- 不要对未知大小输入直接 `io.ReadAll`；用 `io.LimitReader` 防 OOM。
- 批量写：`net.Buffers`（writev）；小包合并发送。
- `fsync` 成本高：批量提交，不要每条记录一次。

## 2. net/http 客户端

```go
var client = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 50, // 默认只有 2，高并发必须调大
		IdleConnTimeout:     90 * time.Second,
	},
}
```

- 全局复用一个 `Client`/`Transport`；每次请求新建会丢失连接池。
- 读完 body 再关闭，否则连接不能复用：

  ```go
  defer resp.Body.Close()
  io.Copy(io.Discard, resp.Body)
  ```

- Go 1.27 起 HTTP/1 的 `Response.Body.Close` 会自动排空未读内容（有保守上限），提升复用率；但显式读完仍是更可控的写法。
- 超时分层：`Client.Timeout` 是总超时；`Transport` 的 `DialContext`、`TLSHandshakeTimeout`、`ResponseHeaderTimeout` 控制阶段。
- 重试只对幂等请求，并确保 body 可重放（`Request.GetBody`）。

## 3. net/http 服务端

- 设置 `ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout`，防慢连接耗尽资源。
- 例外：SSE/WebSocket/长轮询等流式响应不要套用过短的 `WriteTimeout`，按连接或按接口单独控制超时。
- `MaxHeaderBytes` 限制头部大小；Go 1.27 新增 `MaxHeaderValueCount` 限制头部值数量。
- 请求体大小限制：`http.MaxBytesReader`。
- Go 1.22+ 的 `ServeMux` 支持方法与路径参数（`"GET /users/{id}"`），简单路由不必引入框架。
- 对外接口加限流、并发上限与超时；避免无界的每请求 goroutine。

## 4. JSON

### Go 1.27：`encoding/json/v2` 成为实现

- Go 1.25 以 `GOEXPERIMENT=jsonv2` 实验；Go 1.27 起 `encoding/json/v2` 与 `encoding/json/jsontext` 正式提供，`encoding/json` 由 v2 实现。
- 行为：marshal 性能基本持平，**unmarshal 显著更快**；v1 API 继续支持，无需强制迁移。
- 严格默认属于 `encoding/json/v2` API：拒绝非法 UTF-8、拒绝对象内重复字段名；需要旧行为时用 v2 的 `Options` 调整。
- `encoding/json`（v1 API）行为保持兼容（错误文本可能变化），不会因为底层换成 v2 就自动变严格。
- 可用 `GOEXPERIMENT=nojsonv2` 回退到旧实现（预计未来移除）。

### 实践建议

- 优先定义结构体，避免 `map[string]any`（反射 + 类型断言 + 分配）。
- 流式用 `json.Decoder`；一次性用 `Unmarshal`。
- 延迟解析用 `json.RawMessage`；大数组可流式逐元素解码。
- 需要严格校验时 `Decoder.DisallowUnknownFields()`。
- `Encoder.SetEscapeHTML(false)` 可减少转义开销，但输出到 HTML 上下文时要谨慎。
- 热路径再考虑代码生成（easyjson 等）或手写 `MarshalJSON`，并评估维护成本。
- 编解码器对象可复用（`Encoder`/`Decoder` 重置后复用），减少分配。

## 5. 其他序列化与压缩

- 跨语言/强 schema：protobuf、Thrift；比 JSON 更小更快，但需要生成代码与版本管理。
- 二进制格式 vs 文本格式：二进制更小更快，但可读性与调试性差；按读写比例选择。
- `compress/flate` 在 Go 1.27 提速；gzip/zlib/zip 随之受益。压缩级别是 CPU 与体积的权衡，按链路带宽选择。
- 压缩对象可池化（`sync.Pool` + `Reset`），避免每次新建 writer。

## 6. 数据库与外部调用

- `database/sql` 连接池：`SetMaxOpenConns`、`SetMaxIdleConns`、`SetConnMaxLifetime` 必须按数据库能力设置。
- 批量插入/更新优于逐条往返；用事务减少提交次数。
- 所有查询带 `context` 超时；避免慢查询占满连接池。
- 结果集逐行扫描，避免一次性加载大结果。
- 驱动层若使用反射（如 `binary.Read`），热路径考虑手写编解码。

## 7. 文件与系统调用

- 大文件顺序读写用 `bufio` 或大块 `Read`/`Write`；避免大量小 syscall。
- `mmap` 可减少拷贝，但引入缺页、回收与跨平台复杂度；只在明确收益时使用。
- 目录遍历用 `filepath.WalkDir`（比 `Walk` 少一次 stat）。
- 注意 `O_DIRECT`、`fallocate` 等平台特性需 `x/sys`，并评估可移植性。

## 8. 延迟与吞吐的权衡

- 批量提升吞吐但增加单请求延迟；用"小批量 + 短超时"折中。
- 连接复用、HTTP/2、keep-alive 降低握手成本。
- 背压与限流保护下游；超时与重试要有预算（避免重试风暴）。
- 用 trace/flight recorder 定位"慢在哪一段"，而不是只看总耗时。

## 9. 库实践：HTTP、网络、JSON、日志、数据库与压缩

> 以下手段来自常见库的官方文档，按本文件主题归类；编号 `I25`–`I60`，出处见 [11-method-index.md](11-method-index.md)。
>
> **替换前提**：只有 profile 证明标准库/现有实现是瓶颈时才考虑换库；换库要接受兼容性、语义差异与维护成本。库里的池化对象通常是"创建成本高、可重置"的对象，不等于所有小对象都该池化（见 `02-memory-gc.md`）。

### 9.1 HTTP 与路由

- **复用请求对象**：fasthttp 的 `RequestCtx` 在请求结束后回收，避免每请求新建 request/response；代价是禁止在 handler 返回后持有它（[fasthttp](https://github.com/valyala/fasthttp#faq)）。
- **面向 `[]byte` 的 API**：头部/路径/查询参数用 `Peek` 返回字节切片，跳过转 string 的复制；代价是与 `net/http` 不兼容（[fasthttp](https://github.com/valyala/fasthttp#switching-from-nethttp-to-fasthttp)）。
- **零分配 handler**：用 `AppendBody`/`AppendUint` 替代 `fmt.Fprintf`，用 `Acquire*`/`Release*` 复用对象（[fasthttp 最佳实践](https://github.com/valyala/fasthttp#fasthttp-best-practices)）。
- **多核部署**：`reuseport` 监听、每核一个实例 `GOMAXPROCS=1`、`taskset` 绑核，减少跨核调度与锁竞争（[fasthttp 多核建议](https://github.com/valyala/fasthttp#performance-optimization-tips-for-multi-core-systems)）。这是"多进程按核分片"模型：Go 1.25+ 单进程容器应交给容器感知的 GOMAXPROCS，手动设置会关闭自动更新，二者不要混用。
- **路由基数树**：httprouter 用压缩前缀树匹配，参数以切片引用路径，减少分配（[httprouter](https://github.com/julienschmidt/httprouter)）。
- **Context 池化**：gin/chi 把请求上下文放入 `sync.Pool` 复用；池化对象不可跨请求持有（[gin](https://github.com/gin-gonic/gin) · [chi](https://github.com/go-chi/chi)）。
- **框架轻量化**：echo 的路由与中间件链避免反射和动态分配，保持小内存足迹（[echo](https://github.com/labstack/echo)）。

### 9.2 网络与事件驱动

- **事件循环替代每连接 goroutine**：gnet 用 epoll/kqueue 驱动多路复用，少量线程处理大量连接（[gnet](https://github.com/panjf2000/gnet)）。
- **全程无锁**：gnet 的连接在单个 event-loop 内处理，避免跨线程锁；handler 不应跨 loop 共享可变状态（[gnet](https://github.com/panjf2000/gnet)）。
- **弹性缓冲**：gnet 提供 ring/linked-list/mixed buffer 复用读缓冲，按协议选择（[gnet](https://github.com/panjf2000/gnet)）。
- **非阻塞 IO 框架**：netpoll 基于 epoll/kqueue 管理连接，避免一连接一 goroutine（[netpoll](https://github.com/cloudwego/netpoll)）。
- **零拷贝升级**：gobwas/ws 在握手后直接接管连接，减少 WebSocket 升级中的数据复制（[gobwas/ws](https://github.com/gobwas/ws)）。

### 9.3 JSON 与序列化

- **JIT + SIMD**：sonic 运行时编译解析器并用 SIMD 扫描，按架构分派；不支持时回退 `encoding/json`（[sonic](https://github.com/bytedance/sonic)）。
- **预编译大 schema**：`Pretouch` 提前编译热点类型，避免首次请求抖动或 OOM；代价是启动变慢（[sonic Pretouch](https://github.com/bytedance/sonic#pretouch)）。
- **引用源缓冲**：解码无转义字符串时直接引用输入 JSON；长期持有会拖住整个缓冲，可用 `CopyString` 关闭（[sonic Copy string](https://github.com/bytedance/sonic#copy-string)）。
- **跳过校验换速度**：`NoValidateSkipJSON` 等选项跳过重复校验，仅在输入可信时使用（[sonic Tips](https://github.com/bytedance/sonic#faster-json-skip)）。
- **代码生成**：easyjson 生成专用 Marshal/Unmarshal，运行时零反射；schema 变更需重新生成（[easyjson](https://github.com/mailru/easyjson)）。
- **兼容式加速**：json-iterator 提供接近 `encoding/json` 的 API，内部走更快的路径，行为差异需测试（[json-iterator](https://github.com/json-iterator/go)）。
- **生成式二进制编码**：msgp 生成 MessagePack 编解码代码，体积小、速度快，但不可读且需 schema 管理（[msgp](https://github.com/tinylib/msgp)）。
- **Protobuf 生成代码**：protobuf-go 用生成代码 + 二进制 wire format，避免反射（[protobuf-go](https://github.com/protocolbuffers/protobuf-go)）。
- **零拷贝访问**：FlatBuffers 直接在字节缓冲上按偏移读取，无需反序列化（[flatbuffers](https://github.com/google/flatbuffers)）。

### 9.4 日志

- **反射无关编码器**：zap 的 JSON encoder 直接写字段，避免 `encoding/json` 反射与 `fmt`（[zap](https://github.com/uber-go/zap#performance)）。
- **两档日志 API**：`Logger` 零分配但只支持强类型字段；`SugaredLogger` 易用但多分配（[zap](https://github.com/uber-go/zap#quick-start)）。
- **链式零分配**：zerolog 直接拼 JSON，`Event` 来自 `sync.Pool`，在 `Msg()` 后不可再引用（[zerolog](https://github.com/rs/zerolog)）。
- **先判断级别**：`if e := log.Debug(); e.Enabled()` 只在启用时构造字段（[zerolog](https://github.com/rs/zerolog#leveled-logging)）。
- **标准库对照**：`log/slog` 零依赖，`LogAttrs` 比可变参数更省；性能弱于 zap/zerolog（[slog](https://pkg.go.dev/log/slog)）。

### 9.5 数据库与 Redis

- **二进制协议**：pgx 直接实现 PostgreSQL wire protocol，类型编解码走二进制（[pgx](https://github.com/jackc/pgx#features)）。
- **预编译缓存**：pgx 自动 prepare + 缓存计划，减少解析开销；注意 schema 变更（[pgx](https://github.com/jackc/pgx#features)）。
- **批量单往返**：pgx 的 Batch 把多条语句合并到一次往返（[pgx](https://github.com/jackc/pgx#features)）。
- **COPY 批量导入**：pgx 支持 `COPY` 协议做大批量写入（[pgx](https://github.com/jackc/pgx#features)）。
- **编译期 SQL**：sqlc 从 SQL 生成类型安全代码，运行时无 ORM/反射开销（[sqlc](https://github.com/sqlc-dev/sqlc)）。
- **Pipeline**：go-redis 合并多条命令减少 RTT；不是事务，错误需逐条检查（[go-redis](https://github.com/redis/go-redis)）。

### 9.6 压缩

- **汇编/SIMD**：klauspost/compress 对 zstd/s2/flate 关键路径写 amd64/arm64 汇编（[klauspost/compress](https://github.com/klauspost/compress)）。
- **对象池化**：复用 encoder/decoder 与哈希表，降低高并发分配；池化对象需 `Reset`（[klauspost/compress](https://github.com/klauspost/compress)）。
- **无状态压缩**：大量低活跃 compressor 用 stateless 模式避免常驻内存，压缩率与速度下降（[stateless](https://github.com/klauspost/compress#stateless-compression)）。
- **并行 gzip**：pgzip 把大文件分块并行压缩，仅大文件受益（[pgzip](https://github.com/klauspost/pgzip)）。

## 10 操作系统层优化：io_uring、零拷贝、DMA 与内核参数

> 编号 `I61`–`I76`，出处见 [11-method-index.md](11-method-index.md)。先确认瓶颈在系统调用/内核路径，再考虑绕过它；大多数业务服务不需要 io_uring 或 DMA。

### 10.1 先分清层次

```text
应用层（缓冲/批量/并发） → 系统调用（epoll/io_uring） → 内核（page cache/O_DIRECT） → 硬件（DMA/AF_XDP/RDMA）
```

- 用 `strace -c -f`、`perf trace` 先看 syscall 数量与耗时；如果时间在 GC、序列化或锁上，换 IO 模型没有用。
- Go 的 netpoller 在 Linux 用 epoll、BSD/macOS 用 kqueue、Windows 用 IOCP；每个连接一个 goroutine 由运行时调度，**阻塞式 syscall 会占住 M**（[runtime netpoll](https://github.com/golang/go/blob/master/src/runtime/netpoll.go)）。

### 10.2 io_uring：批量提交与共享环

- 机制：用户态与内核共享 SQ/CQ 环，填 SQE 后一次 `io_uring_enter` 批量提交；CQE 带 `user_data` 与 `res`，完成顺序不保证（[io_uring(7)](https://man7.org/linux/man-pages/man7/io_uring.7.html)）。
- 进阶：`IORING_SETUP_SQPOLL` 让内核线程轮询 SQ，省掉 enter 调用；`IORING_REGISTER_BUFFERS`/`REGISTER_FILES` 注册缓冲与 fd，减少每次映射/查找（[io_uring_setup(2)](https://man7.org/linux/man-pages/man2/io_uring_setup.2.html) · [registered buffers](https://man7.org/linux/man-pages/man7/io_uring_registered_buffers.7.html)）。
- 适用：高 IOPS 小请求、文件与网络混合、需要一次提交大量操作；简单 HTTP/JSON 服务通常用不上。
- Go 接入：标准库没有封装，需 `x/sys/unix` 直接调 syscall 或第三方纯 Go 库（如 [hayabusa-cloud/uring](https://github.com/hayabusa-cloud/uring)，较新需评估）或 cgo 绑定 [liburing](https://github.com/axboe/liburing)；Go 运行时尚未在 netpoller 中采用 io_uring（[golang/go#31908](https://github.com/golang/go/issues/31908)）。
- 坑：容器 seccomp/内核 `io_uring_disabled` 可能直接禁用；`io_uring_enter` 阻塞会占 M；SQPOLL 下指针必须在完成前保持有效；注册缓冲会锁定内存（受 `RLIMIT_MEMLOCK` 限制）；同一 TCP 流不要并发多个 send/recv，需用 `IOSQE_IO_LINK` 或 multishot 保证顺序（[io_uring(7)](https://man7.org/linux/man-pages/man7/io_uring.7.html)）。

### 10.3 零拷贝：sendfile、splice、MSG_ZEROCOPY、AF_XDP

| 手段 | 路径 | Go 中的用法 | 限制 |
|---|---|---|---|
| `sendfile` | 文件 → socket | `io.Copy`/`TCPConn.ReadFrom` 的部分路径 | 仅文件到 socket；TLS/压缩会退化为复制（[sendfile(2)](https://man7.org/linux/man-pages/man2/sendfile.2.html)） |
| `splice` | pipe ↔ socket/文件 | 部分 `io.Copy` 组合 | 需要 pipe 中转；并非所有 Reader/Writer 都走（[splice(2)](https://man7.org/linux/man-pages/man2/splice.2.html)） |
| `copy_file_range` | 文件 → 文件 | `x/sys/unix` 直接调用 | 文件系统/内核支持不一（[copy_file_range(2)](https://man7.org/linux/man-pages/man2/copy_file_range.2.html)） |
| `MSG_ZEROCOPY` | 用户缓冲 → 内核 | `SO_ZEROCOPY` + 原始 `Conn`，完成通知走 error queue | 主要用于 TCP；需处理 completion；小包不划算（[kernel doc](https://docs.kernel.org/networking/msg_zerocopy.html)） |
| AF_XDP | NIC ↔ 用户态 UMEM | `github.com/atoonk/go-afxdp` 等 | 需要驱动 zero-copy 支持、CAP_NET_RAW、锁定内存；复杂度极高（[AF_XDP](https://docs.kernel.org/networking/af_xdp.html)） |

- 零拷贝的前提是**不加密、不压缩、不做用户态转换**；TLS/HTTP2/gzip 场景谈零拷贝没有意义。
- 先用 `strace` 看是否已经在用 `sendfile`/`splice`，再决定是否手写。

### 10.4 文件 IO：page cache、mmap、O_DIRECT

- 默认 buffered IO 走 page cache：顺序读有预读收益；随机读大文件可考虑 `mmap` + `madvise`（[mmap(2)](https://man7.org/linux/man-pages/man2/mmap.2.html) · [madvise(2)](https://man7.org/linux/man-pages/man2/madvise.2.html)）。
- `mmap` 省一次复制，但有缺页、回收、SIGBUS（文件被截断）与 32 位地址空间问题；只在随机访问/大文件且 profile 证明 syscall 是瓶颈时用。
- `O_DIRECT` 绕过 page cache：适合自建缓存/数据库；要求缓冲与偏移按块对齐（常见 512B/4K），Go 的 `make([]byte)` 不保证该对齐，需 `mmap` 或对齐分配；小 IO 往往更慢（[open(2)](https://man7.org/linux/man-pages/man2/open.2.html)）。
- `posix_fadvise` 可提示顺序/随机/预读，`fsync`/`fdatasync` 要批量做（[posix_fadvise(2)](https://man7.org/linux/man-pages/man2/posix_fadvise.2.html)）。

### 10.5 DMA 与用户态设备

- DMA 是设备与内存之间的直接传输，通常由内核驱动管理；Go 代码只有通过驱动、AF_XDP、RDMA、VFIO 或 DPDK 才"碰到"DMA（[DMA-API](https://docs.kernel.org/core-api/dma-api.html)）。
- 用户态 DMA 需要**固定、页对齐、常常物理连续**的内存：用 `mmap`/`mlock`/hugepage 分配，不要直接把 Go 堆对象交给设备；`runtime.Pinner` 只保证 Go 指针在 cgo 调用期间不被回收/移动，不是 DMA 安全保证（[runtime.Pinner](https://pkg.go.dev/runtime#Pinner)）。
- VFIO/IOMMU 可把设备直接映射给用户态，但需要 IOMMU 组配置与 ioctl 映射 DMA 区域，复杂且影响安全边界（[VFIO](https://docs.kernel.org/driver-api/vfio.html)）。
- 缓存一致性与内存屏障由驱动/硬件协议决定，不要在 Go 侧假设"写完就能被设备看到"。
- 典型可落地场景：AF_XDP 的 UMEM（库已封装 zero-copy，需驱动支持）、RDMA verbs 库；普通 Web/API 服务不应引入 DMA。

### 10.6 页、huge page、NUMA 与 CPU 亲和

- 大页/THP 可降低 TLB 缺失：`madvise(MADV_HUGEPAGE)`；THP 的系统级设置与 Go 的建议见 [GC Guide](https://go.dev/doc/gc-guide) 与 [kernel THP](https://docs.kernel.org/admin-guide/mm/transhuge.html)。
- Go 没有 NUMA 感知分配器：多进程 + `numactl --membind/--cpunodebind` 比在单进程里折腾更实际（[numa(7)](https://man7.org/linux/man-pages/man7/numa.7.html)）。
- 需要线程级绑核/每线程状态时用 `runtime.LockOSThread` + `sched_setaffinity`；但 goroutine 会被运行时迁移，绑核要谨慎（[sched_setaffinity(2)](https://man7.org/linux/man-pages/man2/sched_setaffinity.2.html)）。
- 容器内 CPU 配额/内存限制交给 Go 1.25+ 的容器感知 GOMAXPROCS 与 `GOMEMLIMIT`，不要盲目再手工覆盖。

### 10.7 文件描述符与 socket 参数

- `RLIMIT_NOFILE` 决定连接上限：用 `unix.Getrlimit/Setrlimit` 或 systemd `LimitNOFILE` 调整，并同步 `net.core.somaxconn`（[getrlimit(2)](https://man7.org/linux/man-pages/man2/getrlimit.2.html)）。
- `SO_REUSEPORT` 多进程共享端口；`TCP_NODELAY` Go 默认开启；keepalive、读写缓冲按 RTT/带宽积设置，内核通常会把 `SO_RCVBUF/SNDBUF` 翻倍（[tcp(7)](https://man7.org/linux/man-pages/man7/tcp.7.html) · [socket(7)](https://man7.org/linux/man-pages/man7/socket.7.html)）。
- 高吞吐可评估 BBR、`SO_BUSY_POLL`、`SO_INCOMING_CPU`；通过 `net.ListenConfig.Control`/`Dialer.Control` 设置，改动前先压测。
- 不要为了"性能"盲目调大缓冲区：会增加内存与延迟，按实际 BDP 计算。

### 10.8 观测与验证

- syscall：`strace -c -f -p <pid>`、`perf trace`；看数量、占比、错误码。
- 存储：`iostat -x`、`fio` 基线；网络：`ss -ti`、`iperf3`；内核：`bpftrace`、`perf stat`。
- Go 侧：`go tool trace` 看 syscall 阻塞与调度；`/proc/<pid>/io` 看读写字节与 syscall 次数。
- 结论必须来自目标内核/文件系统/网卡；同一份代码在 ext4 与 NVMe、veth 与物理网卡上结论可能相反。
- **虚拟化/容器/qemu 会改变结论**：页缓存、块层、网卡特性、syscall 开销都可能不同。OS 层调优前请用户提供目标内核与负载机；没有时只做方案说明，不承诺收益。

### 10.9 反模式

- 没有 syscall profile 就上 io_uring/AF_XDP/O_DIRECT。
- 在 TLS/压缩链路上追求零拷贝。
- 把 Go 堆内存直接交给设备做 DMA，或假设 GC 不会复用。
- 在容器里假设 io_uring 可用（seccomp/内核开关可能禁用）。
- 只测吞吐不看 P99 与 CPU 占用；零拷贝可能把成本转移到 completion/轮询。
- 忽略 `ulimit -l`/`RLIMIT_MEMLOCK`，导致注册缓冲或 AF_XDP 初始化失败。
