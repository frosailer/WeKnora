# 数据源导入（Data Source）

数据源将外部平台的内容持续同步到知识库。连接建立后，可按计划获取新增与修改；来源删除的内容按同步配置处理。

数据源在知识库中配置。打开目标知识库的编辑设置，进入「数据源」页签，新建连接并填写凭据，然后选择同步范围与周期。首次同步获取完整内容，后续同步根据连接器能力增量更新。

连接器读取外部内容，调度器触发同步，服务层完成变更比较和知识入库。

## 建立连接并同步

1. 以空间管理员身份打开目标知识库的「数据源」设置。
2. 选择连接器，填写凭据并测试连接，确认能够列出所需资源。
3. 选择同步范围与周期，保存后发起首次同步。
4. 查看同步状态与日志，确认新增、更新、跳过和失败内容符合预期。

凭据更新需要提交完整配置，系统会在线验证。暂停数据源可停止后续计划同步；恢复后重新注册调度。

`sync_schedule` 使用包含秒的六段 cron，例如 `0 0 */6 * * *` 表示每六小时触发；空字符串表示仅手动同步。创建、编辑及恢复数据源时会校验表达式，无效值返回 HTTP 400，不改变已保存配置或已有定时任务。历史数据源若保存了无效表达式，需先修改为合法表达式或清空，再恢复同步。

## 选择连接器

| 连接器 | 类型标识 | 同步对象 |
| --- | --- | --- |
| 飞书 / Lark 知识库 | `feishu` / `lark` | Wiki 空间与节点 |
| Notion | `notion` | 页面与数据库 |
| Confluence | `confluence` | Server / Data Center 或 Cloud 空间中的页面 |
| 语雀 | `yuque` | 知识库文档 |
| 钉钉文档 | `dingtalk` | 知识库、文件夹与在线文档 |
| 腾讯 IMA | `ima` | 知识库中的文件与笔记 |
| GitLab | `gitlab` | 仓库指定分支/标签下的目录 |
| Seafile | `seafile` | 资料库中的目录与文件 |
| RSS / Atom | `rss` | 订阅源文章 |

各连接器支持的格式、认证与删除检测见参考部分。

## 检查变更与失败

首次同步获取选定范围的内容，后续按连接器游标和修改信息更新。删除检测受连接器与同步配置约束；RSS 的自然淘汰不作为源文档删除。同步失败时先查看日志中的凭据、资源可见性或解析错误，再测试连接并重试。

## 连接器与接口参考

### 连接器实现详解

#### GitLab（`connector/gitlab/`）

在数据源中选 GitLab，填写 credentials.base_url 与 access_token，然后选择项目、分支或标签及目录。Token 必须能读取所选项目的仓库；私有项目的可见性由 GitLab 凭据决定。

`config.settings.projects` 为非空数组，每项包含字符串 project_id、可选 ref 和 paths。ref 留空使用默认分支；paths 留空选整个仓库，目录使用相对路径与正斜杠。先验证凭据并浏览资源，再保存定时同步。

流式同步支持恢复检查点；增量通过仓库提交差异更新文件，源端删除按 sync_deletions 处理。选择的仓库文件仍经过智源文件类型、大小与解析引擎校验，并非所有代码或二进制文件都可直接入库。不同路径下内容完全相同的文件（如各子目录的 README 模板）会作为独立知识保留，重复判定只在同一数据源、同一文件路径内生效。

```json
{"credentials":{"base_url":"https://gitlab.example.com","access_token":"<token>"},"settings":{"projects":[{"project_id":"123","ref":"main","paths":["docs"]}]}}
```

#### 钉钉文档（`connector/dingtalk/`）

- **认证**：企业内部应用 Client ID、Client Secret 和有目标知识库访问权限的操作人 Union ID；开通 `Wiki.Workspace.Read`、`Wiki.Node.Read`、`Storage.File.Read` 后发布应用。
- **范围**：选择知识库、文件夹或单篇 `ALIDOC/adoc` 在线文档，通过公开 Wiki / Blocks API 转为 Markdown。当前不导入钉钉表格，也不依赖异步导出回调。
- **上传文件（默认关闭）**：`Settings.include_uploaded_files`（默认 `false`）开启后，所选范围内钉盘中的普通上传附件（`FILE/DOCUMENT` 的 `docx` / `pptx` / `xlsx` / `pdf`）会被下载并交给智源自带解析器入库，文件名保留原扩展名、按扩展名选择解析器；单个文件上限 64 MiB，超出上限记录为文件失败并提示压缩或拆分，本轮不重复下载（重签名只会拿到同样的字节）。即使本轮待处理文件全部超限，也记为部分成功并保留后续定时同步；失败文件不推进成功版本游标，压缩或拆分后可在后续同步恢复。下载失败（401/403/404 等）会重新申请签名后重试，最多 3 次。
- **开关的默认值与成本**：`include_uploaded_files` 未设置或非法值一律按 `false` 处理，因此**存量数据源升级后的下一次同步（含增量同步）行为不变**，不会突然开始下载和向量化附件。打开后，这些文件的正文会进入知识库，占用存储并产生 embedding 成本；不需要时请保持关闭。关闭时连接校验、资源列表和同步都会跳过上传附件，同步日志给出的原因是 `include_uploaded_files` 未启用，而不是类型不支持。
- **开关的作用点**：测试连接（校验）、资源选择列表、全量同步与增量同步共用同一个判据，一处关闭即处处一致。
- **保留目录结构**：开启 `settings.preserve_folder_structure` 后，以工作区名为根目录保留来源层级。默认关闭，不改变已有数据源的导入路径；同一文档不因选择整个工作区、子目录或单篇文档而产生不同路径。
- **更新已有目录**：开启后仅新读取的文档使用新结构。需要整理全部已导入内容时，手动执行一次全量同步。开启期间，来源目录由连接器管理，手动调整的本地目录可能在后续同步时被覆盖。
- **目录与文件范围分别设置**：目录开关只影响入库路径；`include_uploaded_files` 决定是否导入上传到钉盘的 Office/PDF 等文件。在线文档不受后者影响。目录深度和长度仍遵循知识库路径限制。
- **同步**：按文档 `modifiedTimestamp`（毫秒）增量读取，缺失时回退 `modifiedTime`；合并重叠选择。全量同步也会对照上次游标对账删除，避免 `sync_mode=full` 漏删。目录遍历不完整时暂缓删除。
- **正文**：公开 Blocks API 只返回文档根下的一级块；高亮块等容器若响应里带有 `children` 会继续渲染，否则在元数据中标记 `nested_blocks_unavailable`，避免把残缺正文当成完整成功。
- **校验**：测试连接会列出知识库、探测根节点列表，并在根下存在在线文档时试读 Blocks；对已开启摄取的上传文件只解析存储位置并申请下载 URL，不下载正文，以便尽早发现缺少 `Wiki.Node.Read` / `Storage.File.Read`，同时让校验对多兆字节文件保持廉价。
- **失败与恢复**：资源失效不阻断其他范围；失败范围和正文失败文档保留旧版本以便重试。任一范围无法完整扫描时暂缓删除，并保留待核对记录。失效的单独选择需要检查权限或重新选择。
- **删除开关**：开启同步删除才移除确认在源端删除的本地知识；不可访问的资源不会直接视为已删除。

### 数据源生命周期与 REST API

路由注册在 `internal/router/routes_infra.go` 的 `RegisterDataSourceRoutes`（列表、详情、同步日志为 Viewer+，其余操作 Admin+；API Key 需 `manage_datasources` 或 full-access）：

| 方法与路径 | 权限 | 说明 |
| --- | --- | --- |
| `GET /api/v1/datasource/types` | Viewer | 可用连接器元数据列表（`ListAvailableConnectors`，按 Priority 排序） |
| `POST /api/v1/datasource/validate-credentials` | Admin | 用裸凭据测试连通性（不落库），供创建向导的"测试连接"按钮 |
| `POST /api/v1/datasource` | Admin | 创建数据源（校验 KB 归属租户 → 校验连接器类型 → 在线 Validate → 落库 → 注册 cron） |
| `GET /api/v1/datasource?kb_id=` | Viewer | 按知识库列出数据源（附带最近一次 SyncLog） |
| `GET /api/v1/datasource/:id` | Viewer | 详情 |
| `PUT /api/v1/datasource/:id` | Admin | 更新（凭据字段被忽略；配置实际变化且已有凭据时才触发在线校验；同步更新 cron） |
| `DELETE /api/v1/datasource/:id` | Admin | 软删除 + 移除 cron + 取消 pending/running 的 SyncLog |
| `DELETE /api/v1/datasource/:id/credentials/:field` | Admin | 清空凭据（field 只接受 `credentials`） |
| `POST /api/v1/datasource/:id/validate` | Admin | 对已存数据源做连接测试；失败置 `status=error`，成功清除 error 状态 |
| `GET /api/v1/datasource/:id/resources?parent_id=` | Admin | 列出外部系统可选资源（parent_id 支持懒加载展开） |
| `POST /api/v1/datasource/:id/resource-ancestors` | Admin | 解析选中资源的祖先链（编辑时回显深层勾选） |
| `POST /api/v1/datasource/:id/sync` | Admin | 手动触发同步（创建 SyncLog + 入队 Asynq 任务） |
| `POST /api/v1/datasource/:id/pause` / `resume` | Admin | 暂停/恢复（同时移除/重挂 cron） |
| `GET /api/v1/datasource/:id/logs`、`GET /api/v1/datasource/logs/:log_id` | Viewer | 同步历史 |

所有 `:id` 路径都先经 `getOwnedDataSource` → `getOwnedKnowledgeBase` 做**租户隔离**校验（数据源归属的 KB 必须属于当前租户，且通过 API Key 的 KB 授权检查）。

生命周期状态流转：

```mermaid
flowchart LR
    A["创建<br/>POST /datasource"] --> B["授权<br/>PUT /:id/credentials<br/>(AES-256-GCM 加密落库 + 在线 Validate)"]
    B --> C["选择资源<br/>GET /:id/resources<br/>(ResourceIDs 写入 Config)"]
    C --> D["active<br/>(cron 调度 / 手动同步)"]
    D -- "同步失败" --> E["error"]
    E -- "validate 通过 / 同步成功" --> D
    D -- "POST /:id/pause" --> F["paused"]
    F -- "POST /:id/resume" --> D
    F -- "手动同步仍允许" --> D
    D -- "DELETE /:id" --> G["软删除<br/>(移除 cron + 取消未完成 SyncLog)"]
```

