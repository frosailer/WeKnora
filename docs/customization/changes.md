# 变更明细（ZS-01 ~ ZS-35）

> 说明：行号为**改动前**上游代码的大致位置，用于快速定位；上游升级后行号可能漂移，以「定位锚点」为准。
> 条目结构以实际小节为准：目标、改动位置（或定位锚点）、行为与注意事项、风险 / 限制、回退方式。

## 实施记录

| 日期 | 变更 | 结果 |
| --- | --- | --- |
| 2026-11-13 | ZS-01 ~ ZS-13 | 品牌改名、蓝色主题（图标 / favicon / 登录页）；隐藏用户菜单外链、设置导航 Ollama/Cloud/网络搜索、成员管理 RBAC 链接、API 文档区块、网页嵌入/CLI/Chrome/Claw 集成入口及其在智能体编辑器、聊天输入框的引导；IM 平台收敛为钉钉 / 企业微信；工具箱移除浏览器连接；语言仅中英；后端提示词中文化并把对内/对外的研发主体表述改为「产品研发部」。验证：语言文件经 Node 解析通过、提示词与内置智能体 YAML 经 Python 解析通过、`WeKnora` 可见词残留 0（仅保留 `X-WeKnora-Signature` 协议头示例等标识）、无 lint 报错。 |
| 2026-11-14 | ZS-14 | 模型管理：删除内置模型指南、厂商只保留 `generic`、管理员创建全员可见模型、编辑不再清空 `managed_by`。 |
| 2026-11-15 | ZS-15 | 隐藏云解析引擎（MinerU Cloud / PaddleOCR-VL Cloud / 智源云）；沙箱配置与抽屉移除集群搭建指南、Cube API Key 说明、构建模板链接。 |
| 2026-11-15 | ZS-16 | 登录改用户名；注册/成员/邀请/管理员操作改手机号（复用 `email` 列，零 DDL）。 |
| 2026-11-15 | ZS-17 | MCP Server 副标题改为「供 ZEngine 直接连接」。 |
| 2026-11-15 | ZS-18 | 知识库设置：移除「如何启用知识图谱？」；数据源只保留钉钉文档与 GitLab。 |
| 2026-11-16 | ZS-19 | 镜像/容器改名 `jsnx/zsource-*`；沙箱默认镜像与前端默认后端同步。 |
| 2026-11-16 | ZS-20 | 技能安装与沙箱内部标识去 WeKnora：提示词、目录、快照、标签、进程名统一 zsource。 |
| 2026-11-16 | ZS-21 | 设置 → 平台 → 版本信息改为仅系统管理员可见。 |
| 2026-11-19 | ZS-22 | 系统全局新增「指定空间配额」：按空间 ID 查询并覆盖 storage_quota。 |
| 2026-11-19 | ZS-23 | 内置助手工具改名 zsource；文档库改由本地 `zsource-docs/` 编译进 app。 |
| 2026-11-20 | ZS-24 | 技能来源支持自建 SkillHub 的 `/space/<namespace>/<slug>` 路径。 |
| 2026-11-20 | ZS-25 | 工具描述、审批卡片、错误提示与生成 spec 去 WeKnora。 |
| 2026-11-20 | ZS-26 | 对话实体链接 scheme 改为 `zsource://`；不兼容旧 `weknora://`。 |
| 2026-11-20 | ZS-27 | MCP 接入面板只保留 Streamable HTTP，内容改为 ZEngine（zengine.json）的 remote 配置。 |
| 2026-12-01 | ZS-28 | 修复 `zsource://` 实体链接不渲染成可点击 chip（ZS-26 漏改的守卫）；Compose 项目名固定为 `zsource`。 |
| 2026-12-01 | ZS-29 | app 镜像内二进制 `WeKnora` → `ZSource`（`PROD_BINARY_NAME`），开发/Lite 产物名不变。 |
| 2026-12-01 | ZS-30 | 模型请求的 `User-Agent` 由 `WeKnora` 改为 `ZSource`（网关侧看到的调用标识）。 |
| 2026-12-01 | ZS-31 | 用户名只允许小写字母和数字：登录、注册、管理员创建用户三处表单统一校验。 |
| 2026-12-15 | ZS-32 | 平台管理员可修改用户用户名与手机号（新增 `POST /system/admin/users/update` 与用户列表「编辑」弹窗）。 |
| 2026-12-15 | ZS-33 | 修复审批卡片「内置操作」判断失效（前端比较值 `WeKnora` → `ZSource`，对齐 ZS-25 后端）；前端控制台日志前缀 `[WeKnora]` → `[ZSource]`。 |
| 2026-12-15 | 上游同步 | 合并 `upstream/main`（`e09481552`，v0.9.1）进 `dev-rebs`：7 个文件冲突已解决并重放全部定制，详见「上游同步记录（v0.9.1）」。 |
| 2026-12-17 | ZS-34 | 数据库/向量库切换：新增 `DB_DRIVER=mysql` 接线与 MySQL 8.0 / GoldenDB 6.1 基线迁移（`migrations/mysql/`、`scripts/mysql/gen_mysql_baseline.py`）；仓储层 Postgres 方言全部改写为 MySQL 分支（Wiki/图库/任务队列/系统设置/审批 upsert 等）；向量库改用 Milvus（`RETRIEVE_DRIVER=milvus`）。本地 `mysql:8.0 + milvus` 已验证迁移、注册登录、知识库、Wiki、图库、上传入队等；后补二/三轮方言加固与 GoldenDB 6.1 实测差异修复（`clientFoundRows`、`INSERT IGNORE`、`GET_LOCK` 锁名、`ESCAPE ?` 绑定、解析行锁失败闭合、反链顺序等）；2026-12-21 因 GoldenDB 不支持触发器，改为应用层维护 `chunk_images` 投影与 `mcp_services.updated_at`；2026-12-22 移除 000001 回填迁移（仅保留 `000000_init` 基线），范围写路径在 MySQL 分支改为加锁取 ID 后按 ID 写入（PG/SQLite 保持原单条语句/原事务结构，不引入额外事务与行锁），`chunk_images` 投影 replace/patch/delete 统一带 `tenant_id` 过滤；限制见 `migrations/mysql/README.md`。 |
| 2026-12-23 | ZS-35 | MCP 支持上传本地常见文档（PDF / DOCX / XLSX / PPTX / TXT 等）：新增 `prepare_document_upload` 工具与 `PUT /mcp/:endpoint_id/uploads/:upload_id` 上传路由；工具返回一次性 `upload_url` 与 `upload_token`，客户端用该令牌 PUT 文件字节后直接复用 `CreateKnowledgeFromFile` 入库（两步完成，无需再调 `add_document`）；上传令牌由工具签发（不依赖 MCP 端点 Bearer token，客户端无需读取端点配置），会话存 Redis、只保存令牌 SHA-256，Lua 原子比对并消费，导入前失败会恢复会话；`add_document` 补充文件 URL 说明，`file_name` 支持相对目录路径。 |
| 2026-12-24 | ZS-13 补充 | 发布集成导航隐藏「API 集成」入口：仅从 `frontend/src/config/integrations.ts` 的 `INTEGRATION_PREVIEW_ITEMS` 移除 `api`，`INTEGRATION_TABS`、`IntegrationSettingsSection.vue` 的 API 分支与旧深链均保留（按 ZS-13 的最小隐藏约定，不做历史兼容分支）。 |
| 2026-12-24 | ZS-34 补充 | 向量库默认标识去 WeKnora/xwrag 马甲：`internal/types/vectorstore.go` 的 schema 默认值与 `GetIndexNameOrDefault`、各 retriever（doris/elasticsearch v7+v8/milvus/opensearch/qdrant/tencentvectordb/weaviate）默认名称改为 `zsource` / `zsource_embeddings` / `Zsource_embeddings`；`docker-compose.yml` 的 `QDRANT_COLLECTION`/`MILVUS_COLLECTION` 默认值同步，前端向量库高级设置 placeholder 跟随新默认值。 |

---

## ZS-01 品牌名称替换（UI 文案）

**目标**：界面不再出现 `WeKnora`；中文用「智源」，英文用 `ZSource`。

**改动位置**

| 文件 | 处理 |
| --- | --- |
| `frontend/src/i18n/locales/zh-CN.ts`（约 71 处） | `WeKnora` → `智源`；`WeKnora Cloud` → `智源云`；`WeKnora 助手` → `智源助手` |
| `frontend/src/i18n/locales/en-US.ts`（约 73 处） | `WeKnora` → `ZSource`；`WeKnora Cloud` → `ZSource Cloud` |
| `frontend/index.html:4,13` | `<title>智源 ZSource</title>`；description 去掉 WeKnora |
| `frontend/embed.html:4` | `<title>智源 ZSource Embed</title>` |
| `frontend/src/views/settings/Settings.vue:377` | 该导航项本次直接隐藏（见 ZS-06），无需改文案 |
| `frontend/src/views/knowledge/components/FAQEntryManager.vue:2385-2388` | FAQ 示例数据改「什么是智源？」等 |
| `frontend/src/views/knowledge/settings/chunkingSamples.ts:13,15,19,74,112` | 分块预览示例文本改品牌；**保留 `github.com/Tencent/WeKnora` 仓库地址示例** |
| `frontend/src/views/settings/SystemInfo.vue:283` | 复制 Issue 模板里的 `- WeKnora version` → `- ZSource version` |

**绝对不能替换的字符串**（批量替换时的保护清单）

- 存储键：`WeKnora_settings`、`WeKnora_theme`、`weknora_lite_mode`、`weknora_pending_invite_token`
- 协议/头/标识：`X-WeKnora-*`、`X-WeKnora-Signature`、`weknora://`、`aud=weknora`、`serviceName === 'WeKnora'`
- 环境变量与命令：`WEKNORA_*`、`weknora`（CLI 二进制）、`@lyingbug/weknora`
- 真实仓库地址：`https://github.com/Tencent/WeKnora`
- 语气助词类小写标识：`weknora`（MCP 服务名、连接配置名等）

**实测判定依据**：`WeKnora` 大写共出现在 43 个 `.vue` 文件中，其中仅 7 个文件属于「界面文案」，其余是 `WeKnoraCloud*` API/类型、`WeKnora` 存储键、组件名、日志等。**只改这 7 个 + 2 个 html + 2 个语言文件即可覆盖全部 UI 可见文案。**

**风险**：低（纯字符串）。唯一注意点：i18n 文件是上游高频改动区，升级后建议用脚本重放而不是手工合并。

**回退**：`git checkout <upstream-tag> -- frontend/src/i18n/locales/zh-CN.ts frontend/src/i18n/locales/en-US.ts`

**实施备注（2026-11-13）**

- i18n 两个文件由 `docs/customization/tools/rebrand-i18n.mjs` 生成（幂等，支持 `--check`），未做手工逐行替换。
- `Settings.vue` 的 `weknoraCloud` 导航项没有硬编码「智源云」，改为引用既有键 `settings.weknoraCloud.title`（语言文件替换后自动变成「智源云 / ZSource Cloud」）；该项本身的隐藏属于 ZS-06，本轮不做。
- `chunkingSamples.ts` 只改示例正文中的品牌名，`git clone https://github.com/Tencent/WeKnora` 与 docker 镜像名保持原样。
- 校验：`node --experimental-strip-types` 解析两个语言文件通过（各 89 个顶层键）；`WeKnora` 可见残留 0 处，唯一保留的是 `X-WeKnora-Signature`（协议头示例）。
- 补齐遗漏：存储引擎「添加存储引擎」的路径前缀输入框 placeholder `weknora/` → `zsource/`（只是占位提示，`path_prefix` 实际默认值仍为空字符串）。
- 后端对象存储默认前缀同步：`internal/container/container.go` 里 `S3_PATH_PREFIX` / `OBS_PATH_PREFIX` / `OSS_PATH_PREFIX` 未配置时的 fallback 由 `weknora/` 改为 `zsource/`（`.env` 中显式配置的值优先级不变）。

---

## ZS-02 Logo 替换（`zsource.png`）

**目标**：所有品牌位使用 `frontend/src/assets/img/zsource.png`。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/components/menu.vue:6` | `src="@/assets/img/weknora.png"` → `zsource.png` |
| `frontend/src/views/auth/Login.vue:100` | 同上，`alt="智源 ZSource"` |
| `frontend/src/views/auth/Login.vue:1834-1836`（深色模式样式） | 原 `filter: invert(1) hue-rotate(180deg) brightness(1.1)` 是为反白单色 logo 设计的，换成彩色渐变 logo 后会偏色 → **删除该 filter** |

**favicon**：已替换 `frontend/public/favicon.ico`（85328 字节，多尺寸 ICO）。

**风险**：极低。需目测：侧栏 logo 与登录页各断点下的显示比例。

**实施备注（2026-11-13）**

- 两处引用切换为 `zsource.png`，`alt` 用「智源 ZSource」；`frontend/public/favicon.ico` 同步替换（85328 字节，多尺寸 ICO）。
- 登录页 logo 放大为 176 / 144 / 116 / 100px（对应默认、1024、768、480 断点），左上角改为普通 `div`，保留手型光标、不再跳转。
- 删除侧栏深色模式下 `invert(1) hue-rotate(180deg)` 的 logo 反色规则：该规则是为单色 logo 做的「保色相、翻亮度」，彩色 logo 会被整体偏色。
- `zsource.png` 为 2172×724（约 3:1，120px 宽下高约 40px，布局无需调整），体积 964KB；如需优化可另行压缩。

---

## ZS-03 主题色：绿 → 蓝

**目标**：全局品牌色改为 `#1F5EFF`，保留 `--td-success-*` 绿色语义（成功态就该是绿的）。

**调色板（写入 `frontend/src/assets/theme/theme.css`）**

> 主色 `#1F5EFF`；浅色为「浅底 → 深色」，深色模式反向（基准色是 `--td-brand-color-6`）。

浅色（`:root:root, :root:root[theme-mode="light"]`）：

| Token | 原值 | 新值 |
| --- | --- | --- |
| `--td-brand-color-1` | `#e9f8ec` | `#eaf0ff` |
| `--td-brand-color-2` | `#09f479` | `#8fb4ff` |
| `--td-brand-color-3` | `#08dd6e` | `#4d7dff` |
| `--td-brand-color-4` | `#07c05f` | `#1f5eff` |
| `--td-brand-color-5` | `#06b04d` | `#1749d6` |
| `--td-brand-color-6` | `#049b38` | `#1239ae` |
| `--td-brand-color-7` | `#038626` | `#0e2c85` |
| `--td-brand-color-8` | `#027218` | `#0a2168` |
| `--td-brand-color-9` | `#015e0d` | `#07184b` |
| `--td-brand-color-10` | `#004b05` | `#041030` |
| `--td-brand-color-disabled` | `#8ce0af` | `#a9c0ff` |

深色（`:root:root[theme-mode="dark"]`，注意该模式基准色是 `--td-brand-color-6`）：

| Token | 原值 | 新值 |
| --- | --- | --- |
| `--td-brand-color-1` | `#06b04d20` | `#1f5eff29` |
| `--td-brand-color-2` | `#015e0d` | `#07184b` |
| `--td-brand-color-3` | `#027218` | `#0a2168` |
| `--td-brand-color-4` | `#038626` | `#0e2c85` |
| `--td-brand-color-5` | `#049b38` | `#1749d6` |
| `--td-brand-color-6` | `#06b04d` | `#1f5eff` |
| `--td-brand-color-7` | `#07c05f` | `#4d7dff` |
| `--td-brand-color-8` | `#08dd6e` | `#8fb4ff` |
| `--td-brand-color-9` | `#09f479` | `#c9dbff` |
| `--td-brand-color-10` | `#a6fccf` | `#eaf0ff` |
| `--td-brand-color-disabled` | `#1a6b3b` | `#1239ae` |

**零散硬编码绿色（需要同时改）**

| 文件:行 | 现值 | 说明 |
| --- | --- | --- |
| `frontend/src/views/auth/Login.vue:836` | 大面积绿色渐变 | 改为 `linear-gradient(225deg, #03102e 0%, #06164d 15%, #0a2069 25%, #0e2a85 38%, #1642c2 50%, #1f5eff 65%, #4b7dff 78%, #7fa6ff 90%, #bdd2ff 100%)` |
| `frontend/src/views/auth/Login.vue:1821` | 深色模式绿渐变 | 改为 `#020a1f → #0b2269 → #1a4dd6` |
| `frontend/src/views/auth/Login.vue:872` | `rgba(16, 185, 129, 0.2)` 节点光晕 | `rgba(31, 94, 255, 0.2)` |
| `frontend/src/views/auth/Login.vue:1893` | `rgba(6, 176, 77, 0.15)` | `rgba(31, 94, 255, 0.15)` |
| `frontend/src/views/settings/ParserEngineSettings.vue:837,1162` | `#07c05f` | `#1f5eff`（`:1162` 保留 `!important` 语境） |
| `frontend/src/components/SpaceAvatar.vue:50` | `'#07c05f' → '#059669'` | 改为 `'#1f5eff' → '#00c2d1'` |
| `frontend/src/views/knowledge/settings/DataSourceSettings.vue:466` | `#07c05f` | `#1f5eff` |
| `frontend/src/components/EmbedInputField.vue:446` | `var(--embed-primary, #07c05f)` | fallback 改 `#1f5eff` |
| `frontend/src/components/AgentEmbedChannelPanel.vue:494` | `WEKNORA_BRAND_COLOR = '#07C05F'` | 改 `'#1F5EFF'`（变量名不改） |
| `frontend/public/weknora-widget.js:33` | `DEFAULT_COLOR = '#07C05F'` | 改 `'#1F5EFF'` |

**图标资源同步换色**

以下 26 个 SVG 内含品牌绿，已整体替换为蓝色版（`screenshot-1.svg` 同时把图中文字 `WeKnora` 改为「智源 zsource」）：

`Frame3718.svg`、`agent-active.svg`、`agent-green.svg`、`artifact-green.svg`、`automation-green.svg`、`context-compaction.svg`、`download.svg`、`file-add-green.svg`、`file-add-icon.svg`、`integration-green.svg`、`organization-green.svg`、`prefixIcon-green.svg`、`screenshot-1~4.svg`、`search-green.svg`、`setting-green.svg`、`toolbox-green.svg`、`upload-mask.svg`、`upload.svg`、`user-green.svg`、`websearch-globe-green.svg`、`zhishiku-green.svg`、`zhishiku-thin.svg`、`ziliao.svg`

**明确不改**

- `--td-success-color-*`（语义成功色，绿色正确）
- `frontend/src/views/chat/components/SandboxTerminal.vue:89-109` 的 `green/brightGreen`（终端 ANSI 语义色，改了反而不对）
- `--td-success-color-light` 作为「成功/已启用」底色的用法（语义正确；仅登录页 4 处「借用成功色当品牌色」的样式已改为品牌色）

**风险**：低-中。需要目测：浅色下 `brand-3` 作为 hover 的对比度、深色下按钮文字对比度、`brand-1` 作为浅底的文字可读性。

**实施备注（2026-11-13）**

- 调色板已按上表写入 `theme.css`（浅色 14 个变量 + 深色 14 个变量），已用脚本抽出变量复核。
- 登录页额外把 4 处「借用成功色当品牌色」的样式（`.form-hint`、注册按钮 hover、`.feature-icon`、语言项选中态）从 `--td-success-color-light` 换成 `--td-brand-color-light`，避免蓝字压淡绿底。
- 知识库页补齐两处同类遗留：`KnowledgeBase.vue` 的 `.breadcrumb-link:hover` 文字色、`.kb-settings-button:hover` 底色，以及 `FAQEntryManager.vue` 中同名面包屑与设置按钮，统一改回品牌色/品牌浅色。
- 终端语义绿（`SandboxTerminal.vue`）与全局 `--td-success-*` 保持不变。
- 连带失效的断言：`frontend/src/views/chat/components/SandboxTerminal.test.mjs` 仍在断言 `--td-brand-color-4: #07c05f`，按约定本轮不维护测试。

---

## ZS-04 登录页精简

**改动位置**：`frontend/src/views/auth/Login.vue`

1. 左侧 logo（`:99-101`）：`<a href="https://github.com/Tencent/WeKnora" target="_blank">` → `<div class="header-logo">`（保留 `cursor: pointer` 已有样式，去掉跳转与 `title`）。
2. 右上「官网」区块（`:105-113`）整段删除。
3. 右上「GitHub」区块（`:115-121`）整段删除。
4. `languageOptions`（`:434-441`）只保留 `zh-CN`、`en-US` 两项，`shortLabel` 保持「中文 / EN」。
5. 删除后无人使用的样式 `.header-link` 的 `svg` 规则可保留（无副作用，少改动优先）。

**风险**：低。注意 `.header-links` 只剩语言切换，右对齐布局不受影响。

**实施备注（2026-11-13）**

- 已落地：`<div class="header-logo">`（不跳转）+ 删除官网/GitHub 两个 `<a>` + `languageOptions` 仅中英。
- `.header-link` / `.language-switch` 样式保留，避免与上游样式结构产生冲突。

---

## ZS-05 用户菜单去掉「帮助与文档」「GitHub」

**改动位置**：`frontend/src/components/UserMenu.vue`

- 删除 `:129-138`（帮助与文档）与 `:139-149`（GitHub）两个 `.menu-item`。
- 删除脚本中 `openDocs`（`:515-518`）、`openGithub`（`:521-524`）及仅它们使用的 `docsUrl` import（`:237`）。
- `general.helpAndDocs`、`common.github*` 等 i18n 键保留（其它地方可能仍在用，且删键会触发 i18n 审计）。

**风险**：低。「重新打开新手引导」按钮（头像旁的 help-circle）保留，属于本地引导，不是外链。

**实施备注（2026-11-13）**

- 删除两个菜单项及其上方的分隔线（避免连续两条分隔线）；非 Lite 模式仍保留「退出登录」前的分隔线。
- 同步删除只服务于它们的 `openDocs` / `openGithub` 函数与 `docsUrl` import；`general.helpAndDocs`、`common.github*` 等 i18n 键保留不删。

---

## ZS-06 设置导航隐藏 Ollama / WeKnora Cloud

**改动位置**：`frontend/src/views/settings/Settings.vue`

- `navItems` 数组（`:374-401`）删除 `ollama`、`weknoracloud` 两项。
- `navGroups` 中 `models_runtime` 组的 `pickItems(['models', 'ollama', 'weknoracloud'])` → `pickItems(['models'])`。
- `<template>` 里 `currentSection === 'ollama'` / `'weknoracloud'` 的渲染分支与组件 import **保留**（改动最小；不可达代码无副作用，也方便后续恢复）。
- `frontend/src/config/settingsAccess.ts` 中对应两行保留（仅权限映射，无 UI 影响）。

**行为**：只是导航不再列出这两项；`?section=ollama` / `?section=weknoracloud` 深链或内部 `openSettings('ollama')` 调用仍能渲染原页面（模板分支保留），不会报错。正常使用中没有任何入口能到达它们。

**风险**：低。前端不再调用 Ollama / Cloud 相关接口，因此 `.env` 里 `OLLAMA_OPTIONAL=false` 不会产生前端报错。

**实施备注（2026-11-13）**

- `navItems` 删除两项，`navGroups` 的 `models_runtime` 只保留 `models`；`ollama` / `weknoracloud` 的模板分支与组件 import 保留（不可达，方便未来恢复）。
- `ModelEditorDialog.vue`、`ParserEngineSettings.vue` 中指向这两个 section 的「去配置」按钮未改：它们只在「选择 Ollama 本地模型」或「使用 Cloud Provider」时出现，本部署不会触及；保留模板分支后，即便触发也能正常打开对应页面。

---

## ZS-07 成员管理去掉「了解 RBAC」

**改动位置**：`frontend/src/views/settings/TenantMembers.vue:154-165`

- 删除 `<a class="doc-link" :href="docsUrl('tenantAuth')">…{{ $t('tenantMember.learnRbacGuide') }}…</a>`，保留 `sectionDescription` 文案。
- `docsUrl` import（`:533`）若无其它引用则一并删除（该文件仅此一处使用）。
- i18n 键 `tenantMember.learnRbacGuide` 保留不删。

**风险**：低。

**实施备注（2026-11-13）**

- 已删除链接与 `docsUrl` import；`sectionDescription` 段落保留。

---

## ZS-08 IM 集成收敛为钉钉 + 企业微信

**目标**：描述只提钉钉、企业微信；去掉「查看接入文档」；平台下拉只有钉钉（第一位）+ 企业微信。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/integrations/IntegrationSettingsSection.vue:9-17` | 删除 `<a :href="docsUrl('imIntegration')">…docLink…</a>`；`docsUrl` import（`:65`）若无其它引用则删除 |
| `frontend/src/i18n/locales/zh-CN.ts` → `agentEditor.im.description` | 改为「将智能体接入钉钉、企业微信，成员可以直接在群里提问。」 |
| `frontend/src/i18n/locales/en-US.ts` → `agentEditor.im.description` | 改为「Connect your agent to DingTalk and WeCom so members can ask questions in chat.」 |
| `frontend/src/components/IMChannelPanel.vue:671-681` `platformOptions` | 改为 `[{ dingtalk }, { wecom }]`，钉钉在首位 |
| `frontend/src/components/IMChannelPanel.vue:746,1027` 默认 `platform: 'wecom'` | 改为 `'dingtalk'`，与首位一致（`defaultChannelName('wecom')` 同步改 `'dingtalk'`） |

**无需兼容旧渠道**：本项目从未部署，不存在其他平台的历史渠道记录，`platformOptions` 直接收敛为两项即可，不需要为「已存在的其他平台」做特殊处理。

**不改**：后端 `internal/im/*` 的平台枚举与鉴权逻辑（继续支持，前端只是不暴露入口）。

**风险**：中。上游若新增平台，需要重新确认这里的两项；`platformOptions` 是唯一的入口收敛点，改动面很小。

**实施备注（2026-11-13）**

- `platformOptions` 已收敛为钉钉（首位）、企业微信；新建弹窗默认平台与默认渠道名同步改为钉钉。
- `PLATFORM_LOGO` 映射与其他平台的凭据表单保持原样（不再可达，但避免大范围删代码）。
- 该页描述与「查看接入文档」链接已按上表处理；`agentEditor.im.docLink` 等 i18n 键保留不删。

---

## ZS-09 API 集成删除「API 文档」区块

**改动位置**：`frontend/src/views/integrations/ApiIntegrationSettings.vue`

- 删除模板 `:78-89` 的 `<div class="row row--doc">…</div>`。
- 删除 `openApiDoc()`（`:1434-1436`）与 `docsUrl` import（`:705`）。
- 样式 `.row--doc`（`:1782-1784`）可保留。

**保留**：Base URL、API Key 管理、Principal 模式、签名示例、Playground 全部保留。

**实施备注（2026-11-13）**

- 已删除 `row--doc` 区块、`openApiDoc()` 与 `docsUrl` import；`.row--doc` 样式保留（无副作用）。

**风险**：低。

---

## ZS-10 工具箱移除「浏览器连接」

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/config/toolbox.ts:22-25` | 删除 `browserconnection` 项 |
| `frontend/src/config/settingsAccess.ts:27` | 删除 `browserconnection: 'viewer'`（`Record<string, …>` 不影响类型，但保持表与实际一致） |
| `frontend/src/views/toolbox/Toolbox.vue:29-37,49,63,74,78,84,98-102,120` | 删除 `browserconnection` 的分支、`BrowserConnectionSettings` import/渲染、`BrowserIcon` import、`useBrowserConnectionStore` 与 `browserStatus`、`summaries` 中的 `browserconnection` |
| `frontend/src/components/menu.vue:107-118,281-282,337-345` | 删除侧栏 toolbox 预览里的浏览器分支、`BrowserIcon` / `useBrowserConnectionStore` / `browserStackStatus` 与相关 watch（`TOOLBOX_ITEMS` 不含该项后这段已不可达，删掉可避免类型报错） |

**旧链接处理**：`/platform/toolbox/browserconnection` 不在 `TOOLBOX_ITEMS` 里，`selectedItem` 为空，既有的 `watch([selectedItem, visibleItems])` 会自动 `router.replace` 到第一个可见工具（通常是技能），不会停在空态。

**连带影响（可接受）**

- `frontend/src/config/toolbox.test.ts` 里「三项工具」的断言会失败 → 本项目不投入测试维护，仅记录在此。
- `frontend/src/views/settings/BrowserConnectionSettings.vue` 与 `stores/browserConnection.ts` **保留不删**（`BrowserTaskPreview` 与输入框的状态轮询仍在用；删文件会扩大冲突面）。
- 聊天里指向该设置页的两个入口一并移除：`Input-field.vue` 的「打开设置」链接（离线时只提示，不再跳转）、`BrowserTaskPreview.vue` 的「浏览器连接设置」按钮。

**风险**：中（涉及联合类型 `ToolboxSection`、`Record<ToolboxSection, …>` 与多处组件引用，漏删会导致 `vite build` 失败）。

**实施备注（2026-11-13）**

- `TOOLBOX_ITEMS` 只剩 `skills`、`mcp`；`settingsAccess` 表同步删除该项。
- `Toolbox.vue` 删除浏览器分支、`BrowserIcon` / `BrowserConnectionSettings` / `useBrowserConnectionStore` 与 `browserStatus`、`summaries.browserconnection`。
- `menu.vue` 侧栏工具箱预览删除浏览器图标与状态点，`browserStackStatus` / `useBrowserConnectionStore` / 相关 watch 一并删除。
- 全仓已无 `'browserconnection'` 的运行时引用（仅剩测试文件）。
- 补齐遗漏：`Input-field.vue` 工具栏里的「本机浏览器」按钮（`browser-source-btn` + tooltip「在工具箱中连接 BrowserSkill…」）删除，连带 `browserSourceUnavailableHint`、`toggleBrowserSource`、`BrowserIcon` import 与 `.browser-source-btn` / `.browser-source-tooltip` 样式。
- 补齐遗漏：空间默认配置页（`DefaultSettings.vue`）的「网络搜索」分组隐藏——`webSearchSupported` 恒为 `false`，模板与加载逻辑保留，便于上游合并。

---

## ZS-11 语言选项全局收敛为 zh-CN / en-US

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/settings/GeneralSettings.vue:22-27` | `t-select` 只保留 `zh-CN`、`en-US` 两个 `t-option` |

**不改**：`i18n/locales/*` 其余 4 个语言文件与 `App.vue` 的 TDesign locale 映射（保留能力，不暴露入口）。

**可选项（本次不做）**：`IMChannelPanel.vue`、`AgentEmbedChannelPanel.vue` 里的「回复语言 / 默认语言」下拉仍列 6 种——它们影响的是机器人回复语言，不是界面语言，保留更合理。

**实施备注（2026-11-13）**

- `GeneralSettings.vue` 只保留 `zh-CN` / `en-US` 两个选项。
- 其余 4 个语言文件与 `SUPPORTED_LOCALES` 定义未动，保留后续恢复能力。

---

## ZS-12 后端对外文案品牌化 + 提示词中文化

**目标**：模型/机器人不再自称 WeKnora；提示词由英文改为通顺中文，涉及公司主体的表述改为「产品研发部」。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `config/prompt_templates/*.yaml`（12 个文件、40 个模板） | `content` 与 `user` 提示全量中文化：系统提示 6、意图 7、兜底 5、Agent persona 8、上下文 4、改写 3、图谱 2，以及知识库描述 / 文档画像 / 问题生成 / 会话标题 / 关键词抽取各 1 |
| `config/prompt_templates/system_prompt.yaml`、`agent_system_prompt.yaml` | `You are WeKnora … developed by Tencent` → 「你是智源，一个由产品研发部研发的…」；`WeKnora Assistant/Analyst/Researcher/Fixer/Installer` → 「智源…」 |
| `config/builtin_agents.yaml` | 内置助手 5 语种 `name` / `description` 改为智源 / ZSource |

| `internal/handler/memory.go`、`internal/browserskill/authorization.go` | 下载文件名 `weknora-memories.json` / `browser-skill-weknora.zip` → `zsource-*` |
| `internal/application/service/automation.go`、`internal/mcpserver/tools_ask.go`、`internal/handler/session/host_approval_mode.go`、`internal/handler/sandbox_check.go`、`internal/im/service.go` | 用户可见错误/提示文案改「智源 / ZSource」 |
| `internal/mcpserver/server.go`、`cmd/server/main.go` | MCP 服务说明、Swagger 标题/描述/联系人改名 |

**翻译与改写原则**

- 只改 `content`、`name`、`description` 的文本；`id`、`mode`、`has_knowledge_base`、`has_web_search`、`default` 等结构字段一律不动，`id: "weknora_assistant"` 是 DB 引用键，**必须保留**。
- 占位符 `{{language}}` / `{{current_time}}` / `{{kb_documents}}` / `{{query}}` 原样保留。
- 工具名、路径、命令、环境变量、`<role>` / `<workflow>` / `<isolation>` 等结构标签保持原样（如 `search_weknora_docs`、`read_weknora_doc`、`.weknora/requirements.json`、`SKILL.md`、`sys.path`、`uv pip install`）。
- 机器可读的枚举与字段名保持英文：意图枚举（`greeting` / `kb_search` / `follow_up` …）、实体类型 `EntityTypes`（Person / Organization / …）、JSON 字段名（`summary` / `gist` / `topics` / `source` / `target` / `strength` …）。
- 公司/团队主体表述（原 `developed by Tencent`）统一改为「产品研发部」；`Tencent/WeKnora` 的 import 路径与仓库地址不动。

**生效条件**

1. 提示词与 `builtin_agents.yaml` 都打包在 app 镜像里，docker-compose 只挂载 `config/config.yaml`，因此**必须 `docker compose build app` 重新构建**，改宿主机文件不生效。
2. 提示词遵循「显式文本优先」：DB 中已自定义过提示词的空间不会被 YAML 覆盖。本项目为新部署、无存量数据，不存在该问题。
3. `ZSource Cloud` 仍指向腾讯真实服务地址 `https://weknora.weixin.qq.com`，本部署不使用该 Provider，仅改展示名。

**不改**：`github.com/Tencent/WeKnora` import 路径、`weknoracloud` Provider ID、`weknora-ok` 探测标记、`WEKNORA_*` 环境变量、`serverName = "weknora"`、`service_name: "WeKnora"`（前端 `ToolApprovalCard` 依赖它判断工具展示）。

**风险**：中（`config/prompt_templates/*` 与 `config/builtin_agents.yaml` 是上游高频改动区，升级时冲突面较大；但都是纯文本，没有数据/接口风险）。

**实施备注（2026-11-13）**

- 12 个提示词文件、40 个模板已全量中文化，用 Python `yaml.safe_load` 校验通过；模板 `id` 与占位符集合（`{{language}}` / `{{query}}` / `{{contexts}}` 等）与改动前完全一致。
- `builtin_agents.yaml` 仍为 7 个内置智能体，`id`、`system_prompt_id`、`config` 未动。
- 后台文案统一使用「智源 / ZSource」，未改成「产品研发部」（该处指代产品本身，不是研发主体）。
- 共改动 9 个 Go 文件、13 个 YAML。

---

## ZS-13 隐藏网页嵌入 / CLI / Chrome 插件 / Claw Skill / 网络搜索入口

**目标**：设置里不再出现「网页嵌入」「CLI」「Chrome 插件」「Claw Skill」「网络搜索」五项。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/config/integrations.ts` | `INTEGRATION_PREVIEW_ITEMS` 原只保留 `im`、`api`、`mcpserver`；2026-12-24 移除 `api`，只保留 `im`、`mcpserver`；**`INTEGRATION_TABS` 不动**（路由别名与深链仍可用） |
| `frontend/src/views/settings/Settings.vue` | `navItems` 删除 `websearch`；`navGroups` 的 `data_extensions` 只保留 `vectorstore / parser / storage / sandbox` |
| `frontend/src/views/agent/AgentEditorModal.vue` | 集成状态行删除「网页嵌入 · n」入口；`loadAgentIntegrationCounts` 只查 IM 渠道，不再调用 `listEmbedChannels`；左侧导航删除「网络搜索」项（`navItems` 与 `navGroups` 同步），配置区块保留但不可达 |
| `frontend/src/components/AgentCreateContextualGuide.vue` | 删除指向 `agent-editor-nav-websearch` 的引导步骤（否则新手指引会在缺失目标上重试约 1.4s 再跳过） |
| `frontend/src/components/Input-field.vue` | 删除聊天输入框的网络搜索按钮（模板、`toggleWebSearch`、`showWebSearchButton` / `isWebSearchEnabled` / `isWebSearchDisabledByAgent` / `isWebSearchEnabledByAgent` 及 `.websearch-btn`、`.websearch-icon` 样式）；保留 `loadWebSearchConfig` 的数据预取与「未配置则关闭开关」的兜底 |
| `frontend/src/components/AgentSelector.vue` | 删除智能体详情「能力」区的「网络搜索」标签，以及随之无用的 `getWebSearchCapability*` / `isWebSearchReadyForAgent` 等判定、`useChatResourcesStore` 与 `ensureWebSearchProviders()` 调用 |
| `config/builtin_agents.yaml` | 7 个内置智能体的 `web_search_enabled` 全部置为 `false`（原为 3 个 `true`） |

**行为**

- 设置左侧导航的「发布集成」只剩 IM 集成、MCP 服务（2026-12-24 起 `api` 入口隐藏，旧深链仍可打开原页面）。
- 智能体编辑器的集成状态行只剩「IM 集成 · n」；左侧导航不再有「网络搜索」，新建引导也不再指向它。
- 聊天输入框不再有网络搜索按钮（数据层的 provider 预取与开关兜底保留）。
- 新对话选择智能体时，详情面板的「能力」区只剩「图片上传」，不再出现「网络搜索 开启/未配置/关闭」。
- 访客侧 `EmbedInputField.vue` 的 `embed-websearch-btn` **未改**：它只在网页嵌入渠道内出现，而该渠道入口已隐藏，正常使用不会触达。
- `config/builtin_agents.yaml` 只影响**首次 seeding**：内置智能体配置已落库，启动时只覆盖多语言名称/描述/头像，不会改 `custom_agents.config`。沿用旧库时需重置数据或手动把内置行的 `config.web_search_enabled` 改成 `false`。
- 智能体列表卡片上的网络搜索徽标（`AgentList.vue`，`v-if="config.web_search_enabled"`）未改：新库/已改为 false 的行不会显示；存量行仍为 true 时会显示，需要的话可一并去掉。
- `?section=integration-embed`、`integration-cli`、`integration-chrome`、`integration-claw`、`websearch` 深链仍能打开原页面（模板分支保留），不会报错。
- `frontend/src/views/agent/AgentList.vue` 里 `?section=embed` 的历史跳转映射保留未改（仅旧链接兼容，正常入口已不存在）。

**不改**：`INTEGRATION_TABS`、`INTEGRATION_TAB_CAPABILITY`、`IntegrationSettingsSection.vue` 的各 tab 分支，以及对应 i18n 键。

**风险**：低-中。上游若新增集成 tab，只需决定是否加入 `INTEGRATION_PREVIEW_ITEMS`；`Settings.vue` 的 `data_extensions` 与 `navItems` 需保持一致。

---

## ZS-14 精简模型管理 + 管理员创建全员可见模型

**目标**

1. 删除「查看内置模型管理指南」入口；删除高级设置里的「查看字段说明」链接；
2. 厂商下拉只保留「自定义 (OpenAI 兼容接口)」；模型名称改为纯文本输入（无默认提示字），不再展示模型目录候选；
3. 移除设置 → 系统管理 → 「模型目录」菜单，以及模型管理页右上角的同名入口；
4. 系统管理员创建模型时可勾选「全员可见」，模型对所有空间可见；
5. 编辑模型不再清空 `managed_by`，YAML 归属保持不变。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/settings/ModelSettings.vue` | 删除内置模型指南链接；删除右上角「模型目录」入口；创建时把 `isBuiltin` 透传为 `is_builtin`；删除保护改为「仅 YAML 管理的内置模型不可删」 |
| `frontend/src/components/ModelEditorDialog.vue` | 删除高级设置里的「查看字段说明」链接；模型名称固定为纯文本输入（去掉目录下拉、默认 placeholder 与目录提示）；创建模式 + 系统管理员时，底部按钮左侧显示「全员可见」勾选框（带说明 tooltip）；提交时带 `isBuiltin`；关闭/重置时清空 |
| `frontend/src/views/settings/Settings.vue` | 系统管理分组移除 `model-catalog` 导航项（页面与深链保留） |
| `frontend/src/api/model/index.ts` | `ModelConfig` 增加 `is_builtin` / `managed_by` |
| `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts` | 新增 `model.editor.globalVisible`、`globalVisibleHint` |
| `internal/models/providers/builtin.go` | `Builtins()` 只注册 `newGenericProvider()`（其余厂商定义文件保留） |
| `internal/handler/model.go` | `CreateModelRequest` 增加 `is_builtin`；非系统管理员设置该字段返回 403 |
| `internal/handler/dto/model.go` | 模型响应暴露 `managed_by`（前端据此判断能否删除） |
| `internal/application/service/model.go` | `CreateModel` 校验系统管理员并保持 `managed_by` 为空；`UpdateModel` / `UpdateModelCredentials` / `ClearModelCredential` 不再清空 `managed_by`；`DeleteModel` 只拒删 YAML 管理的模型，全员可见模型仅系统管理员可删 |

**行为**

- 添加/编辑模型不再展示模型目录：名称输入框不带 placeholder，也没有候选下拉；`catalogModelOptions` 与两个目录选择回调一并删除（目录数据仍用于解析默认能力）。
- 「全员可见」只在**创建**时可选，且仅系统管理员可见；写入 `is_builtin=true`、`managed_by=""`。
- 该模型对其他空间只读：既有 DTO 逻辑会对非系统管理员剥离 `base_url`、`extra_config` 与凭据。
- 系统管理员编辑/删除该模型；其他空间的租户管理员调用会被服务端拒绝。
- 编辑 YAML 管理的模型时 `managed_by` 保持 `"yaml"`，下次启动 `builtin_models.yaml` 仍会按文件覆盖该行（以文件为准）。
- 全局模型不受 YAML 影响（`managed_by` 为空，启动 reconcile 不会碰它）。
- 删除时按行自身的 `tenant_id` 执行（系统管理员可能处在另一个空间，否则 `Delete` 会命中 0 行）。
- 卡片上的删除按钮判断改为：普通模型看租户管理员；内置模型要求系统管理员且 `managed_by !== "yaml"`（YAML 管理的仍无删除入口）。

**注意**

- 厂商只剩 `generic` 后，历史行若写着 `openai` / `aliyun` 等，会按 `runtime.Resolve` 的既有行为降级为「OpenAI 兼容 baseline」，仍可正常调用。
- 需要重建 app 镜像；前端需重新构建。

**风险**：中（涉及厂商注册、删除规则与 `managed_by` 语义；均为纯后端逻辑，无数据迁移）。

---

## ZS-15 隐藏云解析引擎 + 移除沙箱集群指南链接

**目标**

1. 设置 → 解析引擎：不再展示 `MinerU Cloud`、`PaddleOCR-VL Cloud`、`智源云`（实际为腾讯云服务，`weknoracloud`）三个云解析引擎；
2. 设置 → 沙箱配置：问号弹层里的「集群搭建指南」链接删除。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/config/parserEngines.ts`（新增） | 定义 `HIDDEN_PARSER_ENGINES = { weknoracloud, mineru_cloud, paddleocr_vl_cloud }` 与 `filterVisibleParserEngines()` |
| `frontend/src/stores/editorResources.ts` | `parserEngines` 拉取后统一过滤，知识库解析设置、附件上传等所有消费者都看不到云引擎 |
| `frontend/src/views/settings/ParserEngineSettings.vue` | 设置页直接调接口，复用 `filterVisibleParserEngines` 过滤卡片列表；各引擎配置区块、`CONFIGURABLE_ENGINES`、`ENGINE_ORDER` 保留 |
| `frontend/src/views/settings/SandboxSettings.vue` | 删除问号弹层里的「集群搭建指南」链接、`sandboxGuideUrl`、`docsUrl` import 与 `.hint-popover__link` 样式 |
| `frontend/src/components/SandboxConfigEditorDrawer.vue` | 删除 `cubeApiKeyWhere`（Cube API Key）与 `howToBuildTemplate`（构建模板）两条文档链接，以及 `clusterGuideUrl`、`docsUrl` import |

**行为与注意**

- 引擎定义、凭证校验与后端解析能力都保留，只是 UI 入口被裁掉；已有知识库若配置了云引擎，解析仍按原配置执行。
- 沙箱配置里引用第三方仪表盘的链接（E2B API Keys）保留，只删指向 WeKnora 文档的两条。

**风险**：低（纯前端展示裁剪）。

---

## ZS-16 用户名登录 + 手机号注册（复用 email 列）

**目标**

1. 登录改为「用户名 + 密码」，用户名归一化为小写；
2. 注册、添加成员、邀请、管理员建号/重置密码全部改用**手机号**；
3. 不新增数据库列：**复用 `users.email` 列存手机号**（唯一索引继续复用），前端只把邮箱相关文案/校验换成手机号。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/types/user.go` | `LoginRequest.Email` → `Username`（`required,min=2,max=50`）；`RegisterRequest.Email`、`AdminCreateUserRequest.Email` 改为 `required,len=11,numeric`；`User.Email` 加注释说明存手机号 |
| `internal/application/service/user.go` | `Login` 改用 `GetUserByUsername` 并做 `Trim/ToLower`；注册时用户名归一化；错误文案改「用户名或密码错误」「手机号已注册」等 |
| `internal/handler/auth.go` | 登录字段、必填校验、日志与提示文案改用户名；注册提示改手机号 |
| `internal/handler/tenant_member.go`、`tenant_invitation.go`、`auth_register_by_invite.go` | email 字段校验改为 11 位数字；「用户不存在」提示改手机号 |
| `internal/handler/system.go`、`internal/types/organization.go` | 重置密码 / 组织成员的 email 校验改为 11 位数字 |
| `frontend/src/views/auth/Login.vue` | 登录框改为用户名（`autocomplete=username`、`autocapitalize=off`）；注册框改为手机号（`type=tel`、`maxlength=11`、`^1[3-9]\d{9}$`）；注册成功后回填用户名 |
| `frontend/src/api/auth/index.ts` | `LoginRequest` 的 `email` → `username` |
| `frontend/src/views/settings/TenantMembers.vue`、`views/system/CreateUserDialog.vue`、`views/system/ResetPasswordDialog.vue` | `email: true` 规则改为手机号正则（字段名仍是 `email`，走原接口） |
| `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts` | 邮箱相关文案统一改为手机号；登录错误提示改为「用户名或密码」 |

**行为与限制**

- 数据库零 DDL：`email` 列继续非空、唯一，只是写入手机号；API 载荷字段名也仍是 `email`（除登录改为 `username`）。
- 手机号校验：前后端统一 `^1[3-9]\d{9}$`（后端用 `len=11,numeric` + 前端正则）。
- 邀请 / 添加成员 / 组织成员 / 管理员重置密码都通过原来的 `GetUserByEmail(手机号)` 查找用户，逻辑未改。
- **未适配**：OIDC（仍按真实邮箱匹配，本部署不启用）；Lite 的 `AutoSetup`（不在部署范围）。
- **未同步 Go 单测**：`LoginRequest` 字段改名后，`internal/application/service` 下的测试仍按 `Email` 构造，`go test` 会编译失败；按约定本项目不维护 Go 单测，`go build` 不受影响。
- 前端 i18n 继续沿用 `auth.email*` 等键，仅值改为手机号，避免大范围改模板；后续新增语言需注意。

**风险**：中低。字段名与语义不一致（`email` 实为手机号），靠本文件与模型注释约束；若将来启用 OIDC 或对接外部邮件能力，需要先做一次字段语义拆分。

---

## ZS-17 界面文案微调

| 文件 | 改法 |
| --- | --- |
| `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts` | 设置 → MCP Server 副标题由「供 Claude Desktop、Cursor、Claude Code 等 MCP 客户端直接连接」改为「供 ZEngine 直接连接」 |

**未改**：同页接入片段里的 Cursor / VS Code / Claude Code / Claude Desktop 说明是真实操作步骤，保持原样。后续零散文案调整统一记在本条。

---

## ZS-18 知识库设置精简（知识图谱 / 数据源）

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/knowledge/settings/GraphSettings.vue` | 删除「如何启用知识图谱？」按钮，以及随之无用的 `handleOpenGraphGuide`、`graphGuideUrl`、`docsUrl` import |
| `frontend/src/views/knowledge/settings/DataSourceEditorDialog.vue` | 新建数据源的连接器类型只展示 `dingtalk`（钉钉文档）与 `gitlab`：模板改为遍历 `visibleConnectorDefs`；`connectorDefs` 保留全量，编辑已有数据源仍可解析字段 |

**注意**

- 连接器只过滤「新建」入口；已有其他类型的数据源卡片、图标与字段配置仍能正常显示/编辑。
- `graphSettings.howToEnable` 文案键保留（其他语言仍在用，且删除键会触发 i18n 审计）。

**风险**：低（纯前端展示裁剪）。

---

## ZS-19 镜像与容器改名（weknora → zsource / wechatopenai → jsnx）

**目标**：部署侧镜像名、容器名统一为 `jsnx/zsource-*`，与产品名一致；沙箱默认镜像与前端默认后端同步。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `docker-compose.yml` | 4 个构建镜像改为 `jsnx/zsource-{ui,app,sandbox,docreader}:${WEKNORA_VERSION:-latest}`；`weknora-odl-hybrid:local` → `jsnx/zsource-odl-hybrid:local`；22 处 `container_name: WeKnora-*` → `ZSource-*`（含 postgres/redis/minio/neo4j 等第三方容器）；网络 `WeKnora-network` → `ZSource-network`（定义 + 全部服务的 `networks:` 引用）；注释中的旧容器名/网络名同步。`mcp` 服务**不写 `image:`**，保持上游行为（镜像名由 compose 按目录推导为 `weknora-mcp`，避免 `pull` 依赖 registry） |
| `Makefile` | `DOCKER_IMAGE`、各 `docker build -t`、帮助文案 → `jsnx/zsource-*` |
| `scripts/build_images.sh` | 4 个镜像及 `cube` / `desktop` 变体标签、日志文案 → `jsnx/zsource-*` |
| `internal/sandbox/sandbox.go` | `DefaultDockerImage` 等 4 个默认镜像常量 → `jsnx/zsource-sandbox:main*`（`template_catalog.go` 依赖它判定标准模板） |
| `frontend/src/components/SandboxConfigEditorDrawer.vue` | `defaultDockerImage` 同步为 `jsnx/zsource-sandbox:main`；新建沙箱配置的默认后端改为 `docker`（Docker 能力未开启时回退 `cube`）；后端类型下拉把 `docker` 排到第一位 |
| `frontend/src/views/settings/SandboxSettings.vue` | 沙箱类型标签顺序把 `docker` 排到后端类型的第一位（「全部」仍在最左）；列表与创建入口不变 |

**行为与注意**

- `WEKNORA_VERSION` 环境变量名保持不变，避免改 `.env`；compose 里只替换镜像仓库名。
- 本地沙箱默认镜像从 `wechatopenai/weknora-sandbox:main` 变为 `jsnx/zsource-sandbox:main`，需按新名构建（`make docker-build-*` 或 `scripts/build_images.sh`）后再启用 Docker 沙箱。
- 已有环境需 `docker compose down` 后重新 up；旧镜像/旧容器名不会自动清理。网络名变更后旧网络（`<项目>_WeKnora-network`）不会自动删除，确认无容器占用后可 `docker network rm`。
- **未改**：SearXNG 的 `INSTANCE_NAME=weknora-searxng` 与默认 secret、`.github/workflows/docker-image.yml`（不用于本部署发布）、`WEKNORA_*` 环境变量、`mcp` 服务的自动镜像名（`weknora-mcp`，只在 `docker images` 里可见，不影响运行）、`docker-compose.dev.yml` 的 `WeKnora-network-dev`（开发环境不在范围）。

**风险**：低（部署命名；需要重建镜像与容器）。

---

## ZS-20 沙箱 / 技能安装去除 WeKnora 标识

**目标**：技能安装过程中界面不再出现 WeKnora 文案与 `weknora` 路径；沙箱内目录、进程名、快照命名、容器标签统一为 `zsource`。

**改动位置**

| 分组 | 文件 | 改法 |
| --- | --- | --- |
| 安装提示词 | `internal/application/service/tenant_skill_install.go` | `Install this WeKnora skill into the sandbox image.` → `Install this ZSource skill …` |
| 技能路径 | `internal/sandbox/workspace/layout.go` | `/opt/weknora/tenant/skills` → `/opt/zsource/tenant/skills`；`/var/lib/weknora/*` → `/var/lib/zsource/*` |
| 技能路径 | `internal/sandbox/skill_paths.go`、`tenant_skill_runtime_verify.go`、`internal/agent/tools/skill_file.go` | `.weknora/requirements.json` / `.weknora/bin` / `.weknora/install-report.json` → `.zsource/*`；`skillShellArgv0 = "zsource-skill"` |
| 快照与模板 | `internal/sandbox/docker_snapshot.go`、`template_catalog.go` | 快照命名空间 `zsource-skill` / `zsource-fork`；commit 信息 `zsource skill snapshot` / `zsource fork snapshot`；模板名 `zsource` / `zsource-desktop` |
| 技能快照镜像名 | `internal/application/service/tenant_skill_install.go` | 每次安装生成的 tag 由 `weknora-sk-t<tenant>-<config>-gN` 改为 `zsource-sk-…`：只需改 `skillSnapshotNamePrefix()` 的格式串，以及 `strings.HasPrefix/TrimPrefix` 两处解析（不改解析就认不回自己建的快照）。否则 `docker ps` 会显示 `zsource-skill/weknora-sk-…` 这种半新半旧的镜像名 |
| 容器标签与标记 | `docker_engine.go`、`docker_idle_sweeper.go`、`docker_template_catalog.go`、`docker_remote_client.go`、`shell_job_scripts.go` | `com.weknora.sandbox.*` → `com.zsource.sandbox.*`；活跃度标记 `/var/lib/zsource-sandbox-activity`（含检测脚本同步） |
| 进程标识 | `docker_remote_client.go`、`docker_terminal.go`、`sandbox.go` | 进程 argv `zsource-exec` / `zsource-write` / `zsource-terminate`；`DesktopBasicAuthUser = "zsource"`；沙箱内 git 提交者 `agent@zsource.local` |
| 沙箱镜像 | `docker/Dockerfile.sandbox`、`docker/sandbox-pty-prompt.sh`、`docker/scripts/*` | `/etc/zsource`、`/usr/local/lib/zsource`、`/var/lib/zsource`、`zz-zsource-prompt.sh`、Chrome 策略 `zsource.json`、pty 函数 `zsource_set_pty_prompt`、`--auth-source zsource:` |
| 其它可见文案 | `tenant_skill_install.go`（`.zsource-seed.tar`）、`SandboxConfigEditorDrawer.vue`（TLS 证书路径 placeholder）、i18n ×2（Webhook 示例 URL、对象存储路径前缀示例） | 示例中的 `weknora` 改为 `zsource` |
| 前端 | `i18n/locales/zh-CN.ts`、`en-US.ts` | SystemInfo 版本说明改为 `zsource-app` / `zsource-ui` / `zsource-docreader`（只改中英两个语言文件） |

**未改（内部标识，界面不可见）**

- `WEKNORA_*` 环境变量（`WEKNORA_SKILL_OUTPUT_DIR`、`WEKNORA_BROWSER_ROOT`、`WEKNORA_SESSION_INPUT_DIR` 等，技能与 SDK 依赖）；
- Redis key `weknora:sandbox:*`、技能锁 key `weknora-skill-{install,image-lock,steer-lock}:*`、远端会话 metadata key `weknora_*`；
- `github.com/Tencent/WeKnora` import、`WeKnoraCloud` 类型/接口名、`X-WeKnora-Signature`、JWT `aud=weknora`；
- Go 单测与 `docker/scripts/tests/*` 仍引用旧路径（按约定不维护）。
- 桌面 / 本地宿主模式：`internal/localsandbox/*`、`cmd/desktop/*`、`internal/container/sandbox_host.go`、`background_shell_desktop.go`、`tenant_skill_host.go`、`docker/scripts/start-desktop.sh` 全部保持上游（不在本部署范围）；
- **app 镜像未改**：`docker/Dockerfile.app` 保持上游（`/opt/weknora/browserskill`、二进制名 `WeKnora`）；
- 浏览器技能功能已隐藏，相关脚本仅随沙箱镜像目录统一路径，未做额外适配；
- CLI 的 `.weknora/project.yaml`；
- 调试转储目录 `~/.weknora/investigate/llm-stream`（`WEKNORA_LLM_STREAM_RAW_DUMP` 开启时才写）；
- app 二进制名 `WeKnora` 与浏览器技能包文件名 `browser-skill-weknora-0.4.1.zip`（下载名已在代码里改为 `browser-skill-zsource.zip`）；
- `scripts/build-anydoc-lib.sh` 的构建标记 `.weknora-patched`（仅构建期使用）。

**生效条件与影响**

- 需要重建 **app** 与 **sandbox** 镜像；旧快照（`weknora-skill` / `weknora-fork`）与旧沙箱会话不再复用。
- 已安装技能目录由 `.weknora/` 变为 `.zsource/`，需重装技能或重建沙箱镜像。
- `WEKNORA_*` 环境名未改，技能脚本读取这些变量的逻辑不受影响。

**风险**：中（沙箱内路径/标签改名，漏改会表现为安装校验读不到 `requirements.json`，或容器标签查询不到）。

---

## ZS-21 版本信息仅系统管理员可见

**目标**：设置 → 平台 → 版本信息与「系统管理」同级，只有系统管理员能看到。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/config/settingsAccess.ts` | `SYSTEM_ADMIN_SETTINGS_SECTIONS` 增加 `'system'`；从 `SETTINGS_SECTION_MIN_ROLE` 移除 `system: 'viewer'` |

**行为**

- `Settings.vue` 的 `canSeeSection()` 先匹配系统管理员集合（且不做 `canAccessAllTenants` bypass），因此：普通成员/租户管理员看不到导航项，深链 `?section=system` 显示角色受限提示——与「系统管理」各页完全一致。
- 「平台」分组下只有该项，非系统管理员时整个分组消失。
- 后端 `/system/info` 接口权限未调整（仍按登录态返回），本次只做前端可见性。

**风险**：低（纯前端导航与访问控制）。

---

## ZS-22 指定空间存储配额

**目标**：系统管理 → 系统全局 →「空间」tab 里增加单空间配额覆盖，解决「只能改默认值 / 批量套用，无法给某个空间单独扩容」。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/application/repository/tenant.go` | 新增 `SetStorageQuota(ctx, tenantID, quotaBytes)`：只 `UPDATE storage_quota` 一列，0 行时返回 `ErrTenantNotFound` |
| `internal/types/interfaces/tenant.go` | `TenantService.SetTenantStorageQuota` + `TenantRepository.SetStorageQuota` |
| `internal/application/service/tenant.go` | `SetTenantStorageQuota`：拒绝 `quotaBytes<=0`、先查空间存在再写 |
| `internal/handler/system.go` | `GET /system/admin/tenants/:id/storage-quota`（查名称/已用/当前配额）与 `PUT .../storage-quota`（`{quota_bytes}`，`gt=0`），写审计 `system.setting_changed` / `tenant_storage_quota` |
| `internal/router/routes_auth_tenant.go` | `adminRoutes`（组级 `SystemAdmin()`）下注册 GET/PUT 两条路由；API key 需 `system_tenants_read` / `system_tenants_manage` |
| `frontend/src/api/system/index.ts` | `getTenantStorageQuota` / `setTenantStorageQuota` |
| `frontend/src/views/system/SystemSettings.vue` | 「空间」tab 的最后一行（紧接「邀请已注册用户时自动加入」）新增「为指定空间调整配额」：左侧说明 + 查询后的空间名/已用/当前配额，右侧控件为「空间 ID + 查询」「数值 + GB/MB + 保存」，复用现有 `.setting-row` 左右布局 |
| `frontend/src/i18n/locales/zh-CN.ts`、`en-US.ts` | `system.globalSettings.tenantQuota.*`（仅中英） |

**行为与限制**

- 配额不接受 0：后端 `gt=0`，前端最小 1；后端语义里 `<=0` 表示「不限」，避免误操作把空间变成无限。
- 展示区分两种字节：**已用** 用 `formatUsedBytes`，与「空间信息 → 已使用存储」同款格式化（自动单位 + 2 位小数，0 → `0 B`）；**配额** 用 `formatQuotaBytes`（0 → 「不限」）。早期版本两者共用导致新空间显示「已用 不限」，后来又因直接按 MB 换算出现长小数。
- 允许把配额降到已用以下：不删除已有数据，只阻止后续上传（页面有提示）。
- 读接口放在 `/system/admin` 下，不依赖跨空间访问开关（`EnableCrossTenantAccess` + `CanAccessAllTenants`），只要 SystemAdmin 即可。
- 审计记录 `target_type=tenant_storage_quota`、`target_id=<空间ID>`，`tenant_id=0`（平台级）。
- 未调整「默认配额只影响新建空间」的语义；「应用到所有空间」按钮仍会覆盖单空间设置（文案已提示）。
- Go 单测未同步：`TenantService` 接口新增方法后，测试里的 stub 未实现，`go test` 会编译失败；按约定不维护。

**风险**：低（新增接口与一个页面区块，不改既有配额校验逻辑）。

---

## ZS-23 内置助手：工具改名 + 自建文档库

**目标**：内置「智源助手」不再暴露 `weknora` 工具名与官方文档；文档改由本地目录编译进 app，内容后续自行维护。

**改动位置**

| 分组 | 文件 | 改法 |
| --- | --- | --- |
| 工具标识 | `internal/agent/tools/product_docs.go` | 工具 ID `search_weknora_docs` → `search_zsource_docs`、`read_weknora_doc` → `read_zsource_doc`；常量/类型/构造器改名（`ToolSearchZSourceDocs` 等）；描述文案 "WeKnora documentation" → "ZSource documentation"；错误提示里的工具名同步 |
| 注册与策略 | `internal/application/service/agent_service.go:634-635`、`agent_collaboration_inherited.go:193`、`internal/modelcontext/tool_policy.go:166-167` | 注册调用、并发白名单、工具策略 key 同步 |
| 提示词 | `config/prompt_templates/agent_system_prompt.yaml:201` | 提示词里的两个工具名同步（不同步会导致模型调用不存在的工具） |
| 内置智能体注释 | `config/builtin_agents.yaml:307-308` | 注释里的工具名同步 |
| 文档库 | **新增 `zsource-docs/`** | 复制 `website-docs/` 中被打包的 75 篇 md（7 个分类目录），页面路径与分类不变，品牌改写见 ZS-24；`zsource-docs/embed.go` 用 `//go:embed` 暴露 `Pages` |
| 文档加载 | `internal/productdocs/library.go` | import 从 `website-docs` 换成 `zsource-docs`；`Default()` 改 `Load(zsourcedocs.Pages)`；分类注释同步 |
| 文档链接 | `internal/productdocs/markdown.go:13` | `PublicBaseURL` 改为 `https://zsource.jsnx.net/docs/`（占位，暂无站点） |
| 前端 | `types/tool-results.ts`、`utils/catalogToolDisplay.ts`、`utils/agent-tool-icons.ts`、`views/chat/components/ToolResultRenderer.vue`、`views/chat/components/AgentStreamDisplay.vue` | 工具名判断/映射同步 |
| 文案 | `i18n/locales/zh-CN.ts` | 修掉被替换脚本改坏的键名 `search智源Docs` / `read智源Doc` → `searchZSourceDocs` / `readZSourceDoc`（en-US 原本已是正确键名） |

**行为与影响**

- 助手调用文档时显示「搜索产品文档 / 阅读产品文档」，不再出现 `search_weknora_docs`。
- 文档内容改为本地副本：上游更新 `website-docs` 不再影响运行时回答；本地改 `zsource-docs/*.md` 后需**重编 app**（`//go:embed` 编译期打包，不能挂载替换）。
- `website-docs/` 目录保留（上游 VitePress 站点与嵌入包仍在），但 app 不再 import 它，二进制里不再包含该副本。
- Go 单测（`product_docs_test.go`、`productdocs_test.go`）仍引用旧工具名与 `websitedocs.Pages`，`go test` 会编译失败；按约定不维护。

**风险**：中低（工具名、提示词、前端映射三处必须一致；文档为同构副本，分类与页面路径不变）。

---

## ZS-24 技能来源支持自建 SkillHub 的 `/space/...` 路径

**目标**：技能安装的「从来源安装」同时接受官方 `https://skillhub.cn/skills/<publisher>/<slug>` 与自建 SkillHub `http(s)://<host>:<port>/space/<namespace>/<slug>`。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/application/service/tenant_skill_source.go` | `parseRegistryURL` 中新增分支：路径以 `space/` 开头且段数 > 2 时，取最后一段作为 slug（`/space/<namespace>/<slug>`、`/space/<namespace>/skills/<slug>` 都适用），origin 仍为 `scheme://host`，下载地址为 `<origin>/api/v1/download?slug=<slug>` |

**行为与限制**

- 官方 SkillHub（`skillhub.cn`）仍走 `parseSkillHubCNURL`，API 固定 `https://api.skillhub.cn`；自建站点走通用注册表解析，API 与站点同源。
- 自建站点若使用不同路径前缀（不是 `space/`），需要再加一个前缀分支，或在来源里直接粘贴 API 地址（`<origin>/api/v1/download?slug=...` 会被当作直链）。
- 自建实例的下载接口若额外要求命名空间参数（例如 `space=`），当前请求只带 `slug`，需要按实际接口补参数。
- 前端文案同步：`skillSourceSectionHint` 改为「粘贴 SkillHub 链接，压缩包不超过 {size} MB。」，`skillSourcePlaceholder` 改为「请粘贴完整链接，如 http://77.33.121.31:8088/space/global/dev-expert」（en-US 同步；其它语言未改）。

**风险**：低（只放宽路径解析，下载仍走原有 SSRF 校验与大小限制）。

---

## ZS-25 用户可触达的内置文案去 WeKnora

**目标**：模型工具描述、审批卡片、错误提示与操作目录（运行时解析 swagger spec）里不再出现 WeKnora。自动化创建时出现的 `weknora` 即审批卡片的服务名。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/agent/tools/operations.go` | `operationApprovalService = "WeKnora"` → `"ZSource"`（审批卡片显示的服务名）；`find_operations` / `run_operation` 描述里的 WeKnora → ZSource |
| `internal/agent/tools/open_page.go`、`page_tools.go`、`confirmed_tool.go` | 工具描述与 provider 展示名 `WeKnora Cloud` → `ZSource Cloud`、拒绝确认提示改 ZSource |
| `config/prompt_templates/agent_system_prompt.yaml` | `.weknora/requirements.json` → `.zsource/requirements.json`（ZS-20 改名后的残留） |
| `internal/agent/tools/data_analysis*.go` | 临时文件前缀 `weknora-data-analysis-*` / `weknora-xls-*` → `zsource-*` |
| 向量库实现（milvus / tencentvectordb / weaviate） | 维度不匹配报错 `WeKnora embeddings collection…` → `ZSource …` |
| `internal/infrastructure/docparser/engines.go` | 云解析凭证缺失提示去掉品牌与「Settings → WeKnora Cloud」指引 |
| `internal/application/service/file/factory.go`、`resource_storage.go` | UI 配置的对象存储默认路径前缀 `weknora` / `weknora/` → `zsource` / `zsource/` |
| `internal/handler/*.go` | `@x-agent-hint` / `@Description` / `@Param`：`automation.go` 两条 hint 的「WeKnora assistant」、`skill_handler.go` 的「WeKnora Lite」、`sandbox_skill.go`/`skill_catalog.go` 的「host on WeKnora Lite」等改为 ZSource / 智源助手 / the desktop app |
| **`docs/docs.go`（生成物）** | 运行时 `operations/builtin.go` 读的是 `docs.SwaggerInfo.ReadDoc()`，因此同步替换 spec 里的 hint / description / summary（`WeKnora assistant`、`WeKnora page`、`WeKnora model type`、`the WeKnora host`、`WeKnora Lite`、`When WeKnora persisted`、`WeKnora user UUIDs`）；`$ref` 键名、`WeKnoraCloud` 枚举、`/weknoracloud/*` 路径、GitHub info 保持不变 |
| `internal/types/{session,assistant,automation,custom_agent,message,page_action,tenant}.go`、`internal/agent/{engine,observe}.go`、`internal/models/model.go`、`internal/sandbox/*` 等 | 生成 spec 的源注释同步，避免下次 `swag init` 回退；顺带把 `Default: /weknora/tenant/skills` 修正为 `/opt/zsource/tenant/skills` |
| `docs/docs.go` 的 `SwaggerInfo` | `Title` / `Description` 从 `WeKnora API` / `WeKnora 知识库管理系统 API 文档` 改为 `ZSource API` / `智源知识库管理系统 API 文档`（`cmd/server/main.go` 注解早已是智源，之前只是生成物没重跑） |

**有意保留（不可达或属契约）**

- 桌面端 / Lite 窗口文案、`internal/container/sandbox_host.go`；
- WeKnoraCloud provider 展示名/日志（入口已隐藏）；
- 出站 UA：`WeKnora-SkillInstaller`、`WeKnora-RSS/1.0`、`WeKnora/1.0`；
- 协议/契约：`X-WeKnora-Signature`、JWT `aud=weknora`、`WEKNORA_*` 环境变量、`urn:weknora:*`、Redis key、OpenSearch 索引名 `weknora`、`github_com_Tencent_WeKnora_*` 类型名；
- 模板 ID `weknora_assistant`、ClawHub 包 `@lyingbug/weknora`、CLI 连接配置名。

**风险**：低（纯文案与默认值；对象存储前缀只影响新写入的 key）。

---

## ZS-26 对话实体链接 scheme：`weknora://` → `zsource://`

**目标**：助手回复里引用知识库/文档/分块时使用的 durable URI 不再出现 `weknora://`（前端会把它渲染成实体 chip，原始文本也可能出现在代码块/复制内容里）。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/modelcontext/source_text.go` | `durableURIScheme` 改为 `zsource://`；`durableURIRE` 改为 `(?i)zsource://(kb\|doc\|chunk)/…`；`EncodeDurableURIs` 只识别新 scheme |
| `frontend/src/utils/weknoraEntityLinks.ts` | `URI_SCHEME` 改为 `zsource://`，`URI_EXACT_RE` / `URI_IN_TEXT_RE` 共用 |

**行为**

- 助手文本只输出 `zsource://kb|doc|chunk/<id>`，前端只识别新 scheme；
- 不做历史兼容：旧消息里的 `weknora://` 不再解析为实体 chip（本项目不留历史数据）；
- 未改：函数/类型名 `WeKnoraEntityKind`、`WEKNORA_ENTITY_LINK_CLASS`、localStorage 键（`weknora:*`）、注释与单测（按约定不维护）；
- `docs/docs.go` 的 spec 里没有 `weknora://` 示例，无需改。

**风险**：低（协议字符串，两端同时替换即可）。

---

## ZS-27 MCP 接入面板只保留 Streamable HTTP（ZEngine 配置）

**目标**：设置 → 集成 → MCP Server 的「客户端配置」只保留第一个「Streamable HTTP」，内容改成 ZEngine（配置文件名 zengine.json）的 remote 写法。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/integrations/McpServerIntegrationSettings.vue` | `connectSnippets` 只返回 `http` 一项；移除 VS Code / Claude Code / STDIO 的 import |
| `frontend/src/views/integrations/mcpServerIntegration.ts` | 新增 `buildZEngineClientSnippet()`，输出 `{"mcp":{"<name>":{"type":"remote","url":"…","enabled":true,"headers":{"Authorization":"Bearer …"}}}}`；`mcpServerKey()` 前缀 `weknora-` → `zsource-`（无 ASCII 名时的兜底同样改为 `zsource`）。原 `buildHttpClientSnippet` / `buildVsCodeClientSnippet` / `buildClaudeCodeCommand` / `buildStdioBridgeSnippet` 保留（不再被页面使用，单测仍引用） |
| `frontend/src/i18n/locales/{zh-CN,en-US}.ts` | `integrations.mcpserver.snippet.httpDesc` 改为「将以下 JSON 合并到 zengine.json 的 mcp 字段」；其余 `vscode*` / `claudeCode*` / `stdio*` 键保留但不再展示 |

**行为**

- 「客户端配置」只显示一个标签页「Streamable HTTP」，代码块为 ZEngine 的 `mcp` 配置（字段顺序 type / url / headers / enabled），复制可直接合并到 `zengine.json`；
- token 缺省时仍用 `<YOUR_TOKEN>` 占位；
- 客户端里的服务名变成 `zsource-<endpoint-slug>`；
- 其它接入方式（VS Code / Claude Code / STDIO）不再在界面出现，后端能力未改动。

**风险**：低（纯前端展示与文案）。

---

## ZS-28 修复实体链接不可点击；Compose 项目名固定为 zsource

**目标**：ZS-26 把 durable URI 改成 `zsource://` 后，助手回复里的知识库 / 文档引用在对话中显示为文字但点不开；另外沙箱容器在 Docker Desktop 里被归到 `weknora` 项目。

**根因**

1. `renderWeKnoraEntityLinks` 的提前返回守卫还写着 `/weknora:\/\//i`，而正则是 `zsource://`。守卫永远不通过，函数原样返回 HTML，于是 `<a href="zsource://doc/…">` 没被换成 `<span class="weknora-entity-link" data-entity-kind data-entity-id>`；随后 DOMPurify 的 `ALLOWED_URI_REGEXP`（`markdownDomPurify.ts`，不含 `zsource:`）把 href 剥掉，链接只剩文本 → 看得见、点不动。旧构建产物中也只有 `weknora:`（守卫）这一处旧字面量，`zsource:` 只有新 scheme，可对上。
2. `docker-compose.yml` 没有顶层 `name:`，Compose 项目名取当前目录名；在 `WeKnora/` 目录里 `docker compose build` 会把 `com.docker.compose.project=weknora` 打进沙箱镜像（实测 `jsnx/zsource-sandbox:main` 的镜像标签为 `{"com.docker.compose.project":"weknora","com.docker.compose.service":"sandbox","com.docker.compose.version":"2.27.0"}`）。应用创建会话沙箱容器时不传容器名（`ContainerCreateOptions` 无 `Name`），Docker 生成随机名（如 `quizzical_jones`），容器继承镜像标签，于是在桌面端显示为 `weknora` 项目。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/utils/weknoraEntityLinks.ts` | 守卫改为 `html.toLowerCase().includes(URI_SCHEME)`，与 `URI_IN_TEXT_RE` 共用同一个 scheme 常量，不再写死协议名 |
| `docker-compose.yml` | 顶层新增 `name: ${COMPOSE_PROJECT_NAME:-zsource}`，项目名不再随目录名变化 |

**行为与注意事项**

- 修好后，`zsource://kb|doc|chunk/<id>` 重新渲染为可点击 chip，点击走 `AgentStreamDisplay` 的 `openWeKnoraEntity`；前端需重建镜像（`docker compose build frontend`）。
- 沙箱容器上的 `weknora` 项目标签来自镜像，**重建沙箱镜像后才会消失**：`docker compose --profile full build sandbox`，并删掉已存在的旧沙箱容器让应用重建（`docker ps -a --filter label=com.zsource.sandbox.managed=true`）。
- 存量部署若卷名仍是 `weknora_*`（即旧项目名是 `weknora`），直接使用新文件会让 Compose 另建一套空卷。此时在 `.env` 里设 `COMPOSE_PROJECT_NAME=weknora` 保持原名，或先迁移数据；本机当前卷已是 `zsource_*`，改名无影响。
- 容器随机名是上游行为（创建时不指定名字，靠 `com.zsource.sandbox.managed` 等标签识别与回收），本次不改，避免与残留同名容器冲突导致沙箱创建失败。

**风险**：低（一处守卫 + 一处 Compose 元数据）；沙箱镜像与卷名相关的操作按上面的注意事项执行。


---

## ZS-29 app 镜像内二进制改名 ZSource

**目标**：`docker build` 出来的 app 镜像不再以 `./WeKnora` 作为 `Cmd`，容器内进程名统一为 `ZSource`。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `Makefile` | 新增 `PROD_BINARY_NAME=ZSource`；`build-prod` 改为 `-o $(PROD_BINARY_NAME)`；`clean` 一并删除该产物。`BINARY_NAME=WeKnora` 保留给 `build` / `run` / `build-lite` |
| `docker/Dockerfile.app` | `COPY --from=builder /app/ZSource .`；`CMD ["./ZSource"]` |
| `docker/config/supervisord.conf` | `[program:WeKnora]` → `[program:ZSource]`、`command=/app/ZSource`、日志名 `ZSource.log`（该文件当前没有被任何镜像引用，属同步修正，避免留下失效路径） |
| `.gitignore` | 新增 `ZSource`，避免构建产物被误提交 |

**行为**

- 镜像入口不变：`ENTRYPOINT ["./scripts/docker-entrypoint.sh"]` 用 `exec gosu appuser "$@"` 启动 `CMD`，脚本里没有硬编码二进制名，所以只改 `CMD` 与 `COPY` 即可；
- 二进制内通过 `os.Executable()` 取路径的地方（`internal/envfile`、`internal/logger`）只依赖所在目录，不依赖文件名；
- 健康检查是 `curl http://localhost:8080/health`，与二进制名无关；
- Lite 链路（`make build-lite`、`deploy/weknora-lite.service`、`release-lite.yml`、`scripts/package-lite.sh`）不改，产物仍是 `WeKnora-lite`；开发用 `make build` / `make run` 仍产出 `./WeKnora`。

**生效方式**：`docker compose build app && docker compose up -d app`。若外部脚本按容器内路径 `/app/WeKnora` 执行命令，或在 compose 里覆盖了 `command`，需同步改成 `/app/ZSource`。

**回退**：把 `docker/Dockerfile.app` 两处 `ZSource` 改回 `WeKnora`，并让 `build-prod` 用回 `$(BINARY_NAME)`。

**风险**：低（只影响镜像内文件名，未改接口、环境变量与进程对外标识）。

---

## ZS-30 模型请求的调用标识改为 ZSource

**目标**：模型网关（以及各厂商控制台）看到的调用方标识不再是 `weknora`。

**根因**：所有模型请求（chat / embedding / rerank / 音频等）统一经过 `internal/models/api/endpoint.go` 的 `Endpoint.newPost`，它在最后一步写死 `User-Agent: WeKnora`，网关按 UA 归类，所以全部显示成 weknora。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/models/api/endpoint.go:135` | `req.Header.Set("User-Agent", "WeKnora")` → `"ZSource"` |

**行为**

- 只有这一处生产代码设置模型请求 UA（`internal/models` 下其余客户端都复用该 `Endpoint`；`vlm/weknoracloud.go` 不设 UA，用 Go 默认值）；
- `User-Agent` 不在 `ApplyCustomHeaders` 的保留头清单里，但它在自定义头**之后**写入（`endpoint.go` 先应用自定义头，随后无条件设置 UA），会把模型配置里的同名自定义头覆盖掉，所以只能改代码；
- 未改 `X-Conversation-ID`（会话 UUID）与各厂商签名/鉴权头；`WEKNORA_*` 环境变量、服务名、`X-WeKnora-*` 协议头不变；
- `endpoint_test.go` / `session_headers_test.go` / `retry_test.go` 里仍断言旧 UA，按约定不维护单测，需要时可自行改成 `ZSource`。

**生效方式**：`docker compose build app && docker compose up -d app`。

**回退**：把 UA 字符串改回 `WeKnora`。

**风险**：低（只影响出站请求的 UA；若厂商 WAF 按 UA 放行需要同步加白名单）。

---

## ZS-31 用户名只允许小写字母和数字

**目标**：登录、注册（含邀请注册）、管理员建号三处表单的用户名只接受 `[a-z0-9]`，不再允许大写、下划线、中文等字符。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/auth/Login.vue` | 新增模块级 `USERNAME_PATTERN = /^[a-z0-9]+$/`；登录表单 `formRules.username` 增加 `pattern` 规则（原来只有长度校验）；注册表单 `registerRules.username` 的正则由 `^[a-zA-Z0-9_\u4e00-\u9fa5]+$` 换成同一常量 |
| `frontend/src/views/system/CreateUserDialog.vue` | 用户名规则增加同一条 `pattern`（管理员建号走的是另一套 `system.globalSettings.createUser.validation.*` 文案） |
| `frontend/src/i18n/locales/{zh-CN,en-US}.ts` | `auth.usernameInvalid` 改为「请输入正确研管账号」（en: `Enter a valid account`）；`auth.usernamePlaceholder` 与 `createUser.usernamePlaceholder` 补上格式说明；新增 `createUser.validation.usernameFormat` |

**行为**

- 前端在后端登录前就拦住非法字符，登录 / 注册页的用户名格式错误统一提示「请输入正确研管账号」（规则本身不写进提示，只说明账号不正确）；
- 管理员创建用户也受同一约束——后端 `Login` 会把输入 `ToLower` 后查 `GetUserByUsername`，而 `AdminCreateUser` 不改写大小写，所以放行大写会建出「无法登录」的账号；
- 长度规则未变：前端 2–20（登录/注册）、2–50（管理员建号），与后端一致。

**未改**

- 后端仍未校验字符集：直接调 `POST /api/v1/system/admin/users/create` 或注册接口仍可写入非 `[a-z0-9]` 的用户名（本项目前端是唯一入口，故未加）。若要强约束，需在 `Register` / `AdminCreateUser` / `Login` 三处补同样的正则；
- 已存在的用户名不回填、不迁移。

**生效方式**：`docker compose build frontend && docker compose up -d frontend`。

**回退**：删掉两处 `pattern` 规则、恢复原正则与文案。

**风险**：低。注意线上若有历史用户名含大写 / 下划线 / 中文，登录页会在提交前拦截，需要先用改名能力纠正。

---

## ZS-32 平台管理员修改用户用户名与手机号

**目标**：系统设置 → 用户管理里可以纠正已创建账号的用户名与手机号（此前只能创建 / 重置密码 / 停用，建号打错字无法修正）。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/application/repository/user.go` | 新增 `UpdateUserIdentity(ctx, id, username, email)`：只对 `username` / `email` / `updated_at` 做定向 `UPDATE`（不用全字段 `Save`，避免覆盖并发改过的 preferences / 密码哈希，也不触碰状态、角色、tenant）；`RowsAffected==0` 视为用户不存在（含软删） |
| `internal/types/interfaces/user.go` | `UserService` 增加 `AdminUpdateUserIdentity`；`UserRepository` 增加 `UpdateUserIdentity` |
| `internal/application/service/user.go` | 新增 `AdminUpdateUserIdentity` 与 `ErrInvalidUsername` / `ErrInvalidPhone`：空值保持原值；与当前值相同视为未改；只校验**发生变化**的字段——用户名 2-50 位 `^[a-z0-9]+$`（与 ZS-31 登录表单规则一致），手机号 11 位数字；唯一性先查重（排除自己），并发撞唯一键时用 `isUniqueViolation` 映射回 409 语义 |
| `internal/handler/system.go` | 新增 `UpdateSystemUser`（`POST /api/v1/system/admin/users/update`）：`{user_id, username?, email?}`，校验后调用服务，写 `system.user_identity_updated` 审计（含 `old_username/old_email` 与 `target_*`），返回 `{message, user}`；错误映射 400 / 404 / 409 / 500 |
| `internal/types/audit_log.go` | 新增审计动作 `AuditActionSystemUserIdentityUpdated = "system.user_identity_updated"` |
| `internal/router/routes_auth_tenant.go` | `adminRoutes` 增加 `POST /users/update`（继承 `SystemAdmin()` 组守卫） |
| `frontend/src/api/system/index.ts` | 新增 `updateSystemUserIdentity` 与请求类型 |
| `frontend/src/views/system/EditUserIdentityDialog.vue` | 新增行内弹窗（复用 `systemAdminDialog.less` 样式）：预填当前用户名与手机号；只提交发生变化的字段；只校验改动过的字段，未改动的历史用户名不触发格式规则；无改动时禁用「保存」 |
| `frontend/src/views/system/UserManagement.vue` | 操作列最前增加「编辑」按钮；新增 `editVisibleId` / `editBusy` 并纳入 `locked` 与其它弹窗/按钮的互斥禁列；操作列宽 170 → 240；保存成功后就地更新该行 `username` / `email` |
| `frontend/src/i18n/{auditActionRegistry,auditActionLocaleDefaults}.ts`、`locales/{zh-CN,en-US}.ts` | 新增 `editUser.*` 文案（zh/en）与审计动作 `system.user_identity_updated` 的展示文案 |

**行为**

- 只改用户名：下次登录用新用户名；当前已登录会话不受影响（认证中间件按 user id 回库查用户，不依赖用户名），无需吊销令牌；
- 只改手机号：注册 / 邀请 / 成员查找都是实时按 `users.email` 查询，立即生效；**发给旧手机号的待接受邀请会匹配不到而失效**（已确认可接受）；
- 允许管理员编辑自己（改完下次登录用新用户名）；停用状态的账号也可以编辑（只是改身份标识）；
- 唯一冲突返回 409（`user with this username already exists` / `user with this phone number already exists`）；
- 历史审计记录不回填旧用户名/新用户名，新审计同时记录新旧值。

**未改**

- 未做「删除账号」能力（评估过，待确认删除策略：是否允许删空间 Owner、删除后手机号是否可复用）；
- 未新增数据库迁移、未改表结构；`docs/docs.go` 的 swagger 未重新生成（接口带 `@Router` 注解，下次 `swag init` 会收录）；
- 其它语言的 locale 文件不维护（只保留 zh-CN / en-US）。

**生效方式**：`docker compose build app frontend && docker compose up -d app frontend`。

**回退**：删掉新增的路由 / handler / service / repo 方法、弹窗组件与文案键即可，不影响既有数据。

**风险**：低。并发下重复改名由唯一索引兜底并映射为 409；改名只影响下次登录的用户名输入。

---

## 上游同步记录（v0.9.1，2026-12-15）

合并 `main`（= `upstream/main` `e09481552`，`VERSION` 0.9.1）进 `dev-rebs`，保留 `dev-rebs` 上全部 ZS 定制。冲突 7 个文件，处理如下：

| 文件 | 冲突原因 | 处理方式 |
| --- | --- | --- |
| `frontend/src/i18n/locales/{zh-CN,en-US}.ts` | 上游把语言文件拆成 `locales/<locale>/<domain>.ts` + barrel（`zh-CN.ts` 只剩 `...common` 等汇总） | 取上游结构；用 `frontend/src/i18n/localeSerialize.ts` 把全部定制文案重放回对应域文件（zh：43 条改写 + 35 条新增；en：46 条改写 + 35 条新增），删掉我们已移除的 `agentStream.tools.searchWeKnoraDocs` / `readWeKnoraDoc`；再对全部域文件重放 ZS-01 品牌替换 |
| `frontend/src/views/system/UserManagement.vue` | 上游新增服务端搜索（`requestSeq` / `rowActionBlocked` / `hasPendingSearch`），我们新增「编辑」账号弹窗 | 保留上游搜索框架，把 `editVisibleId` / `editBusy` 并入 `locked` 与 `rowActionBlocked`；`fetchPage` 采用上游签名；「编辑」按钮与 `onIdentityUpdated` 保留 |
| `internal/application/service/model.go` | 上游重构 `UpdateModel`（内置模型编辑显式清空 `managed_by`），定制（ZS-14）要求保留 | 采用上游结构，按 ZS-14 保留 `model.ManagedBy = existingModel.ManagedBy`；`DeleteModel` 的 YAML 保护不变 |
| `docker-compose.yml` | 上游新增 `docreader-network`、`docreader-auth-init` 与 `docreader-auth` 卷 | 保留 `ZSource-network` + 上游 `docreader-network`（app 同时加入两条）；docreader / odl-hybrid 按上游只挂 `docreader-network`；`docreader-auth-init` 镜像改为 `jsnx/zsource-docreader`；容器名保持 `ZSource-*` |
| `config/prompt_templates/agent_system_prompt.yaml` | ZS-12 中文化，上游给数据分析师模板新增两条规则 | 保留中文译文，补译上游新增的统计/核对条目 |
| `docs/docs.go` + `docs/swagger.json` | 上游把内嵌模板改为 `//go:embed swagger.json` | 取上游 `docs.go` 结构；把原 `docs.go` 的 25 处定制替换同步到 `docs/swagger.json`，`defaultTitle/defaultDescription` 同步为 `ZSource API` / `智源知识库管理系统 API 文档` |

其它说明：

- `userList.searchPlaceholder` 上游已改为服务端筛选、去掉了「（当前页）」，定制值同步为「按用户名或手机号筛选」/ `Filter by username or phone`；
- `docs/customization/tools/rebrand-i18n.mjs` 改为支持拆分后的目录结构（`locales/zh-CN/*.ts`、`locales/en-US/*.ts`），不再只认单文件；
- 语义合并点：上游 `ListUsers` 新增 `q` 参数（按用户名/邮箱搜索），与前端定制搜索框架共存；`api/system/index.ts` 同时保留 `q` 与 `updateSystemUserIdentity`；
- 校验：语言文件重放后 `rebrand-i18n.mjs --check` 通过（zh/en 各 8012 键、无可见 `WeKnora` 残留）；全部变更 Go 文件 `gofmt -e` 无语法错误；`docker compose config -q` 通过；`docker compose build frontend`（vite build）通过；
- 上游新增的 `console.error('[WeKnora] ...')` 日志前缀已按 ZS-33 统一为 `[ZSource]`；后端仍有少量 `"WeKnora"` 字符串字面量（`internal/mcp/client.go`、`oauth_manager.go` 客户端名，`im/feishu` 卡片标题，`web_search/keenable.go` 站点标题，`browserskill/authorization.go` 设备 `service_name`），未在本次处理，如需一并去品牌再单独评估（涉及外部 MCP OAuth 重新注册）。

---

## ZS-33 修复审批卡片内置操作判断；前端日志前缀去品牌

**目标**：ZS-25 把后端 `operationApprovalService` 改为 `"ZSource"`，但前端审批卡片仍按 `'WeKnora'` 判断，导致内置操作（`run_operation`）在审批卡片里失去「操作」样式；同时把合并带入的 `[WeKnora]` 控制台日志前缀统一为 `[ZSource]`。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `frontend/src/views/chat/components/ToolApprovalCard.vue:186` | `props.serviceName === 'WeKnora'` → `'ZSource'`（对齐 `internal/agent/tools/operations.go:29` 的 `operationApprovalService`） |
| `frontend/src/composables/preferenceStorage.ts`、`useEmbedBridge.ts`、`frontend/src/embed-main.ts`、`i18n/embed.ts`、`i18n/index.ts`、`main.ts`、`views/auth/Login.vue`、`views/settings/GeneralSettings.vue` | `[WeKnora]` → `[ZSource]`（仅 `console.warn` / `console.error` 前缀） |

**回退**：两处都是字符串字面量，改回即可。

**风险**：低（不影响逻辑分支与接口）。

---

## ZS-34 主库切换 MySQL 8.0 / GoldenDB 6.1，向量库切换 Milvus

**目标**：行内主库要求为 GoldenDB 6.1（集中式、MySQL 8.0.2x 兼容，默认 `utf8mb4_bin` / `lower_case_table_names=1`；本地用 `mysql:8.0` 模拟），向量库统一为 Milvus；Postgres/pgvector 不再作为主库与向量库。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `go.mod` / `go.sum` | 新增 `gorm.io/driver/mysql` |
| `internal/database/dialect/dialect.go`、`internal/database/dialect.go` | 新增 `MySQL` / `IsMySQL` 方言判断；`InsertDoNothingClauses`（MySQL 用 `INSERT IGNORE` 统一 `DoNothing` 的 `RowsAffected` 语义） |
| `internal/database/dsn.go` | `BuildMySQLGORMDSN` / `BuildMySQLMigrateURL`（`utf8mb4_bin`、`loc=UTC`、`clientFoundRows=true`、会话 `time_zone='+00:00'`/`autocommit=1`、迁移 `multiStatements=true`、`DatabaseName` 供迁移锁名） |
| `internal/database/migration.go`、`migrations/embed.go` | golang-migrate MySQL 驱动、`mysqlmigrate.Config{DatabaseName}`（避免 `GET_LOCK('')` 报 3057）、`GetMigrationVersion` 分支、`MySQLFS` |
| `internal/container/container.go` | `DB_DRIVER=mysql` 分支（GORM MySQL、迁移 DSN、连接池）、dialector 断言放开、`resolveStorageProviderPending` MySQL JSON 取值 |
| `migrations/mysql/000000_init.{up,down}.sql` | 由 PG `versioned` 最终 schema 转换的 MySQL 基线（87 表、索引、24 外键、CHECK；无 embeddings/向量列）；含初始数据与序列起点：`model_catalog_configs` 种子行（000111）、`tenants.id` AUTO_INCREMENT=10000（000000）、`chunks.seq_id`=100000000 / `knowledge_tags.seq_id`=10000000（000010） |
| `migrations/mysql/` | 仅 `000000_init.{up,down}.sql` 一个基线版本，不创建任何触发器；`chunk_images` 投影由 `internal/application/repository/chunk_images_projection.go` 在 chunks 写事务内维护（仅 MySQL 生效），`mcp_services.updated_at` 由 `mcpServiceRepository.Update` 显式写入；`wiki_source_attempt_fence` 未移植 |
| `scripts/mysql/gen_mysql_baseline.py` | PG schema dump → MySQL 基线转换脚本（部分唯一索引→函数唯一索引、超长键前缀、GIN/pg_trgm/表达式索引跳过并告警） |
| `internal/application/repository/sql_dialect.go` | JSON 取值、大小写不敏感 LIKE、逻辑随机排序方言辅助 |
| `internal/application/repository/*`（20+ 文件） | `chunk.go`、`chunk_image_edit.go`、`chunk_images_projection.go`（MySQL 无触发器，应用层维护 `chunk_images` 投影）、`knowledge.go`、`model_usage.go`、`organization.go`、`session.go`、`user.go`、`mcp_metadata.go`、`wiki_recovery.go`、`wiki_page.go`、`wiki_page_links.go`、`image_source_order.go`、`chunk_image_assets.go`、`temporary_document.go`、`task_queue.go`、`knowledge_span_repo.go`、`mcp_tool_approval_repository.go`、`system_setting.go`、`attachment_descriptions.go`、`knowledge_publication.go`、`sandbox_allocation.go`、`message_suggestion.go`、`tag.go`、`wiki_ingest_progress.go` 等：ILIKE→LOWER LIKE、JSON 函数/操作符、`RETURNING`、`TRUNC`、`CAST AS TEXT/INTEGER/BIGINT`、保留字 `key`、upsert `excluded.`→`VALUES()`、条件 upsert `IF(VALUES(...))`、`DoNothing`→`InsertDoNothingClauses`、行锁/领取 SQL、`RemoveInLink` 保序读改写等 |
| `internal/application/service/document_progress.go`、`storagebackend.go`、`vectorstore.go`、`automation_scheduler.go` | 行锁与 SQL 兼容分支；`DoNothing` 插入语义对齐 |
| `migrations/mysql/README.md` | 基线生成方式、无触发器设计（应用层维护投影）、限制、本地验证记录与 GoldenDB 6.1 实测结果 |
| `.gitattributes` | `go.mod`/`go.sum` 固定 LF（避免 Windows 下镜像构建许可证校验失败） |

**验证（本地 `mysql:8.0` 模拟 GoldenDB 默认 + `milvus:v2.6.11`）**

- 空库应用自动迁移通过（000000 基线、无触发器）；应用 healthy；种子行 `model_catalog_configs` 存在、自增起点 10000/100000000/10000000 生效，首个注册租户 ID=10000 与 PG 一致，启动无 `model_catalog` record not found；与全新 PG 逐项核对表/列/可空性/主键/唯一性/外键/CHECK/种子/序列一致（仅主动移除向量列、跳过 11 个性能索引与 wiki fence 触发器）；
- 注册/登录、知识库创建、模型/向量库列表（显示 `__env_milvus__`）、系统信息、系统设置读写均正常；
- Wiki 创建/列表/详情/搜索/统计/lint/graph/index/rebuild-links、图库接口（默认排序与按 page 排序）均 200；
- 文件上传 → 任务入队/执行/失败回写正常（未配置 embedding 模型，解析停在 `failed: model ID cannot be empty`，配好模型后需再回归分块→Milvus 写入→检索链路）。
- GoldenDB 6.1 实测（`zntmh_agent SP10` / `zntmh_db SP9`）：表达式默认值、函数式唯一索引、CHECK、外键、JSON 函数/`JSON_TABLE`/`JSON_OVERLAPS`、窗口函数、`FOR SHARE`/`FOR UPDATE SKIP LOCKED`、`GET_LOCK`、`DATETIME(6)` 微秒、`utf8mb4_bin` 均通过；差异与约束（`RowsAffected` 匹配行语义、`FOR UPDATE` 不得紧跟派生表、`GET_LOCK('')` 报错、`ADD CONSTRAINT FOREIGN KEY` 不校验存量孤儿行、避免 `TIMESTAMP`、`innodb_lock_wait_timeout=8s`、权限限制等）详见 `migrations/mysql/README.md`。GoldenDB 不支持触发器（1419），已改为应用层维护投影（2026-12-21）。

**二/三轮静态检查与 GoldenDB 实测修复（MySQL 方言加固）**

- **DSN**：GORM 与迁移 DSN 下发会话 `time_zone='+00:00'`/`autocommit=1`，并开启 `clientFoundRows=true`（与 GoldenDB/PG 匹配行语义一致）；迁移驱动传 `DatabaseName` 生成非空锁名，修复 GoldenDB `GET_LOCK('')` 报 3057；
- **LIKE ESCAPE**：`chunk_image_assets.go`、`document_progress.go` 的 MySQL 分支改为 `ESCAPE ?` 绑定反斜杠参数，不依赖 `NO_BACKSLASH_ESCAPES` 关闭；MySQL 分支的 LIKE 均为 `ESCAPE ?`（PG/SQLite 分支保持原样）；
- **条件 upsert / DoNothing**：`mcp_metadata.go` 在 MySQL 用 `IF(VALUES(synced_at) >= mcp_metadata.synced_at, VALUES(col), col)` 代替被忽略的 `OnConflict.Where`；需要区分插入/冲突的 3 处（`message_suggestion.go`、`sandbox_allocation.go`、`automation_scheduler.go`）改用 `dialect.InsertDoNothingClauses`（MySQL `INSERT IGNORE`）；
- **DeleteFolder**：MySQL 分支用带 `LIMIT 1` 的派生表（强制物化、阻止 `derived_merge`、谓词下推）规避 1093；
- **非主键自增 SeqID**：`chunk.go` 的 `CreateChunks`、`tag.go` 的 `Create` 插入后按主键回读 `seq_id`；
- **StartImage**：`knowledge_publication.go` 增加 MySQL 事务分支（UPDATE 后回读 `claim_epoch/fail_count`）替代 `RETURNING`；
- **解析锁**：`knowledge_span_repo.go` 的 `lockParseAttempt` MySQL 分支改为 `SELECT id FROM knowledges ... FOR UPDATE` 并校验命中，行缺失时失败闭合；语义上与 PG 咨询锁的差异（锁住 `knowledges` 主键行会同时阻塞普通更新/删除；PG 共享 `wiki_source_attempt_fence` 触发器未移植，非加锁 span 写入不受栅栏保护）仍受限于当前实现；
- **反链顺序**：`wiki_page_links.go` 的 MySQL `RemoveInLink` 改为事务内 `SELECT ... FOR UPDATE` 后按原顺序过滤 `in_links` 再写回，避免 `JSON_ARRAYAGG` 不保序；
- **其余**：`task_queue.go` 注释标注 MySQL/GoldenDB 中 `FROM (派生表) ... FOR UPDATE` 会静默丢锁（当前 `WHERE id IN (SELECT ... FOR UPDATE SKIP LOCKED)` 形态经实测正确）；
- `.gitattributes`：`go.mod`/`go.sum` 固定 LF，避免 Windows 下 Docker 构建许可证校验失败。

**限制 / 回退**

- MySQL/GoldenDB 迁移不依赖触发器（GoldenDB 不支持 `CREATE TRIGGER`）：`chunk_images` 投影由仓储层在 chunks 写事务内维护（`chunk_images_projection.go`，仅 MySQL 生效，PG/SQLite 保留触发器），`mcp_services.updated_at` 由 `mcpServiceRepository.Update` 显式写入；**禁止绕过应用直接写 `chunks`/`mcp_services`**，否则投影漂移；
- 部分唯一索引语义用函数唯一索引保留，少数超长唯一键使用 191 前缀；GIN/pg_trgm/表达式索引跳过（仅性能影响）；
- 上游每次新增 `migrations/versioned` 迁移或 PG 专有 SQL 时需同步回 MySQL（基线用脚本重新生成，方言分支手工补），详见 `migrations/mysql/README.md` 与 `upstream-sync.md`；上游若新增写 `chunks` 的路径，需同步调用 `chunkImagesReplace/Patch/Delete` helper；
- 已在 GoldenDB 6.1（`zntmh_agent SP10` / `zntmh_db SP9`）完成方言与 DDL 能力实测；完整迁移与应用全流程冒烟仍待在该环境执行；完整测试矩阵与注意事项见 `migrations/mysql/README.md`；
- 本地 `.env` 切换不入库（PG 配置备份在 `.env.pg-backup`），回退：恢复 `.env` 后 `docker compose up -d app`。
- **MySQL 回退注意**：触发器已从 MySQL 迁移中移除，投影只由应用层维护；若回退到仍依赖触发器的旧版二进制，`chunk_images` 将不再自动更新，需手动重建触发器或接受投影漂移（`mcp_services.updated_at` 旧版已显式写入，不受影响）。

---

## ZS-35 MCP 支持上传本地常见文档

**目标**：MCP 端点原先只有 `add_document`，只能传 Markdown 文本或由服务端抓取 URL，无法把本地 PDF、DOCX、XLSX、PPTX、TXT 等文件交给知识库。新增两段式本地上传：工具签发一次性上传地址与令牌，客户端用 HTTP `PUT` 发送文件字节，服务端在一次请求内完成入库并异步入队解析（两步完成，无需再调用 `add_document`）。

**改动位置**

| 文件 | 改法 |
| --- | --- |
| `internal/mcpserver/upload.go`（新增） | `prepare_document_upload` 工具与处理器：校验知识库范围/写权限、扩展名与 `size_bytes`，生成 32 字节随机 `upload_id` / `upload_token`，会话存 Redis（只保存令牌 SHA-256、TTL 15 分钟），返回 `upload_url`、`upload_token`、`max_bytes`、`expires_at`、`instructions` 等；`UploadHandler`：校验一次性令牌（Redis Lua 原子比对并消费，错令牌不消耗会话；无 Redis 时回退进程内存储），加载端点/租户后调用 `ApplyMCPEndpointSession`，再校验工具开关、限流、知识库范围与写权限；`readUploadFile` 同时支持原始二进制 body 与 `multipart/form-data` 的 `file` 字段，流式写入临时文件（`MaxBytesReader` + `multipart.ReadForm`）避免大文件整份进内存；入库前失败（413/空文件/畸形 body/权限变化）通过 `restoreUploadSession` 放回会话；最终复用 `CreateKnowledgeFromFile`，重复文件返回 409；`file_name` 可带相对目录路径，保留知识库文件夹层级 |
| `internal/mcpserver/server.go` | `Server` 增加 `redisClient` 与进程内会话表；注册 `prepare_document_upload` 工具；`WithHTTPContextFunc(withHTTPRequestOrigin)` 记录请求来源用于拼接 `upload_url`（优先 `APP_EXTERNAL_URL`，其次 `X-Forwarded-Proto/Host/Prefix`）；更新 `serverInstructions` 说明本地上传流程 |
| `internal/mcpserver/tools_ingest.go` | `add_document` 描述补充「本地文件改用 `prepare_document_upload`」，`url` 参数说明支持网页或文件 URL |
| `internal/types/mcp_endpoint_tools.go` | 新增 `MCPEndpointToolPrepareDocumentUpload = "prepare_document_upload"`，归入 ingest 组、`Destructive: true`（默认不勾选，已有端点需管理员手动开启） |
| `internal/middleware/mcp_endpoint_auth.go` | 从 `MCPEndpointAuth` 抽出并导出 `ApplyMCPEndpointSession(c, ep, tenant)`，上传路由与普通 MCP 调用共用同一套端点会话上下文（租户、合成用户、principal、`TenantAPIKeyScope`） |
| `internal/router/routes_mcp_endpoint.go` | 新增 `PUT /mcp/:endpoint_id/uploads/:upload_id`，**不挂** `MCPEndpointAuth`，由一次性上传令牌鉴权 |
| `internal/mcpserver/upload_test.go`（新增）、`internal/mcpserver/tools_annotations_test.go` | 覆盖 prepare 返回一次性地址、原始 body/multipart 入库、超大 body 保留会话、缺令牌/错令牌不消耗、令牌绑定会话、跨端点拒绝、端点禁用、工具未开启、重复文件 409、服务错误透传；工具注解测试加入 `prepare_document_upload` |
| `frontend/src/i18n/locales/{en-US,zh-CN}/datasource.ts` | 新增 `prepare_document_upload` / `prepare_document_uploadDesc`，更新 `add_documentDesc` |
|`zsource-docs/03-features/08-mcp.md` | 写入工具表、本地上传流程与 curl 示例、令牌与限额说明、实现说明 |

**行为与注意事项**

- 上传令牌是一次性的、只对签发它的 `upload_id` 有效，并绑定端点、租户、知识库与文件名；令牌错误不会消耗会话，导入前失败会恢复会话，可重试同一个上传地址。
- 上传地址前缀与 MCP 端点一致（`/mcp/<endpoint_id>/uploads/<upload_id>`），客户端无需接触 MCP 端点配置里的 Bearer token，也无需另配 API Key；反向代理需原样转发 `/mcp/` 路径（现有代理已包含）。
- `prepare_document_upload` 调用与每次 `PUT` 都计入端点每分钟限流；文件大小受 `MAX_FILE_SIZE_MB`（默认 50MB）、支持类型、知识库范围与存储配额约束。
- 上传完成后返回新建文档摘要，解析与索引异步执行；同一知识库内重复文件返回 409 并附带已存在文档。

**风险 / 限制**

- 未配置 Redis 时会话保存在单实例内存中，多副本部署时 `PUT` 必须落到签发会话的实例；生产环境应保证 Redis 可用。
- 上传路由不经过 `MCPEndpointAuth`，安全性依赖一次性令牌（256 位随机、只存哈希、15 分钟过期、原子消费）与处理器内对端点启用状态、租户状态、工具开关和限流的再次校验。
- 不涉及数据库表结构或迁移变更。

**回退**：删除 `upload.go` / 路由注册 / 工具注册与 `mcp_endpoint_tools.go` 中的工具定义，前端与文档同步移除 `prepare_document_upload` 文案即可；`ApplyMCPEndpointSession` 可保留（纯重构，无行为变化）。
