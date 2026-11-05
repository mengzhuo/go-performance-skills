# 第三方库：发现、评估与治理

> 每条方法的编号与参考链接见 [11-method-index.md](11-method-index.md)（前缀 `L`）。

## 0. 决策原则

- 每个依赖 = 代码 + 维护 + 安全 + 许可证 + 升级成本。
- 默认不引入：**标准库 → `golang.org/x/...` → 第三方**。
- 引入要有记录，升级要有节奏，淘汰要有计划。

## 1. 发现渠道

| 渠道 | 用途 | 注意 |
|---|---|---|
| [pkg.go.dev](https://pkg.go.dev) | 检索包、文档、示例、Imported By | Imported By 比 star 更能反映采用度 |
| [pkg.go.dev/std](https://pkg.go.dev/std) | 先确认标准库覆盖 | 新版本常新增能力（`log/slog`、`slices`、`uuid` 等） |
| [golang.org/x](https://pkg.go.dev/golang.org/x) | 官方扩展库 | 半官方，API 稳定性低于标准库 |
| [go.dev/wiki/Projects](https://go.dev/wiki/Projects) | 官方项目清单 | 非全量索引 |
| [index.golang.org](https://index.golang.org) | 新模块/新版本流 | 需自行核验质量 |
| GitHub topic `go`、awesome-go | 找同类候选 | 社区清单，仅作线索 |
| [deps.dev](https://deps.dev) | 依赖、被依赖、许可证、漏洞 | 评估传递依赖 |
| [OSV](https://osv.dev) / [pkg.go.dev/vuln](https://pkg.go.dev/vuln) | 已知漏洞 | 与 govulncheck 互补 |

## 2. 五分钟粗筛

- [ ] 最近 12 个月有提交或发版？
- [ ] 有 README、可运行示例、完整 godoc？
- [ ] `go.mod` 的最低 Go 版本可接受？
- [ ] 直接依赖与传递依赖可控？
- [ ] 许可证明确且兼容？
- [ ] 有长期未处理的严重 issue/PR？
- [ ] 版本 ≥ v1（v0 表示 API 可能破坏）？
- [ ] 是否需要 CGO？目标平台/架构是否支持？

## 3. 评分卡

每项 1–5 分，按权重加权：

| 维度 | 权重 | 检查方法 |
|---|---|---|
| 维护活跃度 | 30% | 最近提交/发版、issue 响应、维护者数量、CI |
| 依赖与体积 | 20% | `go mod graph`、`go list -deps`、二进制体积 |
| API 稳定性 | 20% | 主版本、变更日志、兼容承诺、导出面大小 |
| 安全 | 15% | `govulncheck`、OSV、安全政策、CVE 处理 |
| 许可证 | 10% | LICENSE、SPDX、分发方式兼容性 |
| 文档与社区 | 5% | godoc、示例、讨论渠道 |

判定：≥ 4.0 引入；3.0–4.0 试点并限定范围；< 3.0 放弃或自研最小实现。

## 4. 命令手册

```bash
# 可用版本
go list -m -versions github.com/foo/bar

# 最新版元数据（版本、时间、Go 版本）
go list -m -json github.com/foo/bar@latest

# 下载并查看模块信息
go mod download -json github.com/foo/bar@v1.2.3

# 为什么依赖它
go mod why -m github.com/foo/bar

# 谁依赖它 / 依赖图
go mod graph | grep github.com/foo/bar

# 依赖总数
go list -deps ./... | wc -l

# 检查 go.mod/go.sum 是否需要整理（Go 1.23+）
go mod tidy -diff

# 文档与示例（Go 1.27 支持 package@version）
go doc github.com/foo/bar
go doc -all github.com/foo/bar
go doc github.com/foo/bar@v1.2.3

# 漏洞扫描（只报可达漏洞）
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...

# 可用更新
go list -m -u all
```

PowerShell：

```powershell
go list -deps ./... | Measure-Object -Line
go mod graph | Select-String 'github.com/foo/bar'
```

## 5. 安全与供应链

- `govulncheck` 基于调用图，只报告**实际可达**的漏洞；全量清单用 `-show verbose`。
- 历史漏洞查 [pkg.go.dev/vuln](https://pkg.go.dev/vuln) 与 OSV。
- `go.sum` 提供校验和；不要随意 `GOSUMDB=off` 或删除。
- 私有模块配置 `GOPRIVATE`（同时影响 `GONOPROXY`/`GONOSUMDB`）。
- 高合规场景用 `go mod vendor`：依赖入库、审计与离线构建可控。
- 防依赖混淆/仿冒包名：核对模块路径与仓库地址一致；警惕 typo-squatting。
- 许可证：MIT/Apache-2.0/BSD 宽松；GPL/AGPL 有传染性，分发前需法务确认；无 LICENSE 默认不可用。

## 6. 引入流程

1. **写清需求**：解决什么问题、非目标、标准库为何不够。
2. **列候选**：2–3 个第三方 + 1 个自研最小实现。
3. **评分卡对比**：保留记录。
4. **最小试用**：分支上 `go get pkg@version`，跑测试与关键基准，比较二进制体积。
5. **决策记录（ADR）**：见第 10 节。
6. **固定版本**：提交 `go.mod`/`go.sum`；必要时 vendor。
7. **登记治理**：负责人、升级节奏、替代方案。

```bash
go get github.com/foo/bar@v1.2.3
go mod tidy
go test ./...
govulncheck ./...
```

## 7. 版本与升级

- Go 使用最小版本选择（MVS）：`go.mod` 记录最低可接受版本，实际取各依赖要求中的最高者。
- 补丁升级可批量；主版本升级逐个进行，读 changelog、跑全量测试与基准。
- 建立固定节奏（如每月一次）批量升级，避免长期积压。
- 新版本发布后可观察一段时间再升级，降低供应链风险。
- Go 1.27 起 `go mod tidy` 会自动合并重复 require 块（`go 1.27+` 模块）。

## 8. 替换与淘汰

- `replace` 只用于临时修复或内部 fork；记录原因、负责人与退出条件。
- 弃用库先在代码中标记 `Deprecated:`，给出迁移窗口，再移除。
- 移除后 `go mod tidy`，用 `go mod why` 确认无引用。

## 9. 红线

- 无许可证或来源不明。
- 12 个月以上无维护，且代码量大到无法接手。
- 为一个小功能引入庞大依赖树。
- 项目要求静态交叉编译，但库强依赖 CGO。
- API 频繁破坏性变更、无版本策略。
- 存在未修复的高危漏洞且无替代方案。
- 模块路径与仓库地址不一致，疑似仿冒。

## 10. ADR 模板

```markdown
# ADR: 引入 <库名> 作为 <用途>

- 状态：提议 / 已接受 / 已废弃
- 日期：YYYY-MM-DD
- 负责人：

## 背景
要解决的问题、约束（Go 版本、平台、体积、许可证）。

## 备选方案
1. 标准库 / x 库：能力与缺口
2. 候选 A：版本、评分、风险
3. 候选 B：版本、评分、风险
4. 自研最小实现：成本估算

## 决策
选择 <方案>，理由：<评分卡结论>。

## 后果
- 新增依赖：<直接/传递依赖数>
- 体积影响：<二进制大小变化>
- 安全与许可证：<结论>
- 升级与退出：<负责人、节奏、替代方案>
```

## 11. 常见类别与默认选择

| 类别 | 先看 | 再考虑 |
|---|---|---|
| CLI | `flag` | cobra、urfave/cli |
| 日志 | `log/slog`（1.21+） | zap、zerolog |
| 路由 | `net/http.ServeMux`（1.22+） | chi、gin、echo |
| 配置 | 环境变量 + `encoding/json` | viper（依赖重） |
| 测试断言 | 标准 `testing` | testify、go-cmp |
| 错误处理 | `errors` + `%w` | pkg/errors（维护模式） |
| 并发工具 | `sync`、`sync/atomic` | `golang.org/x/sync` |
| 数据库 | `database/sql` + 驱动 | sqlc、pgx |
| JSON | `encoding/json` / `encoding/json/v2`（1.27） | 代码生成（easyjson 等） |
| UUID | `uuid`（Go 1.27 标准库） | google/uuid（旧版本） |
| 校验 | 手写 | go-playground/validator |
| 重试 | 手写 + `context` | cenkalti/backoff |

选型时优先考虑"标准库 + 少量胶水代码"，而不是"哪个库功能最多"。
