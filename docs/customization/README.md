# 智源 / ZSource 企业自部署定制（变更记录）

本目录记录我们对上游 [WeKnora](https://github.com/Tencent/WeKnora) 做的**全部二次开发改动**，用于：

- 实施前评估影响面、明确边界；
- 实施后逐条核查、回溯「这行为为什么和上游不一样」；
- 上游版本迭代后，快速判断冲突点并重新套用改动。

## 1. 目标与边界

| 项 | 约定 |
| --- | --- |
| 产品名 | 中文「智源」，英文「ZSource」；必要处可同时出现「智源 ZSource」 |
| 品牌色 | 蓝色系，主色 `#1F5EFF`，辅助 `#00C2D1`（取自根目录 `example.svg`） |
| 改动范围 | `frontend/`（界面、i18n、主题）为主；`config/prompt_templates/`、`config/builtin_agents.yaml` 等后端文案为辅 |
| 不改的东西 | 数据库表/集合名、`WEKNORA_*` 环境变量、HTTP 头（`X-WeKnora-*`）、JWT `aud`、内置 ID（`builtin-weknora-assistant`、`weknora_assistant`、`weknoracloud`）、localStorage 键（`WeKnora_settings` / `WeKnora_theme`）；durable URI 协议已改 `zsource://`（ZS-26），app 镜像内二进制名为 `ZSource`（ZS-29），Lite 版二进制仍为 `WeKnora-lite`（不在改造范围） |
| 兼容性 | 不考虑历史兼容（未上线使用过），但仍**不改接口契约**，避免前端/后端互相引用断裂 |
| 测试投入 | 最小：以前端 `vite build` 通过 + 后端 `go build ./...` 通过 + 关键页面手点为准 |

> 判断标准：**凡是「用户看得到」的文案/颜色/入口可以改；凡是「代码、数据、协议、部署」引用的标识一律不动。**

## 2. 目录结构

```
docs/customization/
├── README.md          # 本文件：总览、变更总表、验收清单
├── changes.md         # 逐条变更明细（ZS-xxx）
├── upstream-sync.md   # 上游同步工作流
└── tools/             # 幂等脚本（可选，见 upstream-sync.md）
```

## 3. 变更编号

- 格式 `ZS-<两位序号>`，一经分配不复用、不重排。
- 状态：`待实施` / `已实施`。
- 每条变更必须登记「涉及文件」与「上游冲突面」，便于合并时定位。

## 4. 变更总表

| ID | 主题 | 主要涉及文件 | 上游冲突面 | 状态 |
| --- | --- | --- | --- | --- |
| ZS-01 | 品牌名称替换（UI 文案） | `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts`、`frontend/index.html`、`frontend/embed.html`、`Settings.vue`、`FAQEntryManager.vue`、`chunkingSamples.ts`、`SystemInfo.vue` | 高（i18n 文件每次上游发版几乎必改，靠脚本重放） | 已实施 |
| ZS-02 | Logo 替换为 `zsource.png` | `frontend/src/components/menu.vue`、`frontend/src/views/auth/Login.vue` | 低 | 已实施 |
| ZS-03 | 主题色绿 → 蓝 | `frontend/src/assets/theme/theme.css`、`Login.vue`、`ParserEngineSettings.vue`、`SpaceAvatar.vue`、`DataSourceSettings.vue`、`EmbedInputField.vue`、`AgentEmbedChannelPanel.vue`、`frontend/public/weknora-widget.js` | 中（theme.css 集中，零散硬编码分散） | 已实施 |
| ZS-04 | 登录页精简（去官网/GitHub、语言仅中英、logo 不跳转） | `frontend/src/views/auth/Login.vue` | 低 | 已实施 |
| ZS-05 | 用户菜单去掉「帮助与文档」「GitHub」 | `frontend/src/components/UserMenu.vue` | 低 | 已实施 |
| ZS-06 | 设置导航隐藏 Ollama / WeKnora Cloud | `frontend/src/views/settings/Settings.vue` | 低（仅动 `navItems`/`navGroups` 数组） | 已实施 |
| ZS-07 | 成员管理去掉「了解 RBAC」 | `frontend/src/views/settings/TenantMembers.vue` | 低 | 已实施 |
| ZS-08 | IM 集成收敛为钉钉 + 企业微信 | `IntegrationSettingsSection.vue`、`IMChannelPanel.vue`、`zh-CN.ts`、`en-US.ts` | 中（平台列表上游在持续扩张） | 已实施 |
| ZS-09 | API 集成删除「API 文档」区块 | `frontend/src/views/integrations/ApiIntegrationSettings.vue` | 低 | 已实施 |
| ZS-10 | 工具箱移除「浏览器连接」 | `frontend/src/config/toolbox.ts`、`frontend/src/views/toolbox/Toolbox.vue`、`frontend/src/components/menu.vue`、`frontend/src/config/settingsAccess.ts`、`frontend/src/components/Input-field.vue`、`BrowserTaskPreview.vue` | 中（涉及联合类型与测试断言） | 已实施 |
| ZS-11 | 语言选项全局收敛为 zh-CN / en-US | `frontend/src/views/settings/GeneralSettings.vue` | 低 | 已实施 |
| ZS-12 | 后端对外文案品牌化 + 提示词中文化 | `config/prompt_templates/*.yaml`、`config/builtin_agents.yaml`、`internal/handler/memory.go` 等 9 个 Go 文件 | 高（YAML 由上游频繁调整） | 已实施 |
| ZS-13 | 隐藏网页嵌入 / CLI / Chrome 插件 / Claw Skill / 网络搜索入口；隐藏发布集成中的「API 集成」入口（仅从预览入口移除，深链保留） | `frontend/src/config/integrations.ts`、`frontend/src/views/settings/Settings.vue` | 中（集成清单上游会持续新增） | 已实施 |
| ZS-14 | 精简模型管理 + 管理员创建全员可见模型 | `ModelSettings.vue`、`ModelEditorDialog.vue`、`api/model/index.ts`、`internal/models/providers/builtin.go`、`internal/handler/model.go`、`internal/handler/dto/model.go`、`internal/application/service/model.go` | 中（厂商注册与模型服务逻辑） | 已实施 |
| ZS-15 | 隐藏云解析引擎 + 移除沙箱文档链接 | `config/parserEngines.ts`、`stores/editorResources.ts`、`ParserEngineSettings.vue`、`SandboxSettings.vue`、`SandboxConfigEditorDrawer.vue` | 低 | 已实施 |
| ZS-16 | 用户名登录 + 手机号注册（复用 email 列） | `internal/types/user.go`、`internal/application/service/user.go`、`internal/handler/{auth,tenant_member,tenant_invitation,auth_register_by_invite,system}.go`、`types/organization.go`、`Login.vue`、`api/auth`、`TenantMembers.vue`、`CreateUserDialog.vue`、`ResetPasswordDialog.vue`、i18n | 中（认证与用户标识） | 已实施 |
| ZS-17 | 界面文案微调（MCP Server 副标题改为 ZEngine） | `i18n/locales/zh-CN.ts`、`en-US.ts` | 低 | 已实施 |
| ZS-18 | 知识库设置精简（移除图谱引导、数据源只留钉钉/GitLab） | `GraphSettings.vue`、`DataSourceEditorDialog.vue` | 低 | 已实施 |
| ZS-19 | 镜像/容器改名 `jsnx/zsource-*` | `docker-compose.yml`、`Makefile`、`scripts/build_images.sh`、`internal/sandbox/sandbox.go`、`SandboxConfigEditorDrawer.vue` | 低（需重建镜像与容器） | 已实施 |
| ZS-20 | 技能安装 / 沙箱内部标识去 weknora | `internal/sandbox/*`、`tenant_skill_install.go`、`tenant_skill_runtime_verify.go`、`agent/tools/*`、`docker/Dockerfile.sandbox`、`docker/scripts/*`、i18n ×2 | 中（沙箱路径与标签） | 已实施 |
| ZS-21 | 版本信息仅系统管理员可见 | `frontend/src/config/settingsAccess.ts` | 低 | 已实施 |
| ZS-22 | 指定空间存储配额（按空间 ID 查询 + 覆盖） | 后端 `tenant` repo/service/handler/route，前端 `SystemSettings.vue`、`api/system`、i18n | 低 | 已实施 |
| ZS-23 | 内置助手工具改名 + 本地文档库 | `internal/agent/tools/product_docs.go`、`internal/productdocs/*`、`zsource-docs/`、提示词、前端工具映射与 i18n | 中低 | 已实施 |
| ZS-24 | 技能来源支持自建 SkillHub `/space/...` 路径 | `internal/application/service/tenant_skill_source.go` | 低 | 已实施 |
| ZS-25 | 工具描述 / 审批卡片 / 错误提示去 WeKnora（含 `docs/docs.go` 生成的 spec） | `internal/agent/tools/*`、`internal/handler/*`、`docs/docs.go`、提示词 YAML、向量库与文件服务默认值 | 低 | 已实施 |
| ZS-26 | 对话实体链接 scheme 改 `zsource://` | `internal/modelcontext/source_text.go`、`frontend/src/utils/weknoraEntityLinks.ts` | 低 | 已实施 |
| ZS-27 | MCP 接入只留 Streamable HTTP（ZEngine 配置） | `frontend/src/views/integrations/McpServerIntegrationSettings.vue`、`mcpServerIntegration.ts`、i18n ×2 | 低 | 已实施 |
| ZS-28 | 修复 `zsource://` 实体链接 chip 不渲染；Compose 项目名固定为 `zsource` | `frontend/src/utils/weknoraEntityLinks.ts`、`docker-compose.yml` | 低（沙箱镜像需重建一次） | 已实施 |
| ZS-29 | app 镜像内二进制 `WeKnora` → `ZSource` | `Makefile`（`PROD_BINARY_NAME`）、`docker/Dockerfile.app`、`docker/config/supervisord.conf`、`.gitignore` | 低（需重建 app 镜像） | 已实施 |
| ZS-30 | 模型请求的 `User-Agent` 改为 `ZSource` | `internal/models/api/endpoint.go` | 低（需重建 app 镜像） | 已实施 |
| ZS-31 | 用户名只允许小写字母和数字（登录 / 注册 / 管理员建号） | `Login.vue`、`CreateUserDialog.vue`、i18n ×2 | 低（需重建前端镜像） | 已实施 |
| ZS-32 | 平台管理员可修改用户用户名与手机号 | 后端 `user` repo/service/interfaces、`handler/system.go`、`types/audit_log.go`、`router/routes_auth_tenant.go`；前端 `EditUserIdentityDialog.vue`、`UserManagement.vue`、`api/system`、i18n/审计 | 低 | 已实施 |
| ZS-33 | 修复审批卡片内置操作判断；前端日志前缀去品牌 | `ToolApprovalCard.vue`、前端 console 日志前缀（8 个文件） | 低 | 已实施 |
| ZS-34 | 主库切换 MySQL 8.0 / GoldenDB 6.1（`DB_DRIVER=mysql`，含种子数据/序列起点对齐 PG、GoldenDB 6.1 实测加固），向量库切换 Milvus；向量库默认索引/集合/库名改 ZSource 前缀（`zsource` / `zsource_embeddings` / `Zsource_embeddings`） | `internal/database/{dialect,dsn,migration}.go`、`internal/database/dialect/dialect.go`、`internal/container/container.go`、`migrations/mysql/`、`scripts/mysql/gen_mysql_baseline.py`、`internal/types/vectorstore.go`、`internal/application/repository/retriever/*`、`internal/application/repository/*`（20+ 文件）、`internal/application/service/{automation_scheduler,document_progress,storagebackend,vectorstore}.go`、`docker-compose.yml`、`.gitattributes` | 中-高（上游新增 versioned 迁移与 PG 方言 SQL 需同步补 MySQL 基线/分支；PG/SQLite 分支保留） | 已实施 |
| ZS-35 | MCP 支持上传本地常见文档（PDF / DOCX / XLSX / PPTX / TXT 等）：`prepare_document_upload` 签发一次性上传地址与令牌，`PUT /mcp/:endpoint_id/uploads/:upload_id` 上传后直接入库 | `internal/mcpserver/upload.go`（新）、`internal/mcpserver/server.go`、`internal/mcpserver/tools_ingest.go`、`internal/types/mcp_endpoint_tools.go`、`internal/middleware/mcp_endpoint_auth.go`、`internal/router/routes_mcp_endpoint.go`、`internal/mcpserver/{upload,tools_annotations}_test.go`、前端 i18n ×2、`zsource-docs/03-features/08-mcp.md` | 中（上游改动 `internal/mcpserver` 工具目录与 `routes_mcp_endpoint.go` 时需保留上传路由与工具注册） | 已实施 |

## 4.1 已确认的决策（2026-11-13）

| 决策点 | 结论 |
| --- | --- |
| 实施范围 | 全部已实施（ZS-01 ~ ZS-35） |
| 账号体系 | 用户名 + 密码登录；注册与成员查找用手机号（复用 `users.email` 列，零 DDL） |
| 模型厂商 | 厂商下拉只保留「自定义 (OpenAI 兼容接口)」，其余厂商不注册 |
| 全员可见模型 | 系统管理员创建模型时可勾选「全员可见」（`is_builtin=true`）；编辑模型不改 `managed_by` |
| 语言选项 | 登录页与「设置 → 常规设置」两处都只保留 zh-CN / en-US |
| 历史数据边界 | 本项目从未部署使用，**所有功能都不需要考虑存量数据兼容**（IM 无历史渠道、无旧配置、无旧会话） |
| 工具箱「浏览器连接」 | 只隐藏入口（含聊天里指向它的两处跳转），保留 `BrowserConnectionSettings.vue` 与 `stores/browserConnection.ts`（对应 ZS-10） |
| 后端文案（ZS-12） | 提示词全量中文化；品牌词改「智源 / ZSource」；研发主体表述改为「产品研发部」 |
| 验证方式 | 不做镜像构建，只做代码级自检（文件解析、品牌词残留扫描、差异复核）；ZS-34 例外，另用本地 docker（MySQL 8.0 + Milvus）做迁移与接口实测 |
| 数据库 / 向量库（ZS-34） | 主库按行内要求改 MySQL 兼容：GoldenDB 6.1 集中式（MySQL 8.0.2x 兼容，默认 `utf8mb4_bin`、`lower_case_table_names=1`）；已在 `zntmh_agent SP10` / `zntmh_db SP9` 两套 GoldenDB 6.1 实例实测方言能力并据此加固（`clientFoundRows`、`INSERT IGNORE`、`GET_LOCK` 锁名、派生表+`FOR UPDATE` 丢锁等，详见 `migrations/mysql/README.md`）；向量库改 Milvus（`RETRIEVE_DRIVER=milvus`，已有实现）；Postgres/pgvector 不再作为主库与向量库 |
| MCP 本地上传（ZS-35） | 采用两段式：`prepare_document_upload` 签发一次性 `upload_url` + `upload_token`，`PUT` 文件字节即入库（复用 `CreateKnowledgeFromFile`），不再调用 `add_document`；上传令牌由工具返回而不是复用 MCP 端点 Bearer token（客户端配置里的端点令牌不会暴露给模型/Shell）；单文件上传，`file_name` 可带相对目录路径保留知识库文件夹层级；不做 base64 传文件 |

> 后续任务请沿用上面「无历史数据」的前提，不要再为兼容旧数据做额外分支。

## 5. 被我们改过的文件速查（实施后维护）

只增列「与上游不同的文件」，上游同步时优先盯这些路径。

**已实施**

- `frontend/index.html`、`frontend/embed.html`（标题 / description）
- `frontend/public/favicon.ico`（ZSource 图标）
- `frontend/public/weknora-widget.js`（`DEFAULT_COLOR`）
- `frontend/src/assets/theme/theme.css`（浅色 + 深色品牌色阶）
- `frontend/src/assets/img/*.svg`（26 个图标换色）
- `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts`（由脚本重放）
- `frontend/src/views/auth/Login.vue`（logo 尺寸/不跳转、渐变、头部精简、语言仅中英）
- `frontend/src/components/menu.vue`（侧栏 logo；删除深色模式 logo 反色规则）
- `frontend/src/components/SpaceAvatar.vue`、`EmbedInputField.vue`、`AgentEmbedChannelPanel.vue`（品牌色常量）
- `frontend/src/views/settings/Settings.vue`（Cloud 导航文案走 i18n；移除 Ollama / Cloud / 网络搜索导航项）
- `frontend/src/config/integrations.ts`（发布集成导航只保留 IM / MCP；API 集成入口已隐藏，tab/深链仍保留）
- `frontend/src/views/agent/AgentEditorModal.vue`（去掉「网页嵌入」入口与嵌入渠道计数；去掉左侧「网络搜索」导航项）
- `frontend/src/components/AgentCreateContextualGuide.vue`（去掉网络搜索引导步骤）
- `frontend/src/components/Input-field.vue`（去掉网络搜索「去配置」引导）
- `frontend/src/components/AgentSelector.vue`（去掉智能体能力里的「网络搜索」标签）
- `config/builtin_agents.yaml`（内置智能体 `web_search_enabled` 全部关闭）
- `frontend/src/views/settings/SystemInfo.vue`（Issue 模板）
- `frontend/src/views/settings/GeneralSettings.vue`（语言仅中英）
- `frontend/src/views/settings/ParserEngineSettings.vue`、`frontend/src/views/knowledge/settings/DataSourceSettings.vue`（硬编码品牌绿）
- `frontend/src/views/knowledge/components/FAQEntryManager.vue`、`frontend/src/views/knowledge/settings/chunkingSamples.ts`（示例文案）
- `frontend/src/views/knowledge/settings/GraphSettings.vue`、`DataSourceEditorDialog.vue`（移除图谱启用引导；新建数据源只保留钉钉文档 / GitLab）

**部署命名（ZS-19）**

- `docker-compose.yml`（镜像 `jsnx/zsource-*`、容器 `ZSource-*`）
- `Makefile`、`scripts/build_images.sh`（构建标签）
- `internal/sandbox/sandbox.go`（沙箱默认镜像）
- `frontend/src/components/SandboxConfigEditorDrawer.vue`（默认镜像 + 新建默认 Docker 后端）

**沙箱 / 技能标识（ZS-20）**

- `internal/application/service/tenant_skill_{install,runtime_verify,progress,service,steer}.go`（安装提示词与 `.zsource/` 路径）
- `internal/sandbox/*`（目录常量、快照命名、容器标签、进程 argv、活跃度标记）
- `internal/agent/{prompts.go,tools/*}`（提示词里的路径）
- `docker/Dockerfile.sandbox`、`docker/sandbox-pty-prompt.sh`、`docker/scripts/*`（镜像内路径与脚本）

桌面 / Lite 宿主模式、`docker/Dockerfile.app`、CLI 均保持上游，不在 ZS-20 范围。
- `frontend/src/components/UserMenu.vue`（去掉「帮助与文档」「GitHub」）
- `frontend/src/views/settings/TenantMembers.vue`（去掉「了解 RBAC」）
- `frontend/src/components/IMChannelPanel.vue`（平台只留钉钉 / 企业微信，钉钉首位）
- `frontend/src/views/integrations/IntegrationSettingsSection.vue`（去掉「查看接入文档」）
- `frontend/src/views/integrations/ApiIntegrationSettings.vue`（去掉「API 文档」区块）

- `frontend/src/views/toolbox/Toolbox.vue`、`frontend/src/config/toolbox.ts`、`frontend/src/config/settingsAccess.ts`（工具箱只剩技能 / MCP）
- `frontend/src/views/chat/components/BrowserTaskPreview.vue`（去掉「浏览器连接设置」按钮）

**后端 / 配置（ZS-12）**

- `config/prompt_templates/*.yaml`（12 个文件、40 个模板，提示词全量中文化）
- `config/builtin_agents.yaml`（内置助手名称 / 描述）
- `internal/handler/memory.go`、`internal/browserskill/authorization.go`（下载文件名）
- `internal/application/service/automation.go`、`internal/mcpserver/tools_ask.go`、`internal/handler/session/host_approval_mode.go`、`internal/handler/sandbox_check.go`、`internal/im/service.go`（用户可见提示文案）
- `internal/mcpserver/server.go`、`cmd/server/main.go`（MCP 服务说明 / Swagger 信息）

**模型管理（ZS-14）**

- `frontend/src/views/settings/ModelSettings.vue`（删除内置模型指南链接；透传 `is_builtin`；删除保护只针对 YAML 管理的模型）
- `frontend/src/components/ModelEditorDialog.vue`（创建时「全员可见」勾选框）
- `frontend/src/api/model/index.ts`（`ModelConfig` 增加 `is_builtin` / `managed_by`）
- `internal/models/providers/builtin.go`（只注册 `generic`）
- `internal/handler/model.go`、`internal/handler/dto/model.go`（创建请求支持 `is_builtin`，响应暴露 `managed_by`）
- `internal/application/service/model.go`（全局模型仅系统管理员可建；编辑不清空 `managed_by`；删除保护按 `managed_by` 区分）

**账号体系（ZS-16）**

- `frontend/src/views/auth/Login.vue`、`frontend/src/api/auth/index.ts`（用户名登录、手机号注册）
- `frontend/src/views/settings/TenantMembers.vue`、`frontend/src/views/system/CreateUserDialog.vue`、`frontend/src/views/system/ResetPasswordDialog.vue`（手机号校验）
- `internal/types/user.go`、`internal/application/service/user.go`、`internal/handler/auth.go`（登录协议与归一化）
- `internal/handler/tenant_member.go`、`internal/handler/tenant_invitation.go`、`internal/handler/auth_register_by_invite.go`、`internal/handler/system.go`、`internal/types/organization.go`（email 字段改为 11 位手机号校验）
- `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts`（邮箱文案改手机号）

**内置助手文档（ZS-23）**

- `zsource-docs/`（新）与 `zsource-docs/embed.go`：本地文档副本，编译进 app
- `internal/productdocs/{library,markdown}.go`、`internal/agent/tools/product_docs.go`、`internal/modelcontext/tool_policy.go`
- `config/prompt_templates/agent_system_prompt.yaml`、`config/builtin_agents.yaml`
- 前端工具映射：`types/tool-results.ts`、`utils/catalogToolDisplay.ts`、`utils/agent-tool-icons.ts`、`views/chat/components/{ToolResultRenderer,AgentStreamDisplay}.vue`

**空间配额（ZS-22）**

- `internal/application/repository/tenant.go`、`internal/types/interfaces/tenant.go`、`internal/application/service/tenant.go`（单空间 `storage_quota` 读写）
- `internal/handler/system.go`、`internal/router/routes_auth_tenant.go`（`GET/PUT /system/admin/tenants/:id/storage-quota`，SystemAdmin + 审计）
- `frontend/src/views/system/SystemSettings.vue`、`frontend/src/api/system/index.ts`（「空间」tab 的 ID 查询 + GB/MB 保存）

**数据库与向量库（ZS-34）**

- `migrations/mysql/000000_init.{up,down}.sql`、`README.md`（MySQL/GoldenDB 基线 schema、无触发器设计：`chunk_images` 投影由 `internal/application/repository/chunk_images_projection.go` 在写事务内维护、`mcp_services.updated_at` 由仓储显式写入，生成方式、限制与 GoldenDB 6.1 实测结果）
- `migrations/embed.go`（`MySQLFS`）
- `scripts/mysql/gen_mysql_baseline.py`（从 PG 最终 schema 的 `pg_dump` 生成 MySQL 基线）
- `internal/database/dialect/dialect.go`、`internal/database/dialect.go`、`internal/database/dsn.go`、`internal/database/migration.go`（`MySQL`/`IsMySQL`、`InsertDoNothingClauses`、MySQL DSN 与会话参数/`clientFoundRows`/`loc=UTC`+`time_zone='+00:00'`+`autocommit=1`、golang-migrate MySQL 驱动与 `DatabaseName` 锁名/版本查询）
- `internal/container/container.go`（`DB_DRIVER=mysql` 分支、dialector 断言、`resolveStorageProviderPending` MySQL 取值）
- `internal/application/repository/sql_dialect.go`（JSON 取值、大小写不敏感 LIKE、随机排序、`InsertDoNothingClauses` 包装）
- `internal/types/vectorstore.go`、`internal/application/repository/retriever/{doris,elasticsearch/v7,elasticsearch/v8,milvus,opensearch,qdrant,tencentvectordb,weaviate}/*.go`、`docker-compose.yml`（向量库默认索引/集合/库名去 WeKnora/xwrag，改 `zsource` / `zsource_embeddings` / `Zsource_embeddings`；前端高级设置 placeholder 同步）
- 仓储层方言改写：`chunk.go`、`chunk_image_edit.go`、`chunk_images_projection.go`（MySQL 无触发器，应用层维护 `chunk_images` 投影）、`knowledge.go`、`model_usage.go`、`organization.go`、`session.go`、`user.go`、`mcp_metadata.go`、`wiki_recovery.go`、`wiki_page.go`、`wiki_page_links.go`、`image_source_order.go`、`chunk_image_assets.go`、`temporary_document.go`、`task_queue.go`、`knowledge_span_repo.go`、`mcp_tool_approval_repository.go`、`system_setting.go`、`attachment_descriptions.go`、`knowledge_publication.go`、`sandbox_allocation.go`、`message_suggestion.go`、`tag.go`、`wiki_ingest_progress.go`
- `internal/application/service/document_progress.go`、`storagebackend.go`、`vectorstore.go`、`automation_scheduler.go`（锁与 SQL 兼容、DoNothing 插入语义）
- `go.mod` / `go.sum`、`.gitattributes`（`gorm.io/driver/mysql`；`go.mod/go.sum` 固定 LF）

**MCP 本地上传（ZS-35）**

- `internal/mcpserver/upload.go`（新增：`prepare_document_upload`、一次性上传会话、`UploadHandler`、原始二进制/multipart 读取、令牌校验与会话恢复）
- `internal/mcpserver/server.go`（注册工具、Redis/内存会话、请求来源拼接 `upload_url`、`serverInstructions`）
- `internal/mcpserver/tools_ingest.go`（`add_document` 描述与文件 URL 说明）
- `internal/types/mcp_endpoint_tools.go`（新增 `prepare_document_upload`，ingest 组默认不勾选）
- `internal/middleware/mcp_endpoint_auth.go`（抽出 `ApplyMCPEndpointSession`）
- `internal/router/routes_mcp_endpoint.go`（注册 `PUT /mcp/:endpoint_id/uploads/:upload_id`）
- `internal/mcpserver/upload_test.go`（新增）、`internal/mcpserver/tools_annotations_test.go`
- `frontend/src/i18n/locales/{en-US,zh-CN}/datasource.ts`
- `website-docs/03-features/08-mcp.md`、`zsource-docs/03-features/08-mcp.md`

**解析引擎与沙箱（ZS-15）**

- `frontend/src/config/parserEngines.ts`（云解析引擎隐藏清单与过滤函数）
- `frontend/src/stores/editorResources.ts`（`parserEngines` 统一过滤）
- `frontend/src/views/settings/ParserEngineSettings.vue`（列表过滤）
- `frontend/src/views/settings/SandboxSettings.vue`、`frontend/src/components/SandboxConfigEditorDrawer.vue`（删除 WeKnora 文档链接）

## 5.1 改动面评估

仓库已合并上游 `main-rebs`，`git diff` 的基数不再等于初始定制基线，因此不再给出累计文件数；**以变更总表（ZS-01 ~ ZS-35）列出的文件为准**。逻辑改动集中在 6 处入口裁剪（纯删除，不新增分支）和 1 条深色模式 logo 反色规则；其余全部是字符串 / 颜色 / 资源替换。

| 类别 | 文件 | 是否必需 | 上游冲突面 | 可再压缩吗 |
| --- | --- | --- | --- | --- |
| 语言文件品牌词 | `i18n/locales/zh-CN.ts`、`en-US.ts` | 必需（用户可见品牌） | 高，用脚本重放 | 不能，改名必须落到文案 |
| HTML 标题/描述 | `index.html`、`embed.html` | 必需（标签页标题） | 低 | 不能 |
| 品牌色变量 | `assets/theme/theme.css` | 必需（全局主色） | 中 | 不能 |
| 图标换色 | `assets/img/*.svg` ×26 + `screenshot-*.svg` ×4 | 必需（否则界面绿蓝混杂） | 中，整文件覆盖 | 不能（除非不追求一致性） |
| favicon | `public/favicon.ico` | 必需（明确要求） | 极低 | 不能 |
| 硬编码品牌绿 | `ParserEngineSettings`、`DataSourceSettings`、`SpaceAvatar`、`EmbedInputField`、`AgentEmbedChannelPanel`、`public/weknora-widget.js` | 必需（各 1 行） | 低 | 已是单行替换 |
| 可见品牌文案 | `Login.vue`、`Settings.vue`、`SystemInfo.vue`、`FAQEntryManager.vue`、`chunkingSamples.ts` | 必需 | 低-中 | 不能 |
| 登录页视觉/头部 | `Login.vue`（logo 尺寸、去官网/GitHub、语言仅中英、渐变） | 必需（明确要求） | 中 | 头部精简属 ZS-04，本来就要做 |
| 语言选项收敛 | `GeneralSettings.vue`（删 4 个 option） | 必需（已确认） | 低 | 不能 |
| 深色模式 logo | `menu.vue`：删除 `invert(1) hue-rotate(180deg)` | 必需 | 低 | 需要保留；彩色 logo 被反色会失真 |
| 入口裁剪 | `UserMenu.vue`、`Settings.vue`、`config/integrations.ts`、`TenantMembers.vue`、`IMChannelPanel.vue`、`IntegrationSettingsSection.vue`、`ApiIntegrationSettings.vue`、`AgentEditorModal.vue`、`AgentCreateContextualGuide.vue`、`Input-field.vue`、`Toolbox.vue`、`config/toolbox.ts`、`BrowserTaskPreview.vue` | 必需（明确需求） | 低-中 | 均为删除式改动，无替代实现 |
| 后端提示词 | `config/prompt_templates/*.yaml` ×12、`config/builtin_agents.yaml` | 必需（模型自称 / 助手名 / 中文语境） | 高，升级时整段替换 | 不能 |
| 后端零散文案 | 9 个 Go 文件，各 1–2 行 | 必需（对外提示） | 低 | 不能 |
| 厂商收敛 | `internal/models/providers/builtin.go` | 必需（明确需求） | 高（上游会新增厂商） | 不能 |
| 模型管理界面 | `ModelSettings.vue`、`ModelEditorDialog.vue`、`api/model/index.ts` | 必需（明确需求） | 中 | 不能 |
| 全局模型服务端 | `internal/handler/model.go`、`internal/handler/dto/model.go`、`internal/application/service/model.go` | 必需（明确需求） | 中 | 不能 |
| 账号体系 | `internal/types/user.go`、`service/user.go`、`handler/{auth,tenant_member,tenant_invitation,auth_register_by_invite,system}.go`、`types/organization.go`、`Login.vue`、`api/auth`、3 个管理弹窗、i18n ×2 | 必需（明确需求） | 中（认证协议） | 不能 |
| 数据库方言（MySQL/GoldenDB） | `internal/database/*`、`internal/container/container.go`、`internal/application/repository/*`（20+ 文件）、`internal/application/service/{document_progress,storagebackend,vectorstore}.go`、`migrations/mysql/`、`scripts/mysql/gen_mysql_baseline.py` | 必需（行内要求 MySQL/GoldenDB 主库 + Milvus） | 中-高（上游迁移与 PG SQL 会持续新增） | 不能（不改无法在 MySQL 上运行） |

**结论**：除入口裁剪和深色模式 logo 规则外，其余改动都是需求直接对应的最小编辑；接口层面只有 ZS-22 新增 1 个管理接口（`/system/admin/tenants/:id/storage-quota`），未改 HTTP 数据结构、ID 与存储键；ZS-34 新增 `DB_DRIVER=mysql` 驱动的表结构与方言分支（HTTP 接口不变）；ZS-35 新增 1 个 MCP 工具 `prepare_document_upload` 与上传路由 `PUT /mcp/:endpoint_id/uploads/:upload_id`（不改变现有 MCP 工具契约）。资源文件占 27 个，属一次性替换；升级时按 `upstream-sync.md` 的冲突热区表处理，需求层面的完整清单见 §4 变更总表。

## 6. 构建与验收

```bash
# 前端（容器内构建，无需本地 node）
docker compose build frontend
docker compose up -d frontend app

# 需要本地快速校验时
cd frontend && npm ci && npx vite build

# 后端
go build ./...
```

验收清单（每轮改完都过一遍）：

- [ ] 登录页：logo 为 ZSource 且明显放大（176px 起），无官网/GitHub 入口，语言仅中英，logo 点击不跳转但有手型光标
- [ ] 浏览器标签页图标为 ZSource（favicon 已替换）
- [ ] 登录页只有「用户名 + 密码」；注册页为「用户名 + 手机号 + 密码」，手机号 11 位校验
- [ ] 成员邀请、管理员建号/重置密码均按手机号查找，提示文案不出现“邮箱”
- [ ] 主界面：侧栏 logo、主题色为蓝色，菜单/上传/空态等图标均为蓝色，深色模式无绿色残留、无橙色反色
- [ ] 头像菜单：无「帮助与文档」「GitHub」
- [ ] 设置：无 Ollama、无 WeKnora Cloud、无网络搜索；成员管理无「了解 RBAC」
- [ ] 设置 → 发布集成：只有 IM 集成、MCP 服务（无网页嵌入 / CLI / Chrome 插件 / Claw Skill / API 集成）
- [ ] 智能体编辑器：集成状态行只有「IM 集成 · n」，无「网页嵌入」；左侧导航无「网络搜索」
- [ ] 新对话选择智能体：详情「能力」区只有图片上传，无网络搜索
- [ ] 聊天输入框：无网络搜索按钮
- [ ] 设置 → IM 集成：描述只提钉钉/企业微信，无「查看接入文档」，平台下拉只有钉钉（首位）+ 企业微信
- [ ] 设置 → 发布集成：无「API 集成」入口；旧 `?section=integration-api` 深链仍可打开原页面且无「API 文档」区块
- [ ] 工具箱：只剩技能 / MCP；浏览器连接旧链接不报错
- [ ] 对话输入框（选完智能体后）不再出现「本机浏览器」图标及 BrowserSkill 提示
- [ ] 浏览器控制台无新增报错，前端 network 无 4xx/5xx 激增
- [ ] 设置 → 模型管理：无「查看内置模型管理指南」、无「模型目录」入口；添加模型时厂商下拉只有「自定义 (OpenAI 兼容接口)」，模型名称为纯文本输入且无提示字
- [ ] 设置 → 系统管理 → 系统全局 →「空间」tab：可按空间 ID 查询并修改单个空间配额（GB/MB，最小 1）
- [ ] 新建智源助手对话：默认问题不再触发 weknora 文档；工具调用显示「搜索产品文档 / 阅读产品文档」
- [ ] 设置 → 系统管理：无「模型目录」菜单
- [ ] 设置 → 平台 → 版本信息：非系统管理员不可见（导航项隐藏、深链显示无权限）
- [ ] `docker images` / `docker ps` 中的本产品镜像与容器均为 `jsnx/zsource-*` / `ZSource-*`
- [ ] 设置 → 沙箱后端 → 添加配置：默认类型为 Docker
- [ ] 安装技能时进度文案不再出现 WeKnora；提示词里的路径为 `/opt/zsource/...` 与 `.zsource/...`
- [ ] 知识库设置 → 知识图谱：无「如何启用知识图谱？」按钮
- [ ] 知识库设置 → 数据源：新建时只有钉钉文档 / GitLab 两个连接器
- [ ] 设置 → 解析引擎：无 MinerU Cloud / PaddleOCR-VL Cloud / 智源云
- [ ] 知识库解析设置、附件上传：同样不再出现上述云解析引擎
- [ ] 设置 → 沙箱配置：问号弹层无「集群搭建指南」，配置抽屉无「Cube API Key 说明」「构建模板」两条文档链接（E2B 仪表盘链接保留）
- [ ] 添加/编辑模型 → 高级设置：无「查看字段说明」链接
- [ ] 系统管理员添加模型时底部有「全员可见」勾选框；勾选后其他空间可见且只读；该模型卡片有删除按钮，YAML 管理的模型仍不可删
- [ ] 模型回答「你是谁」时称「智源」，不出现 WeKnora / Tencent；提示词为中文
- [ ] 内置助手显示为「智源助手」
- [ ] `docs/customization/changes.md` 中对应条目状态改为「已实施」
- [ ] （ZS-34）`DB_DRIVER=mysql` 时应用健康启动，迁移到最新版本；`GET /api/v1/vector-stores` 返回 `__env_milvus__`（Milvus）
- [ ] （ZS-34）MySQL 下注册/登录、知识库创建、系统设置、Wiki 页面/搜索/链接、图库列表、上传入队正常；限制见 `migrations/mysql/README.md`
- [ ] （ZS-34）GoldenDB 6.1：无需 DBA 开启 `log_bin_trust_function_creators`（迁移不建触发器）；关注 `clientFoundRows` 与 `RowsAffected` 语义、迁移锁名非空、应用日志无 1093/3057/1205 等方言错误；图库投影 `chunk_images` 由应用层维护（上传/启停/编辑/删除/移动后与 `chunks.image_info` 一致）
- [ ] （ZS-35）MCP 端点勾选 `prepare_document_upload` 后：调用工具拿到 `upload_url` / `upload_token`，用 `curl -X PUT --data-binary @文件 -H "Authorization: Bearer <upload_token>" <upload_url>` 可导入 PDF/DOCX/XLSX 等并返回文档；重复上传返回 409；错误令牌、过期会话或已消费令牌返回 404；未勾选该工具的端点调用上传返回 403
