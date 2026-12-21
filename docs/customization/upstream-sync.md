# 上游同步工作流

## 0. 当前基线

| 项 | 值 |
| --- | --- |
| 上游仓库 | `https://github.com/Tencent/WeKnora`（remote `upstream`，已配置） |
| 我们的仓库 | `origin`（团队 fork） |
| 定制基线版本 | `VERSION` = `0.9.1` |
| 基线提交 | `e09481552`（2026-12-15，`Merge pull request #6995 from NianJiuZst/codex/agent-tool-capabilities`，`upstream/main`） |

> 每次跟随上游升级并完成回归后，更新本表与 `VERSION`。

## 1. 分支模型

```
upstream/main        # 只读，永远对齐腾讯仓库
        │
        └── dev-rebs       # 我们的分支：上游 + 全部 ZS-xx 定制提交
```

- 定制改动**只提交到 `dev-rebs`**，不要往 `upstream` 推。
- 每个 ZS-xx 一个独立 commit（加固/修复可追加 commit，信息中注明同一编号），提交信息用 conventional commits 前缀（`feat(db): ...` / `fix(agent): ...`），正文注明 `ZS-xx`（历史提交也有 `[ZS-03] theme: ...` 写法）。
  好处：`git log --grep "ZS-"` 可检索定制提交；`git revert <sha>` 可单条回滚；`git format-patch` 可导出补丁。

## 2. 一次上游升级的标准流程

```bash
git fetch upstream
git checkout dev-rebs
git merge upstream/main          # 或 rebase，按团队习惯；merge 更利于定位冲突归属

# 冲突处理：只看 README「被我们改过的文件速查」那一批
git status --short

# 合并完成后，重放「大面积机械替换」类的改动（见第 4 节）
node docs/customization/tools/rebrand-i18n.mjs

# 校验
cd frontend && npx vite build && cd ..
go build ./...

# 回归（README 第 6 节清单）后提交 + 打标签
git tag company-v$(cat VERSION)-1
```

### 冲突处理原则

1. **优先保留上游结构，把我们的改动重新叠加**（而不是把上游旧代码整段留住）。
2. 纯删除类改动（ZS-05/06/07/09/10）通常表现为「上游在原文位置新增了内容」→ 保留上游新增，再重新执行一次删除。
3. 大段文案类冲突（ZS-01）不要手工逐行合并，直接取上游版本，再跑脚本重放。
4. 每次升级完成后，在 `changes.md`「实施记录」表追加一行，并在「上游同步记录」章节记录冲突与重放细节。

## 3. 冲突热区与策略

| 文件 | 冲突概率 | 策略 |
| --- | --- | --- |
| `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts` | **高**（几乎每个版本都改；0.9.1 起已拆分为 `locales/<locale>/*.ts`） | 取上游（barrel 文件整取；域文件为纯序列化产物），跑脚本重放 ZS-01 文案，再补回非品牌定制（邮箱→手机号、MCP/ZEngine、用户名提示等，清单见 `changes.md` 上游同步记录） |
| `docs/docs.go` + `docs/swagger.json` | 中（0.9.1 起改为 `//go:embed swagger.json`） | `docs.go` 取上游，品牌替换同步到 `swagger.json` 并改 `defaultTitle/defaultDescription` |
| `frontend/src/views/system/UserManagement.vue` | 中（搜索/分页逻辑常改） | 以上游为骨架，把「编辑」账号弹窗的 `editVisibleId` / `editBusy` 并入 `locked` / `rowActionBlocked` |
| `frontend/src/assets/theme/theme.css` | 中 | 只改 `--td-brand-color-*` 段落；冲突时保留上游结构、替换该段 20 行 |
| `frontend/src/assets/img/*.svg`（26 个） | 中 | 整文件使用我们的蓝色版本；若上游更新了图形，需在新图形上重做配色（旧版可 `git show <上游tag>:<path>` 对照） |
| `frontend/src/views/settings/Settings.vue` | 中（导航项经常增删） | 冲突时以「删除 ollama/weknoracloud 两项」为准重新叠加 |
| `frontend/src/views/auth/Login.vue` | 中（登录流程偶有重构） | 取上游，重新做 ZS-02/03/04 三处最小编辑 |
| `frontend/src/components/IMChannelPanel.vue` | 中（平台在持续扩张） | 只保留钉钉/企业微信两项；上游新增平台默认不暴露 |
| `frontend/src/config/integrations.ts` | 高（上游会持续新增集成 tab） | `INTEGRATION_PREVIEW_ITEMS` 保持 `im / api / mcpserver`；`INTEGRATION_TABS` 不要缩减 |
| `internal/models/providers/builtin.go` | 高（上游会新增厂商） | `Builtins()` 只保留 `newGenericProvider()`；新增厂商默认不暴露 |
| `internal/application/service/model.go` | 中（模型服务逻辑常改） | 保留三处「不清空 `managed_by`」与删除规则；合并时以上游结构为准，重新套用这几行 |
| `frontend/src/config/toolbox.ts` / `views/toolbox/Toolbox.vue` | 中 | 以「TOOLBOX_ITEMS 不含 browserconnection」为准重放，同步清理引用 |
| `frontend/src/components/UserMenu.vue` | 低 | 重新删两个 menu-item |
| `frontend/src/views/integrations/ApiIntegrationSettings.vue` | 低 | 重新删 `row--doc` 区块 |
| `frontend/src/views/settings/TenantMembers.vue` | 低 | 重新删 RBAC 链接 |
| `config/prompt_templates/*.yaml`（ZS-12） | **高** | 上游结构（`id` / 模式 / 占位符）可能变化：取上游版本后，只重新套用中文 `content`，切勿回退结构字段；升级后必须重建 app 镜像 |
| `config/builtin_agents.yaml`（ZS-12） | **高** | 取上游版本后重新替换内置助手的 `name` / `description`，保留 `id` / `system_prompt_id` / `config` |

## 4. 机械替换用脚本（建议实施 ZS-01 时一并落地）

`docs/customization/tools/rebrand-i18n.mjs` 的职责：

- 对 `frontend/src/i18n/locales/{zh-CN,en-US}/*.ts`（0.9.x 拆分后的目录布局；旧单文件布局 `zh-CN.ts`、`en-US.ts` 也兼容）做**幂等**替换：
  - `WeKnora Cloud` → `智源云` / `ZSource Cloud`
  - `WeKnora 助手` → `智源助手`
  - 其余 `WeKnora` → `智源` / `ZSource`
- **跳过**：`WEKNORA_`、`weknora://`、`X-WeKnora`、`Tencent/WeKnora`、`WeKnora_settings`、`WeKnora_theme`、`@lyingbug/weknora`
- 支持 `--check`：只报告仍残留的可见品牌词，不写文件（可挂到 CI 或升级后用一条命令自检）。

这样上游把 i18n 改了之后，我们只需 `git checkout --theirs` + 跑一次脚本，不用人工比对 70+ 行。

## 5. 建议的提交划分（实施时按此顺序，便于审阅与回滚）

1. `[ZS-01] i18n: rebrand WeKnora -> 智源/ZSource` + `tools/rebrand-i18n.mjs`
2. `[ZS-02] assets: use zsource.png logo`
3. `[ZS-03] theme: switch brand palette to blue`
4. `[ZS-04] login: trim header links, restrict languages`
5. `[ZS-11] i18n: restrict UI language options to zh-CN/en-US`
6. `[ZS-05] user-menu: drop docs/github entries`
7. `[ZS-06] settings: hide ollama & weknora cloud`
8. `[ZS-07] members: drop RBAC guide link`
9. `[ZS-08] im: restrict platforms to dingtalk & wecom`
10. `[ZS-09] api: drop API doc block`
11. `[ZS-10] toolbox: drop browser connection`
12. （可选）`[ZS-12] backend: rebrand user-facing prompts & labels`

## 6. 上游「功能开关」可行性（长期降低维护成本）

以下几个改动其实可以做成**配置开关**而不是删代码，若后续想进一步降低冲突面，可考虑：

| 需求 | 上游是否已有开关 | 说明 |
| --- | --- | --- |
| 隐藏 Ollama | `OLLAMA_OPTIONAL=false` | 仅影响后端能力上报；导航仍需前端过滤（ZS-06） |
| 隐藏 WeKnora Cloud | 无明确开关 | 依赖 `settingsAccess` + capability，可考虑用部署能力表控制 |
| 限制 IM 平台 | 无 | 目前只能在前端 `platformOptions` 收敛（ZS-08） |
| 去掉语言 | `DEFAULT_LOCALE` 只能设默认值，无法裁剪选项 | 仍需前端收敛（ZS-11） |

> 结论：**无法完全避免改前端**，但把改动集中到「一个导航数组 + 一个平台数组 + 一个 i18n 脚本」这三处，已是最小面。
