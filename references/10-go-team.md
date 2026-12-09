# Go 团队怎么优化：来自官方仓库的方法

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `G`）。

来源：`golang/go`（编译器、运行时、codegen 测试）、`golang/perf`、`golang/benchmarks`，以及 Go 团队维护者撰写的设计文档与博客。以下均为可复现的具体做法，不是二手转述。

## 1. 编译器组：内联的真实规则

`src/cmd/compile/internal/inline/inl.go` 的常量与注释给出了内联的精确模型：

| 参数 | 值 | 含义 |
|---|---|---|
| `inlineMaxBudget` | 80 | 默认可内联的成本上限（AST 节点权重） |
| `inlineExtraCallCost` | 57 | 非叶子调用一次的额外成本 |
| `inlineBigFunctionNodes` | 5000 | 节点数超过即视为"大函数" |
| `inlineBigFunctionMaxCost` | 20 | 内联进大函数时，被调函数成本上限骤降 |
| `inlineClosureCalledOnceCost` | 800 | 只被调用一次的闭包预算 |
| PGO 热函数预算 | 2000 | 命中 profile 的热函数放宽到 2000 |

默认预算 80，每次非叶子调用额外计 57——所以默认可内联的是**小函数且至多一次调用**，并非"只有叶子函数"；`-l=4` 把这次调用成本降到 1（更激进），不是允许非叶子函数的前提。`defer`/`recover`/`go` 仍会阻止内联；闭包在 Go 1.27 默认允许内联（`-d=inlfuncswithclosures` 默认 1），旧版本默认拒绝。

**对业务代码的含义：**

- 热路径函数控制在 ~80 成本以内；把大函数拆小，否则热调用点内联不进去（大函数预算只有 20）。
- 收敛可内联函数的形状：少 `defer`/`recover`/`go`；把错误处理与快路径分开，避免调用次数把成本推过预算。
- 用 `-gcflags=-m=2` 看 `cannot inline ...: reason`，按原因改，而不是猜；`-m=3` 更细（含内联体与更多决策），排查时按需升级。
- PGO 会把热函数预算提到 2000——先 profile，再 PGO，收益来自这里。

```bash
go build -gcflags=-m=2 ./...        # 内联原因
go build -gcflags=-m=2 -gcflags=-l ./... # 关闭内联做对照
```

## 2. 编译器组：用 SSA 工具定位，而不是猜

`src/cmd/compile/README.md` 与 `internal/ssa/README.md` 列出的官方工作流：

```bash
GOSSAFUNC=Foo go build                       # 生成 ssa.html，逐 pass 查看
GOSSAFUNC=pkg.Foo go build                   # 包限定
GOSSAFUNC="pkg.Foo:sccp,generic deadcode" go build  # 只看指定 pass
GOSSAFUNC=Bar+ go build                      # 非 HTML，输出到 stdout

go build -gcflags=-d=ssa/check_bce/debug ./...  # 打印边界检查信息
go build -gcflags=-d=ssa/prove/debug=2 ./...    # prove pass 细节
go build -gcflags=-d=ssa/help                   # 所有 SSA 调试开关
go build -gcflags=-d=help                       # 所有调试开关
go build -gcflags=-W ./...                      # 类型检查后的语法树
go build -gcflags=-S ./...                      # 汇编
go tool compile -bench=out.txt x.go             # 编译器各阶段耗时
```

**方法：** 先确认瓶颈函数，再用 `GOSSAFUNC` 看优化前后的 SSA；如果边界检查没被消除，用 `check_bce`/`prove` 看原因（通常是证明不出 `0 <= i < len`），再决定是否值得加提示。

## 3. 编译器组：codegen 测试就是"官方优化清单"

`test/codegen/` 用正则匹配汇编，断言编译器会做哪些变换。目录本身就是分类清单：

| 文件 | 覆盖的优化 |
|---|---|
| `test/checkbce.go`、`test/bounds.go`（在 `test/` 而非 codegen） | 边界检查消除用例 |
| `arithmetic.go` / `multiply.go` / `shift.go` | 强度削减、常量折叠、除法优化 |
| `bitfield.go` / `bits.go` / `bmi.go` | 位域与位操作指令 |
| `condmove.go` / `compare_and_branch.go` | 条件传送、比较分支融合 |
| `atomics.go` / `writebarrier.go` | 原子指令、写屏障 |
| `slices.go` / `append.go` / `strings.go` | 切片/字符串运行时调用优化 |
| `simd.go` / `simd_arm64.go` | SIMD 指令 |
| `stack.go` / `alloc.go` | 栈分配、零分配路径 |
| `zerosize.go` / `structs.go` | 零大小对象、结构体布局 |

```bash
go test cmd/internal/testdir -run='Test/codegen' -all_codegen -v
```

**含义：** 这些是当前编译器版本会做、且被汇编测试锁定的优化；不在其中的手写技巧不保证跨版本有效。写 micro-opt 前先查这里，避免重复劳动。

## 4. 编译器组：A/B 验证的官方工具链

`cmd/compile/README.md` 的 Tips 一节给出了团队级验证方法：

```bash
# 基准对比：官方建议 -count=20
go test -bench=SomeBenchmarks -count=20 > new.txt
toolstash restore
go test -bench=SomeBenchmarks -count=20 > old.txt
benchstat old.txt new.txt
```

- `toolstash -cmp`：确认重构前后生成的目标文件完全一致（编译器的"行为不变"证明）。
- `compilebench`：编译器自身的速度基准。
- `perflock`（Austin Clements，Go 团队成员）：锁定 CPU 频率，降低基准噪声。
- `bent`（x/benchmarks）：在容器里跑大规模社区基准套件。
- `go.godbolt.org`：对比不同版本/写法的汇编。

## 5. 运行时组：G/M/P 与"按 P 分片"

`src/runtime/HACKING.md`：

- Go 调度器管理 G（goroutine）、M（OS 线程）、P（执行资源）。P 的数量恒等于 `GOMAXPROCS`。
- 原文：P 是"per-CPU state"，是**放置需要分片（sharded）的状态的好地方**——这正是无锁/低竞争设计的范本。
- 用户代码可用 `runtime.GOMAXPROCS(0)` 做分片数，把计数器、缓冲、随机数状态按 P/worker 分开，最后合并。

**运行时对原子操作的态度**（可直接借用）：

- 只在必要时用 atomic；已被锁保护的访问用普通读写即可。
- 非原子访问能让 race detector 检查你的假设，也更快；原子访问会"骗过"竞态检测。
- 任何非原子访问共享变量，都要注释说明它被什么保护。
- 原则："Don't be too clever." 性能重要，正确性更重要。

**阻塞语义（运行时内部）**：`runtime` 的 `mutex` 直接阻塞 M、不经过调度器；`gopark` 只阻塞 G。业务代码用的 `sync.Mutex` 走信号量，阻塞的是 G，可以借用的是这条原则：能让 G 阻塞就别占住 M（阻塞式 syscall 会占住线程）。

**其他事实：** goroutine 初始栈约 2K，按需增长；增长需要复制栈，深递归/大栈帧有成本。

## 6. 运行时组：trace 的正确用法

`docs` 与 2024 年 trace 博客（Michael Knyszek）：

- trace 的强项是看"**没有在执行**的时间"——大量 goroutine 阻塞在同一 channel/锁上，CPU profile 里看不到，trace 里一目了然。
- Go 1.21 把 trace 开销从 10–20% 降到 1–2%；1.22 支持分段（可流式分析）；1.25 提供 `runtime/trace.FlightRecorder`。
- 官方建议：抓 trace 时**同时开 CPU profiling**，采样会作为带时间戳的事件进入 trace，能看到更细的执行。
- 先用 `debuglog` 加自定义事件，再考虑改 trace 实现。
- 用 `runtime/trace` 的 `Task`/`Region`/`Log` 把业务语义注入 trace。

## 7. 基准基础设施：micro + macro 两层

`golang/perf`：

- `benchstat`（统计显著性）、`benchfilter`、`benchsave`（上传 perf.golang.org）。
- `benchfmt`/`benchmath` 是底层格式与统计包；基准格式见 proposal `design/14313`。

`golang/benchmarks`：

- 存放 **macro-benchmarks**：`sweet`、`garbage`、`gc_latency`、`http`、`json`、`stats` 等。
- 每个基准编译成独立二进制，输出标准 benchmark 格式，可直接喂给 benchstat；Linux 上依赖 `perf`。
- `bent` 在 Docker 中批量运行这些基准。

**方法：** 微基准（`testing`）定位函数级改动；宏基准（x/benchmarks）验证真实程序；生产 profile 验证线上。三者不可互相替代。

## 8. 从设计文档学取舍

| 文档 | 结论 | 对你的含义 |
|---|---|---|
| Green Tea GC（1.26 默认） | 按页扫描替代按对象扫描，GC CPU 常见降 10%，最高 40% | 对象大小规则、指针密度低的堆更受益；继续减少指针追逐 |
| PGO | 2%–14%，依赖代表性 profile | 生产 profile 放 `default.pgo`；合并多份；定期更新 |
| GC Guide | 分配速率决定 GC 频率；GOMEMLIMIT 控制上限 | 先降分配与存活堆，再调参 |
| Flight Recorder | 常驻缓冲最近几秒 trace | 超时/毛刺时落盘，事后归因 |
| encoding/json/v2（1.27） | 解码显著更快，v2 默认更严格（v1 行为兼容） | 迁移前测行为差异；别依赖宽松解析 |
| size-specialized malloc（1.27） | <80B 分配最多快 30% | 小对象密集路径升级后复测 |
| 容器感知 GOMAXPROCS（1.25） | 按 cgroup CPU 限额自动设置 | 不要盲目手工覆盖 GOMAXPROCS |

## 9. 复刻官方流程（业务代码版）

1. **微基准基线**：`go test -bench . -benchmem -count=20`（官方同级样本量）。
2. **确认热点**：CPU/heap profile；对热点函数 `-gcflags=-m=2` 看内联原因。
3. **看编译器产物**：`GOSSAFUNC` 看 SSA；`-d=ssa/check_bce/debug` 看边界检查。
4. **单点修改**，重新构建，`benchstat` 判定（p < 0.05）。
5. **宏基准/生产 profile** 验证真实收益。
6. 若收益覆盖全程序，再考虑 PGO（`default.pgo`）。
7. **防回归**：把基准纳入 CI，记录阈值；升级 Go 后重跑。

## 10. 命令速查（官方同款）

| 目的 | 命令 |
|---|---|
| 内联原因 | `go build -gcflags=-m=2 ./...` |
| 关闭内联对照 | `go build -gcflags=all=-l ./...` |
| SSA 逐 pass | `GOSSAFUNC=Foo go build` → `ssa.html` |
| 指定 pass | `GOSSAFUNC="pkg.Foo:sccp,generic deadcode" go build` |
| 边界检查 | `go build -gcflags=-d=ssa/check_bce/debug ./...` |
| prove 细节 | `go build -gcflags=-d=ssa/prove/debug=2 ./...` |
| 汇编 | `go build -gcflags=-S ./...` |
| 编译器阶段耗时 | `go tool compile -bench=out.txt x.go` |
| 官方 codegen 测试 | `go test cmd/internal/testdir -run='Test/codegen' -all_codegen -v` |
| 安装基准工具 | `go install golang.org/x/perf/cmd/...@latest` |
| 宏基准 | `GOBIN=$PWD go get golang.org/x/benchmarks/...` 后运行二进制 |

## 11. 维护者原则（摘录）

- "Don't be too clever." —— runtime/HACKING.md 引用内存模型的告诫。
- 原子操作不是默认选项；能证明被保护，就用普通读写。
- 语言/编译器优化处理通用情况；你的代码可以针对自己的数据特化，但要写下假设并测试。
- trace 的价值在于"看见没在跑的时间"。
- PGO 的收益来自代表性 profile，不是"打开一个开关"。
