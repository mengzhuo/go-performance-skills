# 编译期、构建、架构与底层优化

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `K`）。

## 1. 内联

- 成本预算约 80 个 AST 节点；超预算不内联。
- 闭包、`defer`、`recover`、`select`、`//go:noinline`、无函数体等会阻止内联。
- 小函数拆出来常能同时获得内联与栈分配；但过度拆分增大代码体积、挤占指令缓存。

```bash
go build -gcflags=-m=3 ./...   # 查看内联与逃逸决策
go build -gcflags=all=-l ./... # 关闭内联，对比行为/性能
```

经验：热路径上的"一行包装"通常值得内联；带错误处理的函数往往因复杂度无法内联，可把错误路径与快路径分离。

## 2. 边界检查消除（BCE）

Go 的 prove pass 能证明索引安全时消除边界检查。常见模式：

```go
// 同时证明下界与上界，编译器才能消掉循环内的检查
if n <= 0 || n > len(s) {
	return 0
}
_ = s[n-1] // 提示：0 <= n-1 < len(s)
sum := 0
for i := 0; i < n; i++ {
	sum += s[i]
}
return sum
```

- 只证明 `n <= len(s)` 不够：负数下标仍需检查，必须同时让编译器知道 `n >= 1`。
- `for i := range s` 天然安全，优先使用；需要索引上限时才考虑提示。
- 验证：`go build -gcflags=-d=ssa/check_bce/debug ./...` 应不再对该循环报 `Found IsInBounds`。
- 上述提示写法脆弱：Go 版本升级、代码微调都可能失效，只在热点循环使用并复测。
- 不要为了 BCE 引入不安全的 `unsafe` 索引。

## 3. PGO（Profile-Guided Optimization）

```bash
# 采集生产 CPU profile，保存为 main 包目录下的 default.pgo
go build ./cmd/app           # Go 1.21+ 默认 -pgo=auto
go build -pgo=off ./cmd/app  # 关闭
go build -pgo=cpu.pprof ./cmd/app
```

- 官方 1.22 基准：约 2%–14% 提升；主要来自更激进的内联与去虚拟化。
- profile 必须代表性；微基准不适合作为 PGO 输入。
- 多份 profile 合并：`go tool pprof -proto a.pprof b.pprof > merged.pprof`。
- PGO 对源码变化有"优雅降级"：函数改名/移动会丢失部分匹配。
- 新增代码首次构建不会得到 PGO 优化。
- 代价：首次构建变慢、二进制略大。
- 跨 GOOS/GOARCH 可复用同一 profile，但平台相关代码不会被优化。

## 4. 构建标志

| 标志 | 作用 | 注意 |
|---|---|---|
| `-trimpath` | 去除本机路径，可复现构建 | 推荐 |
| `-ldflags="-s -w"` | 去掉符号表/DWARF | 体积变小；保留符号文件用于排查 |
| `-buildvcs=false` | 不嵌入 VCS 信息 | 构建环境无 git 时有用 |
| `GOAMD64=v2/v3/v4` | 使用更高指令集 | 需确认部署 CPU 支持 |
| `GOEXPERIMENT=...` | 实验特性开关 | 见第 7 节 |
| `-race` | 竞态检测 | 仅测试，性能下降 5–20 倍 |
| `-asan` / `-msan` | 内存检测（需 cgo） | 仅测试 |

## 5. 汇编与 SIMD

### 何时写汇编

- 只有 profile 证明热点、且 Go 无法表达（如特定 SIMD 指令）时才考虑。
- 收益可能是 10 倍，也可能是 0 或更慢（无法内联、调用开销）。
- 维护成本高：必须提供纯 Go 版本（`purego` build tag），并在新 Go 版本上复测能否删除。
- 工具：`go tool objdump -s 函数 二进制`、`go build -gcflags=-S`、avo（Go 汇编生成器）、`asmfmt`。

### SIMD

- Go 1.26：实验性 `simd/archsimd`（`GOEXPERIMENT=simd`），面向 amd64 等架构。
- Go 1.27：新增可移植、向量宽度无关的 `simd` 包（实验），同一 API 可跨架构使用；`archsimd` 扩展 arm64 Neon 与 wasm。
- API 尚未稳定，生产使用需锁定版本并准备回退。
- 绝大多数业务代码不应手写 SIMD；先看算法与内存布局。

## 6. cgo

- cgo 调用有固定开销（栈切换、参数封送）。
- **Go 1.26 将 cgo 基础开销降低约 30%**，但跨边界仍然昂贵。
- 减少调用次数：批处理、把循环放进 C 侧、缓存结果。
- 遵循指针传递规则（`cgo` 文档）；不要把 Go 指针长期存进 C。
- 需要静态交叉编译时设 `CGO_ENABLED=0`，确认依赖不强制 cgo。
- 性能敏感路径可考虑纯 Go 替代实现。

## 7. GOEXPERIMENT 速查

| 实验 | 版本 | 作用 |
|---|---|---|
| `greenteagc` / `nogreenteagc` | 1.25 实验 / 1.26 默认 | 新 GC；1.26 起用 `nogreenteagc` 关闭 |
| `jsonv2` / `nojsonv2` | 1.25 实验 / 1.27 默认 | 新 JSON 实现；1.27 起用 `nojsonv2` 回退 |
| `simd` | 1.26/1.27 实验 | SIMD 包 |
| `nosizespecializedmalloc` | 1.27 | 关闭小对象尺寸特化分配（计划 1.28 移除） |

## 8. 二进制体积与启动

- `-ldflags="-s -w"` 减体积；`-trimpath` 提升可复现性。
- 启动慢：`GODEBUG=inittrace=1` 看 init 的耗时与分配；把重初始化改为懒加载。
- 大量全局变量/大 map 的初始化会拖慢启动并增加常驻内存。
- 插件/动态加载场景注意 `plugin` 的限制（平台、版本一致性）。

## 9. 诊断命令

```bash
go build -gcflags=-S ./pkg        # 输出汇编
go tool objdump -s 'pkg.Func' bin # 反汇编指定函数
go build -gcflags=-m=3 ./...      # 内联/逃逸
go version -m bin                 # 查看构建信息（1.18+）
go tool nm bin | grep Func        # 符号
```

Linux 上可配合 `perf`（`perf record -g ./app`）看硬件事件；Windows 可用 WPA/ETW，macOS 用 Instruments。Go 的 pprof 仍是首选起点。

## 10. 架构相关优化（arm64 / riscv64 / amd64）

> 编号 `K20`–`K31`，出处见 [11-method-index.md](11-method-index.md)。原则：**先选对目标级别，再按特性检测分派，最后才手写汇编/SIMD**。
>
> **调优前置条件**：架构调优只在目标硬件与真实负载上成立。qemu 只能验证编译/正确性，不能作为性能结论。若用户要求针对 arm64/riscv64 调优，先请其提供目标机器（同型号 CPU/OS/内核）或可复现的负载与指标；拿不到就只给候选方案、静态检查与验证计划，并明确说明局限，不要承诺提升幅度。

### 10.1 目标架构与构建标签

- 用 `GOARCH` 交叉编译：`GOOS=linux GOARCH=arm64 go build ./...`、`GOARCH=riscv64`。
- 用文件后缀或构建标签隔离实现：`foo_arm64.go`、`foo_riscv64.go`，或 `//go:build arm64 && !purego`。
- 特性级别对应构建标签：`amd64.v1`–`amd64.v3`、`arm64.v8.0`–`arm64.v9.5`、`riscv64.rva20u64`/`riscv64.rva22u64`；设置高版本会同时满足低版本标签，判断"不支持"用 `!amd64.v2`（[go help buildconstraint](https://pkg.go.dev/cmd/go#hdr-Build_constraints)）。
- 不要用 `runtime.GOARCH` 做热路径分支：编译期标签/文件后缀零成本，运行时分支还会阻止内联。

### 10.2 微架构级别

| 变量 | 适用 | 取值（当前工具链） | 默认 |
|---|---|---|---|
| `GOAMD64` | amd64 | `v1`、`v2`、`v3`、`v4` | `v1` |
| `GOARM64` | arm64 | `v8.0`–`v8.9`、`v9.0`–`v9.5`，可加 `,lse`、`,crypto` | `v8.0` |
| `GORISCV64` | riscv64 | `rva20u64`、`rva22u64`（Go 1.25+ 支持 `rva23u64`） | `rva20u64` |

> 取值随 Go 版本扩展，以目标版本的 `go help environment` 为准。

- arm64：`lse`（原子指令）从 `v8.1` 起默认启用；只有 `v8.0` 硬件且支持 LSE 时才写 `GOARM64=v8.0,lse`（[go 环境变量](https://go.dev/doc/install/source#environment)）。
- amd64：`v2` 要求 SSE4.2/POPCNT，`v3` 要求 AVX2/BMI/FMA，`v4` 要求 AVX-512；**按部署机最低能力选**，否则会 illegal instruction（[Go wiki](https://go.dev/wiki/MinimumRequirements#amd64)）。
- riscv64：`rva22u64`/`rva23u64` 会启用更新的必选扩展，需确认目标内核/硬件支持（[Go 1.25](https://go.dev/doc/go1.25)）。

### 10.3 运行时特性检测与回退

```go
import "golang.org/x/sys/cpu"

if cpu.ARM64.HasATOMICS { /* 用 LSE 路径 */ }
if cpu.ARM64.HasSVE    { /* SVE 手写实现（如有） */ }
if cpu.RISCV64.HasV    { /* RVV 路径 */ }
if cpu.X86.HasAVX2     { /* AVX2 路径 */ }
```

- `x/sys/cpu` 提供 `ARM64.HasATOMICS/HasSVE/HasSHA2…`、`RISCV64.HasV/HasZba/HasZvkn/VLENB`、`X86.HasAVX2/HasFMA…` 等标志（[x/sys/cpu](https://pkg.go.dev/golang.org/x/sys/cpu)）。
- 必须保留纯 Go 回退路径；用 `GODEBUG=cpu.all=off` 或 `cpu.<扩展>=off` 验证回退（[Diagnostics](https://go.dev/doc/diagnostics)）。
- 不要只看 CPUID/auxv 就假设内核支持：AVX 需要 OS 保存 XMM/YMM 状态，x/sys/cpu 已处理该条件。

### 10.4 原子、对齐与内存序

- Go 内存模型与架构无关，但 arm64/riscv64 是弱内存序：缺同步的代码更容易暴露问题；用 `sync/atomic`、channel、mutex，不要靠 `runtime.Gosched` 或空循环（[Go 内存模型](https://go.dev/ref/mem)）。
- 不要用 `unsafe` 构造未对齐的 64 位原子访问；arm64/riscv64 上可能 fault。结构体字段按自然对齐放置，32 位平台尤其注意 8 字节对齐（[sync/atomic](https://pkg.go.dev/sync/atomic)）。
- riscv64 的 `HasFastMisaligned` 表示非对齐访问是否"快"：快也不代表原子，别把性能特性当正确性保证。
- `-race` 在 arm64/riscv64 上同样可用，是验证同步正确性的首选。

### 10.5 页大小、缓存行与伪共享

- 页大小不要硬编码 4K：`os.Getpagesize()` 在 Linux/arm64 可能是 4K/16K/64K，Darwin/arm64 常见 16K；大页/THP 见 GC Guide。
- 缓存行也不要假设 64B：用 `cpu.CacheLinePad` 或实测填充，避免伪共享；不同平台行宽可能不同（Apple Silicon 等需实测）。
- NUMA/多 die 的 arm64 服务器上，跨节点分配会显著变慢；压测时固定 CPU/内存绑定。

### 10.6 浮点、FMA 与数值可复现

- Go 1.25 起 `GOAMD64=v3` 会使用 FMA，可能改变浮点结果；要阻止融合可用显式转换 `float64(a*b) + c`（[Go 1.25](https://go.dev/doc/go1.25)）。
- 不同架构的 FMA/舍入策略可能不同；对数值可复现性敏感（金融、科学计算）时，避免依赖未指定的融合，并在目标架构上跑黄金测试。
- 需要严格 IEEE 行为时用 `math.FMA` 显式表达，或拆分中间结果并测试。

### 10.7 SIMD 与汇编

- Go 1.26 实验 `simd/archsimd`（`GOEXPERIMENT=simd`）；Go 1.27 增加可移植 `simd` 包，并支持 arm64 Neon 与 wasm 128-bit（[Go 1.26](https://go.dev/doc/go1.26) · [Go 1.27](https://go.dev/doc/go1.27)）。
- amd64 可用 AVX2/AVX-512（`archsimd` 的 256/512 位类型），arm64 用 Neon；riscv64 的 RVV 需手写汇编或第三方，先检测 `cpu.RISCV64.HasV`。
- 手写汇编按架构分文件（`_amd64.s`、`_arm64.s`、`_riscv64.s`），必须提供纯 Go 回退；`avo` 主要面向 amd64，arm64/riscv64 多用 `asmfmt` + 手写。
- 先用 `go build -gcflags=-S` 和 `go tool objdump` 确认编译器已生成的指令；多数业务代码不需要手写 SIMD。

### 10.8 硬件加速的 crypto/hash

- arm64 的 AES/SHA/PMULL/CRC32 扩展、amd64 的 AES-NI/SHA-NI 会被标准库在支持时自动选用；可用 `cpu.ARM64.HasAES`、`cpu.X86.HasAVX2` 判断（[x/sys/cpu](https://pkg.go.dev/golang.org/x/sys/cpu)）。
- riscv64 的 `Zvk*`（AES/SHA/GCM）可用 `cpu.RISCV64.HasZvkn` 检测，但标准库是否使用取决于 Go 版本，需查源码并用基准确认。
- 用 `GODEBUG=cpu.all=off` 对比回退路径的正确性与性能，避免只在支持硬件扩展的机器上测试。

### 10.9 跨架构验证：qemu 验正确性，真机验性能

- 交叉编译只能保证"能编译"；qemu-user 只能进一步验证"跑得对"：
  `GOOS=linux GOARCH=arm64 go test -exec="qemu-aarch64 -L /usr/aarch64-linux-gnu" ./...`
  `GOOS=linux GOARCH=riscv64 go test -exec="qemu-riscv64 -L /usr/riscv64-linux-gnu" ./...`
- **qemu 的耗时、吞吐、缓存行为都不代表真机**：指令翻译、无真实 cache/NUMA/网卡、系统调用路径都不同；连"相对快慢"也不可靠。qemu 只能做功能正确性/崩溃的粗筛，不能写进任何性能结论。
- 调优前向用户索取（缺一不可）：目标 CPU 型号与特性（LSE/SVE/RVV 等）、OS/内核版本、Go 版本、可运行的负载或压测脚本、要改善的指标（P99/吞吐/CPU）、机器访问方式（ssh/容器/CI runner）。
- 有真机：`perf stat`/`perf record` + pprof + benchstat，按 `GOARCH`/CPU 型号分开比较。
- 无真机：输出"候选方案 + 验证计划 + 预期风险"，明确标注"未在目标硬件验证"；不要给具体百分比承诺。
- Go 团队用 `gomote` 调度真实 arm64/riscv64 机器做基准与测试（[gomote](https://pkg.go.dev/golang.org/x/build/cmd/gomote)）；CI 至少覆盖目标 `GOARCH` 的编译 + `-race` 单测，有条件的加原生 runner。

### 10.10 反模式

- 在 amd64 上写死 `GOAMD64=v3` 后发布到只支持 SSE2 的机器。
- 假设 4K 页或 64B 缓存行，导致 arm64/Apple Silicon 上性能或正确性问题。
- 用 `unsafe` 做未对齐原子/指针转换，在 arm64/riscv64 上崩溃。
- 只在开发机（常见 amd64）跑基准，就断定 arm64 的优化有效。
- 为某个架构手写汇编却没有纯 Go 回退，CI 无法覆盖其他平台。


### 10.11 SIMD kernel 与结构体 offset 同步

手写 SIMD/汇编只要直接写结构体字段，就把布局变成了 ABI。

规则：

- 结构体字段重排、尺寸变化后，必须全量搜索汇编里的硬编码 offset。
- 例如 ASCII 填充 kernel 若默认 rune 在 offset 0，而重排后 offset 0 是
  指针，会写坏内存；必须同步为实际 offset。
- amd64 与 arm64 的 kernel 分开检查。
- 用 unsafe.Sizeof/Offsetof 测试固定布局，CI 跑 purego + 交叉编译。
- 每个 kernel 保留 scalar fallback；GODEBUG=cpu.all=off 验证回退。
- 不要对 40 字节这类非 16/32 倍数的记录做想当然的 SIMD 拆分；先 benchmark。

检查命令：

    go test ./...
    GOOS=linux GOARCH=arm64 go build ./...
    GOOS=linux GOARCH=riscv64 go build ./...
