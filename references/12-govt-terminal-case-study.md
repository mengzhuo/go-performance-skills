# 案例：govt 终端库的性能优化

来源：github.com/mengzhuo/govt（纯 Go 终端/VT 库）的连续优化。
记录可复用的方法、判断与坑，不是完整代码。

## 1. 背景与结果

- 数据：固定宽度 Cell 网格 + 可变行数 scrollback。
- 目标：降低渲染、滚屏、清历史、格点填充的 CPU 和分配成本。
- 流程：基线 → profile → 单点改动 → benchstat/真机复测 → 风险记录。

amd64（Xeon Gold 6240）：

| 路径 | Before | After |
|---|---:|---:|
| Terminal ASCII | ~260 MB/s | ~310 MB/s |
| 彩色输出 | ~67 MB/s | ~80 MB/s |
| 整行擦除 | ~70 MB/s | ~77 MB/s |
| 80k 行 scrollback | ~29 MB/s | ~85 MB/s |

riscv64（SpacemiT X100，真机）：

- ScanASCII 约 4.9 GB/s
- ParserASCII 约 4.9 GB/s
- TerminalASCII 约 129 MB/s
- cell style fill 17.3 GB/s（scalar 11.6）
- color.Fill 10.8 GB/s（scalar 2.4）

qemu 只能验证正确性；架构性能结论必须来自目标硬件。

## 2. 结构体布局

方法：

1. 用 unsafe.Sizeof / unsafe.Offsetof 固定关键结构体尺寸。
2. 用 fieldalignment 找 padding 和 pointer prefix。
3. 大字段/指针放前面，小 bool 放后面；不要破坏 ABI 结构体。
4. 字段重排后同步所有依赖 offset 的汇编 kernel。

Cell 从 56 字节降到 40 字节：

    Combining *Grapheme // 8
    Style     Style     // 16
    Rune      rune      // 4
    Link      uint32    // 4
    Semantic  uint8
    Protected bool
    Wide      bool
    Cont      bool

组合字符用固定容量 [8]rune 的 Grapheme，避免每个 cell 一个 slice header。
Grapheme 不可变，追加 copy-on-write；HistoryCell/HistoryRow 深拷贝。

坑：FillASCII 原先把 rune 写到 offset 0。pointer-first 后 offset 0 是 Grapheme 指针，
会写坏内存。修复：

- amd64: MOVL R9, 24(DI)
- arm64: MOVW R5, 24(R0)
- word 路径: *(*uint32)(unsafe.Add(p, 24))

测试固定：

    Sizeof(Cell{}) == 40
    Offsetof(Combining) == 0
    Offsetof(Style) == 8
    Offsetof(Rune) == 24

## 3. Scrollback：环形缓冲与复用

问题：

- 清历史 Clear() 置 nil，下一次写入重新分配整段历史（实测 48 MB 抖动）。
- 裁剪时 Cells 直接交给 GC。
- 字节预算逐行 rowText 造字符串。

方法：

1. 固定容量 ring：buf + head/n/limit，Push O(1)，不整体搬移。
2. ClearHistory 保留 buf 和行 Cells，回收到 spare 池；ReleaseScrollback 才真释放。
3. Truncate/KeepLast 接收 drop 回调，被删 Cells 回收。
4. 字节预算用无分配的 rowByteLen，不要 rowText。
5. 环形索引避免 % len：

    pos := head + i
    if pos >= len(buf) {
        pos -= len(buf)
    }

因为 i < n <= len(buf)，最多跨一次边界。不要为了 & mask 强行把容量取整到
2 的幂，可能多占近一倍内存。

回归测试：

- TestClearHistoryKeepsRingCapacity
- TestClearHistoryRefillAllocs（0 allocs/op）
- TestReleaseScrollbackDropsRing
- TestEraseDisplay3KeepsRingCapacity
- TestReflowKeepsRingLimit

ESC[3J 和 ClearHistory 必须走同一条保留容量路径，否则转义序列清历史仍会整块释放。

## 4. 判空：先状态位，再 word/SIMD

rowBlank 原逐字段比较 7 项。改为按 40 字节布局检查 4 个有效 64-bit word：

    w := (*[5]uint64)(unsafe.Pointer(&r.Cells[i]))
    if w[1]|w[2]|w[3]|(w[4]&0xffffffff) != 0 {
        return false
    }

忽略 Combining 指针，保持原语义；第 5 个 word 只取低 32 位，避开 padding。

更优先：ScrollClear 原对每行 rowText(...) != ""，每行造字符串。
后来 rowLastCell >= 0，再进一步用维护好的 Row.Blank：

    if !s.lines[i].Blank {
        s.pushScrollback(s.lines[i])
    }

先找已有不变量，再考虑 SIMD。维护好的 flag 往往比 kernel 更快。

什么时候别上 SIMD：

- 反向扫描通常第一个 cell 就命中。
- 40 字节 Cell 不是 16/32 的整数倍，跨 cell 需要 32+8。
- 字段语义不是简单全零（Combining 例外）。
- 先测：120 cell 行用标量 word OR 可能已经足够。

## 5. Render diff：Row.Gen 与 Frame revision

问题：sameRow 对每行逐 cell 比较 7 个字段；相同帧也全扫。

方法：精确版本号，不是 hash。

- Row.Gen uint64，markDirty 时递增。
- blankRow/clearRow/resizeRow/reflow 新建行分配新 Gen。
- HistoryRow/render.Row 携带 Gen。
- sameRow：两边 Gen 非 0 且相等 → true；否则回退逐 cell 比较。
- 测试/手工构造的 Gen=0 行仍安全。

为什么不用 wyhash：

- hash 只能快速判不等；判等仍需全量比较，除非接受碰撞。
- 维护 hash 要覆盖所有修改点，成本不低于 Gen。
- 引入第三方依赖，违背零依赖。
- 精确 Gen 没有碰撞。

坑：不要每次修改做全局 atomic。用 per-Screen 非原子计数器，并给每个
Screen 独立高位基址，避免 primary/alt/clone 碰撞。

Frame revision：

    if prev.Revision != 0 && prev.Revision == next.Revision &&
        dims equal {
        return 无 dirty
    }

未变化帧 O(1) 返回，不再比较 Palette、hyperlinks、每行 cells。
前提：所有状态修改都要 touch。案例中 SetPaletteColor 漏了 touch，
导致调色板变化被 revision 快路径漏掉——补上并加测试。

## 6. Palette singleton 与 copy-on-write

Palette 是 [256]Color（1 KiB）。每帧复制、每次比较 1 KiB 都是浪费。

方法：

- 默认调色板包级 singleton：var defaultPalette = color.DefaultPalette()
- Terminal 存 *Palette，默认指向 singleton。
- 修改时 copy-on-write：复制数组、替换指针。
- Frame 存 *Palette；Capture 优先通过 PaletteRef() *Palette 共享。
- 外部 SnapshotSource 没有 PaletteRef 时回退 PaletteSnapshot() 复制。
- sameTheme 先比指针，指针不同再比值。

约定：Frame/Palette 是 immutable snapshot；调用方不得直接改共享 Palette。
测试中要改 Frame Palette，先 clone。

## 7. 字符串与切片

- 已知上限先 make([]T, 0, n)：
  reflow 行输出、selection token、selection 文本行、keybind parts、
  leaderPath、input code points。
- strings.Builder 代替 []string + strings.Join：
  SGR/DECRQSS、DA1、Mods.String。
- utf8.AppendRune 代替 append(out, string(r)...)，少一次 string 分配。
- 不要为未知匹配数预分配大 slice；search 的 out []Match 保持按需增长。

## 8. 固定 map → switch/数组

静态查询：

- ANSI 4 个模式：switch + bool 字段
- 36 个 DEC 模式：固定 [decModeCount]bool + decModeIndex switch
- 键盘 key code、DCS capability、charset 映射、keybind legacy 名：switch helper

收益：无 map 分配、无哈希查找、支持性检查编译期化。

保留 map：

- 150 项 named colors 这类大静态表，map 更易维护。
- hyperlink、keybind、订阅这类动态集合。

## 9. 算术与位运算

- acc = acc*10 + d 不要手写移位；编译器会强度削减。
- x*257、x*17 编译器会优化；颜色解析不是热点，保留可读性。
- ring 的 % len 改条件 wrap。
- rowBlank 用 64-bit word OR。
- blendPixel 的 (x + 1 + (x >> 8)) >> 8 已是 shift，不要改浮点。

## 10. 并发

不是所有 sync.Mutex 都该换 sync.RWMutex。只有读多写少、临界区足够长、
读并发有收益时才换。

案例：

- Session.mu：Snapshot 用 RLock；Write/Resize/Responses 用 Lock。
- Session.subMu：hasSubscribers/dispatch 用 RLock；Subscribe 用 Lock。
- PTY 指针交换、state/exit 小锁保留 Mutex；RWMutex 的 reader count 更贵。
- 临界区不要做 I/O；PTY Read/Write 只取指针，真正 I/O 在锁外。

## 11. 架构适配

| 架构 | 手段 |
|---|---|
| amd64 | AVX2/SSE2，CPU 特性分派，purego fallback |
| arm64 | NEON 强制可用；零填充/ASCII fill；SVE 可选 |
| riscv64 | SWAR/64-bit word；32B ASCII 扫描；8 像素 fill |

原则：

- 每个 SIMD kernel 都有 scalar fallback。
- 汇编必须交叉编译：GOOS=linux GOARCH=... go build ./...
- 真机跑测试和 benchmark；qemu 只验正确性。
- 汇编 offset 与结构体布局用测试固定。

## 12. 圈复杂度门槛

- gocyclo -over 25 只统计生产文件。
- 现有高复杂度函数放 scripts/cyclo-allow.txt 基线；新增不得超标。
- 拆完一个删一条，最终清空。
- 静态查表 switch（modeFromTag、kittyCode、decModeIndex、decSpecial）
  复杂度高但无嵌套，应豁免或数组化，不要强行拆成无意义函数。
- CI 必须给脚本可执行位，否则 Linux runner 报 exit 126。

## 13. 检查清单

- [ ] 先有基线/剖面，不凭感觉优化
- [ ] 单次只改一类
- [ ] 分配/GC：预分配、复用、Builder、避免字符串转换
- [ ] 数据结构：大字段在前、固定容量 ring、复用 Cells
- [ ] 判空：先找已有 flag，再考虑 word/SIMD
- [ ] 比较：版本号优先于 hash；hash 不能替代相等判断
- [ ] 字符串：Builder/AppendRune
- [ ] 静态 map 改 switch；动态 map 保留
- [ ] 并发：RWMutex 只用在读多写少；临界区不放 I/O
- [ ] SIMD：fallback、交叉编译、真机验证、offset 测试
- [ ] 复杂度门槛 + 回归 benchmark
- [ ] 写清风险与回退方案

## 14. 反模式

- 为了看起来快引入第三方 hash，但没有真机/benchmark 证明
- 用 unsafe 读结构体却不同步 offset 测试
- 把所有 Mutex 无脑换 RWMutex
- 为未知大小的结果预分配巨大 slice
- 热路径用 fmt.Sprintf 拼协议字符串（优先 Builder/strconv）
- SIMD 分支破坏 ABI 结构体布局
- 清历史只 Clear()，不保留容量/不回收 Cells
