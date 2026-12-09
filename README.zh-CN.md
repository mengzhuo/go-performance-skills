# Go 性能技能（Go Performance Skills）

**以测量为前置条件的 Go 性能工程方法，打包为一个 agent skill。**

中英双语 README · 技能正文为简体中文 · MIT · 面向 Go 1.24+，覆盖到 1.27

---

## 这是什么

这个仓库是一个技能：[SKILL.md](SKILL.md) 加 [references/](references) 下的十二个专题章节。
加载 `SKILL.md` 后，agent 得到三样东西：(a) 从"症状"到"章节"的路由表；(b) 三条决定"要不要做"的铁律；
(c) 强制的证据链——基线 → profile → 改动 → benchstat → 回退方案。

它不是基准套件、不是 linter、也不是库。它是给人和 agent 用的操作规程：Go 代码做性能工作时，
该测什么、怎么看、动哪个杠杆、什么时候停。

技能面向 **Go 1.24+**，并且就地标注只在 1.25 / 1.26 / 1.27 才成立的特性。目标读者是库与服务的维护者、
代码评审者，以及 AI 编码 agent。

## 仓库结构

| 路径 | 行数 | 作用 | 方法编号 |
|---|---:|---|---|
| [SKILL.md](SKILL.md) | 130 | 路由：三条铁律、10 分钟工作流、症状→手段表、版本要点、命令速查 | — |
| [references/00-workflow.md](references/00-workflow.md) | 101 | 决定"要不要优化"；经济学、目标设定、冲突裁决 | `W` |
| [references/01-profiling.md](references/01-profiling.md) | 250 | 基准（`b.Loop`）、pprof、trace、Flight Recorder、GODEBUG | `P` |
| [references/02-memory-gc.md](references/02-memory-gc.md) | 168 | 分配成本、逃逸分析、`sync.Pool`、GOGC/`GOMEMLIMIT`、Green Tea GC | `M` |
| [references/03-data-structures.md](references/03-data-structures.md) | 141 | 切片、字符串、map、结构体布局、缓存行为 | `D` |
| [references/04-concurrency.md](references/04-concurrency.md) | 184 | 有界并发、mutex/channel/atomic、伪共享、泄漏 | `C` |
| [references/05-io-network.md](references/05-io-network.md) | 235 | IO 缓冲、`net/http`、JSON v2、io_uring、零拷贝、DMA、内核参数 | `I` |
| [references/06-compiler-build.md](references/06-compiler-build.md) | 214 | 内联、BCE、PGO、构建标志、cgo、arm64/riscv64 调优 | `K` |
| [references/07-libraries.md](references/07-libraries.md) | 190 | 选库、评分卡、供应链、ADR | `L` |
| [references/08-checklist.md](references/08-checklist.md) | 118 | 审查清单、反模式、性能 PR 模板 | `R` |
| [references/09-sources.md](references/09-sources.md) | 126 | 官方与社区来源；版本策略 | — |
| [references/10-go-team.md](references/10-go-team.md) | 183 | Go 团队自己怎么做优化（编译器、运行时、基准） | `G` |
| [references/11-method-index.md](references/11-method-index.md) | 333 | 每条方法、编号与至少一个参考链接 | 全部 |

约 2,400 行 Markdown；没有构建步骤，没有运行时依赖。
[scripts/check_links.go](scripts/check_links.go) 是可选的链接/锚点检查器，CI 用它
（[.github/workflows/docs-check.yml](.github/workflows/docs-check.yml)）。

## 它强制的约定

1. **先问要不要做。** 删除 / 缓存 / 批量 / 异步 > 算法与数据结构 > 常数因子。多数"性能问题"止步于此。
2. **不测量不优化。** 可复现基线、能指出热点的 profile、benchstat 判定；p < 0.05，否则回退。
3. **标准库优先。** stdlib → `golang.org/x` → 第三方。每个依赖都是长期负债。

`SKILL.md` 的七步循环是：基线、定位、隔离、单点修改、验证、回归、记录（基线 → 证据 → 改动 → 复测 → 回退）。
另有一条平台前置条件：arm64/riscv64/io_uring/DMA 类工作必须有目标硬件与真实负载；QEMU 只能验正确性。

## 怎么用

### 作为 agent skill

把目录放成 `<skills-dir>/go-performance/SKILL.md`。无需构建、无需配置。Claude Code、DeepSeek Harness
等宿主都识别"带 `name`/`description` frontmatter 的 `SKILL.md` + 附属文件"这种结构。

会路由进本技能的提示词：

- "给这个 benchmark 做 profile，判断瓶颈是分配还是算法。"
- "审这段热路径的分配、锁范围与边界检查；只提一个改法，并给出证据。"
- "我们要升级到 Go 1.27，哪些手写优化已经没必要了？"

### 作为手册

从 `SKILL.md` 的症状表进，只读一个章节。[references/11-method-index.md](references/11-method-index.md)
把每条结论映射到编号（`W01`、`P04`、`M12`……）和出处，评审意见可以直接引用"方法 D17"。

## 版本覆盖

| Go | 对性能工作的影响 |
|---|---|
| 1.24 | `testing.B.Loop` 成为基准的默认写法 |
| 1.25 | 容器感知 `GOMAXPROCS`、Flight Recorder、`testing/synctest`、实验性 Green Tea GC |
| 1.26 | Green Tea GC 默认、cgo 调用开销约降 30%、实验性 `simd/archsimd`、更多切片底层数组栈分配 |
| 1.27 | `encoding/json` 由 v2 实现、新增 `uuid` 包、`goroutineleak` profile、size-specialized malloc、实验性可移植 `simd` |

每条结论的最低版本在对应章节就地标注。

## 贡献约定

- 一条方法 = 一行 = 一个编号。编号只追加：不改号、不复用。
- 每条结论都带最小 Go 版本和链接。"官方"指 go.dev、pkg.go.dev 或 GOROOT。
- 每个代码块要么能编译，要么标为 `text` 并注明是伪代码。
- 通用章节保持通用：不放项目或客户专有标识符。
- `SKILL.md` 只做路由，细节放 `references/`。

## 许可证

MIT © 2026 Meng Zhuo，见 [LICENSE](LICENSE)。
