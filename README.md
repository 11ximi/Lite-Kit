# Lite-Kit（已归档 / Archived）

Lite-Kit 已停止维护并归档。它此前提供的运行时（路径、偏好存储、轮转日志、
单实例锁、自动更新）、可选 UI 原语、CI/发布流水线、MyGo 目录/生态同步与
AI skill，均已由 MyGo 官方能力或 [awesememygo.dev](https://awesememygo.dev)
覆盖，继续维护只会重复造轮子。

## 现在该用什么

| 以前的 Lite-Kit | 官方 / 生态替代 |
| :--- | :--- |
| `appkit.Paths` | `mygo.App.Path(mygo.PathUserData / PathCache / PathLogs / …)` |
| `appkit.SingleInstance` | `mygo.App.RequestSingleInstanceLock()` + `mygo.App.OnSecondInstance` |
| `appkit.ConfigStore[T]` | `mygo/plugins/preferences`（小值）或应用内约 100 行 JSON 存储（带默认值/损坏恢复） |
| `appkit.UpdateManager` + `uikit.UpdateCard` | `mygo/plugins/updater`（`mygo.Use(updater.New(...))`：后台检查、更新窗口、发布说明、安装/稍后/跳过、自动下载偏好、多语言） |
| `appkit.Logger` | 官方无通用轮转 logger；应用内约 100 行 `slog` 轮转 writer，日志写入 `mygo.App.Path(mygo.PathLogs)` |
| `uikit.*`（Shell/tokens/SettingsSection/About/icons） | `mygo/ui`、`mygo/style`，以及 awesememygo 收录的 UI 组件库（如 `mygoicons`、`mygo-kit`、`frostui`、`mygo-ui` 等） |
| 可复用 CI / 发布 workflow | MyGo 官方文档 `docs/github-actions.md`、`docs/distribution.md`、`docs/updates.md` |
| Lite-App-Template | 官方 `mygo-cli init` 或 awesememygo「模板」类目收录的模板 |
| `docs/BUILTIN_CATALOG.md` / `docs/ECOSYSTEM.md` / `cmd/litekit-sync` | [awesememygo.dev](https://awesememygo.dev)（5 语言、评分、每周校验）与 MyGo 官方 `docs/` |
| `.agents/skills/mygo-native-ui` | 官方 `docs/ui/`、`examples/` 与 awesememygo「AI 工具」类目（`mygo-skills`、`mygo-mcp` 等） |

## 参考

- MyGo 框架与文档：https://github.com/egoist/mygo （`docs/`）
- MyGo 官网：https://mygo.egoist.dev
- 生态目录（应用 / 插件 / 组件 / 状态管理 / 模板 / AI 工具 / 文档）：https://awesememygo.dev

历史代码保留在 git 历史与 `v0.1.0`–`v0.3.0` tag 中，仅供查阅，不再更新。
Lite-WSL 等应用已直接迁移到 MyGo 官方 API 与插件，不再依赖本仓库。
