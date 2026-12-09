# Go Performance Skills

**Measurement-first Go performance engineering, packaged as an agent skill.**

Bilingual README · skill body in Simplified Chinese · MIT · targets Go 1.24+, with notes through 1.27

---

## What this is

This repository is one skill: [SKILL.md](SKILL.md) plus twelve reference chapters under [references/](references).
Load `SKILL.md` and an agent gets (a) a routing table from symptom to chapter, (b) three rules that gate
whether optimization work happens at all, and (c) a mandatory evidence trail — baseline → profile → change →
benchstat → rollback plan.

It is not a benchmark suite, a linter, or a library. It is operating instructions for a human or an agent
doing performance work on Go code: what to measure, how to interpret it, which lever to pull, and when to stop.

The skill targets **Go 1.24+** and marks features that only exist in 1.25 / 1.26 / 1.27. It is written for
library and service maintainers, code reviewers, and AI coding agents.

## Repository layout

| Path | Lines | Role | Method IDs |
|---|---:|---|---|
| [SKILL.md](SKILL.md) | 130 | Router: three rules, 10-minute workflow, symptom→lever table, version notes, command cheat sheet | — |
| [references/00-workflow.md](references/00-workflow.md) | 101 | Decide *whether* to optimize; economics, goal setting, conflict arbitration | `W` |
| [references/01-profiling.md](references/01-profiling.md) | 250 | Benchmarks (`b.Loop`), pprof, trace, Flight Recorder, GODEBUG | `P` |
| [references/02-memory-gc.md](references/02-memory-gc.md) | 168 | Allocation cost, escape analysis, `sync.Pool`, GOGC/`GOMEMLIMIT`, Green Tea GC | `M` |
| [references/03-data-structures.md](references/03-data-structures.md) | 141 | Slices, strings, maps, struct layout, cache behaviour | `D` |
| [references/04-concurrency.md](references/04-concurrency.md) | 184 | Bounded concurrency, mutex/channel/atomic, false sharing, leaks | `C` |
| [references/05-io-network.md](references/05-io-network.md) | 235 | IO buffering, `net/http`, JSON v2, io_uring, zero-copy, DMA, kernel knobs | `I` |
| [references/06-compiler-build.md](references/06-compiler-build.md) | 214 | Inlining, BCE, PGO, build flags, cgo, arm64/riscv64 tuning | `K` |
| [references/07-libraries.md](references/07-libraries.md) | 190 | Library discovery, scorecard, supply chain, ADR | `L` |
| [references/08-checklist.md](references/08-checklist.md) | 118 | Review checklist, anti-patterns, performance PR template | `R` |
| [references/09-sources.md](references/09-sources.md) | 126 | Official and community sources; version policy | — |
| [references/10-go-team.md](references/10-go-team.md) | 183 | How the Go team itself optimizes (compiler, runtime, benches) | `G` |
| [references/11-method-index.md](references/11-method-index.md) | 333 | Every method, its ID and at least one reference link | all |

Roughly 2,400 lines of Markdown, no build step, no runtime dependencies.
[scripts/check_links.go](scripts/check_links.go) is an optional link/anchor checker used by CI
([.github/workflows/docs-check.yml](.github/workflows/docs-check.yml)).

## The contract it enforces

1. **Ask whether to optimize at all.** Delete / cache / batch / go async beats algorithm work, which beats
   constant-factor tuning. Most "performance problems" die at this question.
2. **No measurement, no change.** A reproducible baseline, a profile that names the hot path, and a benchstat
   verdict; p < 0.05 or the change is reverted.
3. **Standard library first.** stdlib → `golang.org/x` → third party. Every dependency is a long-term liability.

The seven-step loop in `SKILL.md` is: baseline, locate, isolate, change one thing, verify, regression-test,
record (baseline → evidence → change → re-measure → rollback). There is also a platform precondition:
arm64/riscv64/io_uring/DMA work requires the target hardware and a real workload; QEMU proves correctness only.

## Using it

### As an agent skill

Copy the directory so the entry point lands at `<skills-dir>/go-performance/SKILL.md`. There is nothing to
build and no configuration. Claude Code, DeepSeek Harness and similar hosts all recognise a `SKILL.md` with
`name`/`description` frontmatter plus supporting files.

Prompts that route into it:

- "Profile this benchmark and tell me whether the allocation or the algorithm is the problem."
- "Review this hot path for allocations, lock scope and bound checks; propose one change with evidence."
- "We are moving to Go 1.27 — which of our hand-written optimizations are now obsolete?"

### As a handbook

Start at `SKILL.md`, follow the symptom table, then read exactly one chapter. `references/11-method-index.md`
maps every claim to an ID (`W01`, `P04`, `M12`, …) and a source, so a review comment can cite
"method D17" instead of re-arguing the point.

## Version coverage

| Go | What changes for performance work |
|---|---|
| 1.24 | `testing.B.Loop` becomes the default benchmark shape |
| 1.25 | Container-aware `GOMAXPROCS`, Flight Recorder, `testing/synctest`, experimental Green Tea GC |
| 1.26 | Green Tea GC default, ~30% cheaper cgo calls, experimental `simd/archsimd`, more stack-allocated slice backing stores |
| 1.27 | `encoding/json` backed by v2, `uuid` package, `goroutineleak` profile, size-specialized malloc, portable experimental `simd` |

Each chapter states the minimum version inline where it matters.

## Contributing

- One method = one row = one ID. IDs are append-only; never renumber, never reuse.
- Every claim carries a minimum Go version and a link. "Official" means go.dev, pkg.go.dev or GOROOT.
- Every code block must compile, or be fenced as `text` and labelled pseudo-code.
- Generic chapters stay generic: no project- or customer-specific identifiers.
- Keep `SKILL.md` a router. Depth belongs in `references/`.

## License

MIT © 2026 Meng Zhuo. See [LICENSE](LICENSE).
