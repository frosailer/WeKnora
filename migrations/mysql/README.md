# migrations/mysql —— MySQL 8.0 / GoldenDB 6.1 迁移集

MySQL/GoldenDB 6.1（集中式，MySQL 8.0.2x 兼容）支持已在本地 `mysql:8.0 + milvus` 上跑通核心流程；
使用前请阅读文末「限制与注意事项」。

## 文件说明

| 文件 | 内容 |
| --- | --- |
| `000000_init.up.sql` / `.down.sql` | 由 `migrations/versioned` 最终 schema 转换而来的完整基线（87 张表、索引、外键、CHECK），并包含迁移建立的**初始数据与序列起点**：`model_catalog_configs` 种子行（migration 000111：`id=1, version=0, overlay={"providers":{}}, history=[]`）、`tenants.id` AUTO_INCREMENT=10000（000000 `RESTART WITH 10000`）、`chunks.seq_id`=100000000 与 `knowledge_tags.seq_id`=10000000（000010 `START WITH`）；**不包含** pgvector/ParadeDB 的 `embeddings` 表与列（向量检索走 Milvus 等外部引擎） |

MySQL/GoldenDB 迁移集只有基线这一个版本，**不创建任何触发器**（GoldenDB 开启 binlog 且 `log_bin_trust_function_creators=0` 时 `CREATE TRIGGER` 报 1419）：`chunk_images` 投影与 `mcp_services.updated_at` 改由应用层在写事务内维护（见 `internal/application/repository/chunk_images_projection.go` 与 `mcpServiceRepository.Update`）。PG 的 `wiki_source_attempt_fence` 同样未移植（MySQL 无事务级咨询锁，代码对非 PG 走与 SQLite 相同的跳过路径）。

## 生成方式（上游合并后重新生成）

基线由脚本从 PostgreSQL 迁移的最终 schema 转换得到：

```bash
# 1. 在 PG（app.skip_embedding=true）依次执行 migrations/versioned/*.up.sql
# 2. 导出最终 schema
pg_dump -U postgres -d <db> --schema-only --no-owner --no-privileges > pg_schema.sql
# 3. 转换（脚本同时写入种子数据与自增起点，见 AUTO_INCREMENT_STARTS / SEED_SQL）
python3 scripts/mysql/gen_mysql_baseline.py pg_schema.sql \
    migrations/mysql/000000_init.up.sql migrations/mysql/000000_init.down.sql
```

转换规则见脚本头部注释。注意：

- 排序规则固定 `utf8mb4_bin`（与 GoldenDB 6.1 默认一致，大小写敏感），时间列 `DATETIME(6)` 以 UTC 存取（连接串设置 `loc=UTC` 与会话 `time_zone='+00:00'`）；
- 部分唯一索引（`WHERE` 谓词）转为函数唯一索引 `UNIQUE KEY ((IF(pred, col, NULL)), ...)`；部分非唯一索引退化为普通索引；
- GIN / pg_trgm / 表达式索引被跳过（不影响功能，仅影响性能）；超长唯一键对长文本列使用 191 前缀（见脚本 `KEY_PREFIX_OVERRIDES` 与自动适配告警）；
- 如需重新生成后比对，请在本地 `mysql:8.0` 容器（`--collation-server=utf8mb4_bin --lower-case-table-names=1`）导入验证；迁移不建触发器，无需 `log-bin-trust-function-creators`。

## 与 PostgreSQL 迁移的一致性核对

对全新 PG（执行完 `migrations/versioned/*.up.sql`）与全新 MySQL（执行 `000000_init`）逐项对比：

| 项 | 结果 |
| --- | --- |
| 表 | 87 / 87 一致（MySQL 另有 golang-migrate 的 `schema_migrations`） |
| 列 | 无缺失、无多余；PG 多出且仅多出 `memory_item_embeddings.embedding`（pgvector `halfvec`，按设计移除，`memory_vector.go` 自动走非 PG 回退）；可空性 0 差异 |
| 主键 / 唯一性 | 87 个主键全部存在；唯一约束/唯一索引语义一致（部分唯一索引用函数唯一索引 `IF(pred, col, NULL)` 保留） |
| 外键 / CHECK | 24 个外键、4 个 CHECK 全部存在 |
| 索引 | 仅缺少 9 个 GIN（含 pg_trgm/JSONB containment）与 2 个表达式索引（`idx_knowledges_kb_metadata_external_id`、`idx_sessions_unconsumed_fork`），均为性能索引，已在生成脚本输出告警 |
| 初始数据（种子） | 全新 PG 迁移后唯一有数据的业务表为 `model_catalog_configs`（1 行），MySQL 基线已同步种子行；其余数据迁移（000001/000006/000043/000065/000090 等）均为存量数据回填/条件迁移，全新库不会产生行，MySQL 无需种子 |
| 序列起点 | `tenants=10000`、`chunks.seq_id=100000000`、`knowledge_tags.seq_id=10000000`，其余自增从 1 开始，与 PG 序列 `nextval` 一致 |
| 函数 / 触发器 | PG 5 个函数 5 个触发器：MySQL **不创建任何触发器**；`chunk_images` 投影（3 个触发器）改由仓储层写路径在同一事务内维护，`mcp_services.updated_at` 改由 `mcpServiceRepository.Update` 显式写入；`unify_prompt_placeholder` 仅被 000006 存量数据回填使用，无需移植；`wiki_source_attempt_fence` 依赖 PG 事务级咨询锁，未移植（代码对非 PG 跳过） |

**仍有意的差异**：`memory_item_embeddings.embedding` 向量列、11 个性能索引、`wiki_source_attempt_fence` 触发器，以及 `chunk_images` 投影/`mcp_services.updated_at` 由应用层而非触发器维护；其余 schema、约束、种子数据与序列初始值均与 PG 对齐。应用层首次启动时第 1 个租户 ID 在 MySQL 上同样为 10000（与 PG 一致）。

## 已完成的代码适配

- 驱动/迁移：`DB_DRIVER=mysql`、`gorm.io/driver/mysql`、golang-migrate mysql 驱动、`MySQLFS` embed；DSN 固定 `collation=utf8mb4_bin`、`loc=UTC`，会话设置 `time_zone='+00:00'`、`autocommit=1`；
- 仓储层方言：`internal/application/repository/sql_dialect.go` 提供 JSON 取值/大小写/随机排序辅助；已改写 `chunk.go`、`knowledge.go`、`model_usage.go`、`organization.go`、`session.go`、`user.go`、`mcp_metadata.go`、`wiki_recovery.go`、`wiki_page.go`、`wiki_page_links.go`、`image_source_order.go`、`chunk_image_assets.go`、`temporary_document.go`、`task_queue.go`（含 anchor 领取 SQL）、`knowledge_span_repo.go`、`mcp_tool_approval_repository.go`、`system_setting.go`（`key` 保留字加反引号）、`attachment_descriptions.go`、`knowledge_publication.go`、`document_progress.go`、行锁辅助（`sandbox_allocation`/`storagebackend`/`vectorstore`/`wiki_ingest_progress`）；
- 向量检索走 Milvus：无需改代码，`RETRIEVE_DRIVER=milvus` + `MILVUS_ADDRESS` 等。

### 二/三轮静态检查修复（MySQL 方言加固）

- **DSN 会话时区/自动提交**：`BuildMySQLGORMDSN` 与迁移 DSN 对每条连接下发 `time_zone='+00:00'` 与 `autocommit=1`，与 `loc=UTC` 对齐，避免 GoldenDB 服务端默认 +08:00 / 会话 autocommit 关闭导致 `DATETIME(6)` 与 `NOW()/CURRENT_TIMESTAMP` 混用错 8 小时或写入未提交；
- **LIKE ESCAPE 绑定参数**：`chunk_image_assets.go`、`document_progress.go` 的 MySQL 分支改用 `ESCAPE ?` 绑定反斜杠参数，不再依赖 `NO_BACKSLASH_ESCAPES` 关闭时的 `'\\'` 字面量；MySQL 分支的 LIKE 均为 `ESCAPE ?` 绑定参数（PG/SQLite 分支保持原样）；
- **`mcp_metadata.SaveMetadata` 并发保护**：MySQL 不支持 `ON CONFLICT ... WHERE`，改为 `IF(VALUES(synced_at) >= mcp_metadata.synced_at, VALUES(col), col)`，旧刷新不会覆盖新刷新；
- **`wikiPageRepository.DeleteFolder`**：MySQL 报 1093（子查询直接引用 UPDATE 目标表），MySQL 分支把子文件夹探测包成带 `LIMIT 1` 的派生表（强制物化、阻止 `derived_merge`，并把谓词下推到子查询）；
- **非主键自增 `SeqID`**：GORM/MySQL 只回填主键自增；`CreateChunks` 与 `knowledgeTagRepository.Create` 插入后按主键回读 `seq_id`，FAQ/标签返回值不再为 0；
- **`chunk_images` 投影**：新增 `internal/application/repository/chunk_images_projection.go`，仅 MySQL 生效（PG/SQLite 继续用触发器，helper 为 no-op）；在 `chunk.go` 全部 chunks 写路径（含 `CreateChunks`、`UpdateChunk`、`SaveChunks`、`SaveChunkRevision`、`UpdateChunks`、`UpdateChunkFieldsByIDs`、`UpdateChunkFlagsBatch`、`UpdateChunkFieldsByTagID`、`MoveChunksByKnowledgeID`、各删除方法及 `knowledge_publication.go` 的 summary 更新）同一事务内维护投影：`replace`（按 chunks 权威行重建）/`patch`（仅刷新 `is_enabled/status/created_at/updated_at`）/`remove`（删除）。`UpdateChunkFieldsByIDs` 对未知列保守走 `replace`；**所有投影写（replace 的删除与重建、patch 的 JOIN 更新/删除、remove）均带 `tenant_id` 过滤**，按 chunk 切片调用时按各自 `TenantID` 分组，传入其他租户的 chunk_id 不会改动其投影。范围写路径（按知识删除、按标签更新、移动、未索引清理）在 **MySQL 分支**先 `SELECT ... FOR UPDATE` 锁定 chunk ID 再按 ID 更新/删除，保证 chunks 与投影操作的行集合一致；新增的事务包装由 `withChunkImagesTx` 只在 MySQL 生效，PG/SQLite 分支保持原单条语句/原事务结构，不引入额外事务与行锁；`mcp_services.updated_at` 由 `mcpServiceRepository.Update` 显式写入，不再依赖触发器。
- **`StartImage`**：`clause.Returning` 在 MySQL 无效，改为事务内 `UPDATE ... WHERE ...` 后回读 `claim_epoch/fail_count`，保留 epoch 递增、租约（30 分钟）与旧代次拒绝语义。

## 本地验证记录（MySQL 8.0.37 + Milvus v2.6.11）

MySQL 容器按 GoldenDB 默认对齐：`--collation-server=utf8mb4_bin --lower-case-table-names=1 --default-time-zone=+08:00 --sql-mode=STRICT_TRANS_TABLES,ONLY_FULL_GROUP_BY,NO_ENGINE_SUBSTITUTION`（无需 `log-bin-trust-function-creators=1`，迁移不建触发器）。

已验证通过（含二轮修复代码的镜像）：DSN 实测会话 `@@session.time_zone=+00:00`、`autocommit=1`；`CreateChunks`/标签创建返回非零 `seq_id`（标签首值 10000000）；`mcp_metadata` 旧时间戳刷新不覆盖新值；`StartImage` 首次领取 epoch=1、释放后再领取 prior=1 且旧代次被拒；`DeleteFolder` 非空返回 409、删子后父子均 204；`document_progress` 搜索与图库 keyword 过滤均 200。空库自动迁移（000000 基线，无触发器；种子行存在、`tenants/chunks/knowledge_tags` 自增起点分别为 10000/100000000/10000000，首个注册租户 ID=10000，`model_catalog` 启动同步不再报 record not found）、注册/登录、新建/列出知识库、模型列表、向量库列表（显示 Milvus）、系统信息、系统设置读写、Wiki 页面创建/列表/搜索/详情/统计/lint/graph/rebuild-links、图片资产列表（默认排序与按 page 排序）、文件上传与后台任务入队/执行（因未配置 embedding 模型，解析最终停在 `failed: model ID cannot be empty`，但入库/队列/错误回写 SQL 均正常）。

## 限制与注意事项

- MySQL/GoldenDB 迁移不依赖触发器，执行迁移的账号无需 `TRIGGER`/SUPER 权限，也不受 `log_bin_trust_function_creators` 限制；`chunk_images` 投影与 `mcp_services.updated_at` 均由应用层维护。**禁止绕过应用直接写 `chunks`/`mcp_services`**（如 DBA 手工 SQL），否则投影会漂移（没有回填脚本兜底，需要按 `chunk_images_projection.go` 的表达式自行修复）。
- PG 的 `wiki_source_attempt_fence` 触发器未移植，MySQL 走与 SQLite 相同的跳过路径（并发解析栅栏弱于 PG）。
- 部分唯一索引用函数唯一索引 `IF(pred, col, NULL)` 保留语义；少数超长唯一键对长文本列使用 191 前缀（`memory_topic_stats.normalized_key`、`tenant_user_env_vars.principal_id/name`）；部分非唯一索引退化为普通索引，GIN/pg_trgm/表达式索引被跳过（仅影响性能）。
- `gorm:"type:jsonb"` 的 struct tag 仅影响 AutoMigrate（未用于建表），运行时查询不受影响。
- 真实 GoldenDB 6.1 方言实测见下文「GoldenDB 6.1 实测结果」（本地 MySQL 8.0 验证用于对齐默认值）；尚未在 GoldenDB 上跑完整迁移+应用冒烟；未配置真实 LLM/Embedding 模型，因此"解析→分块→Milvus 向量写入→检索"链路只验证到队列与错误回写，分块写入与向量检索需在配好 embedding 模型后再回归。
- Go 测试主要覆盖 PG/SQLite 双驱动；MySQL 投影维护已补集成测试 `internal/application/repository/chunk_images_projection_test.go`（设置 `WEKNORA_REPOSITORY_TEST_MYSQL_DSN` 后在一次性 MySQL 8.0 库上执行真实基线迁移并验证插入/补丁/替换/软删/移动/图片编辑与跨租户 replace/patch 隔离），其余仓储用例尚未补 MySQL 变体。
- **回退注意**：触发器已从 MySQL 迁移中移除，应用层投影是唯一维护路径。若把已迁移的库回退到仍依赖触发器的旧版二进制，旧版不会再更新 `chunk_images`（`mcp_services.updated_at` 由旧版显式写入，不受影响），需要手动重建触发器或接受投影不再更新。若旧库残留了 `000001_triggers` 的触发器又升级到新应用，应用层每次都是先删后插/原地 patch，不会产生重复行，但会多一次触发器开销；建议执行 `DROP TRIGGER trg_chunk_images_insert/trg_chunk_images_update/trg_chunk_images_delete/trigger_mcp_services_updated_at` 清理（或重建库）。

## GoldenDB 6.1 实测结果（zntmh_agent SP10 / zntmh_db SP9）

已按方言确认清单在两套 GoldenDB 6.1 实例逐项实测，绝大多数能力与 MySQL 8.0 一致（表达式默认值、函数式唯一索引、CHECK、外键、JSON 函数、`JSON_TABLE`、`JSON_OVERLAPS`、`ROW_NUMBER()`、`FOR SHARE`、`FOR UPDATE SKIP LOCKED`、`GET_LOCK`、`DATETIME(6)` 微秒、`utf8mb4_bin` 等均通过），以下差异 / 约束必须在部署与开发中注意：

- **不支持触发器（已规避）**：GoldenDB 开启了 `log_bin=1`、`binlog_format=ROW`、`@@log_bin_trust_function_creators=0`，即使账号有 `TRIGGER` 权限，`CREATE TRIGGER` 仍报 `1419 You do not have the SUPER privilege and binary logging is enabled`；该变量是 GLOBAL，不能 `SET SESSION`，且 GoldenDB 无等价开关。**因此 MySQL 迁移不创建任何触发器**：`chunk_images` 投影由仓储层在 chunks 写事务内维护（`chunk_images_projection.go`，仅 MySQL 分支生效，PG/SQLite 仍用触发器），`mcp_services.updated_at` 由 `mcpServiceRepository.Update` 显式写入。上线无需 DBA 修改该全局变量，也无需 `TRIGGER`/SUPER 权限。应用层投影维护使用 `INSERT ... SELECT ... JSON_TABLE`（`chunkImagesReplace`）、多表 `UPDATE ... JOIN`/`DELETE ... JOIN`（`chunkImagesPatch`）、单表 `DELETE ... WHERE tenant_id = ? AND chunk_id IN (...)`（`chunkImagesDelete`）与 `SELECT ... FOR UPDATE`（`lockChunkIDs`）；`JSON_TABLE`/`FOR UPDATE` 已在 GoldenDB 6.1 实测通过，多表 JOIN 的 UPDATE/DELETE 与完整迁移+应用全流程冒烟仍待在该环境复验。
- **`RowsAffected` 语义**：GoldenDB（与 PG/SQLite 一致）对 `UPDATE`、`INSERT ... ON DUPLICATE KEY UPDATE` 返回**匹配行数**，而社区 MySQL 默认返回**变更行数**（如对已存在行做 `DoNothing` 恒等更新：GoldenDB 返回 1、MySQL 返回 0）。因此：
  - DSN 已统一开启 `clientFoundRows=true`，确保 MySQL 8.0 开发/测试环境与 GoldenDB/PG/SQLite 的匹配行语义一致（仓库中 `wiki_recovery.go` 的 no-op `UPDATE` 行锁依赖 `RowsAffected == 1` 判存在）。
  - 三处需要区分「插入成功 vs 重复冲突」的 `DoNothing`（`sandbox_allocation.go`、`message_suggestion.go`、`service/automation_scheduler.go`）通过 `dialect.InsertDoNothingClauses` 在 MySQL 分支改用 `INSERT IGNORE`（重复键返回 0，两套实例一致）；仅忽略 `Error` 的 `DoNothing` 调用点不受影响。
  - 其余以 `RowsAffected == 0` 判断未命中的 `WHERE` 条件（如乐观锁 `WHERE version = ?`）在未命中时仍返回 0，不受影响。
- **`FOR UPDATE` 紧跟派生表会被静默丢弃**：`FROM (SELECT ... ROW_NUMBER() ...) x ... FOR UPDATE [SKIP LOCKED]` 在 MySQL 8.0 与 GoldenDB 6.1 都不加任何锁（并发可重复领取）；当前 `task_queue.go` 采用的 `WHERE id IN (SELECT id FROM (...)) FOR UPDATE SKIP LOCKED` 形态经实测正确（并发 claim 零重叠）。**不要改写为 `FROM (派生表) ... FOR UPDATE`**，建议补并发 claim 集成测试。
- **`ALTER TABLE ADD CONSTRAINT FOREIGN KEY` 不校验存量孤儿行**：GoldenDB 与 MySQL 1452 不同，可能直接成功；在已有数据的库上执行含新外键的迁移前需先做孤儿行检查（全新基线迁移无影响）。
- **不要引入 `TIMESTAMP` 列**：基线全部为 `DATETIME(6)`；GoldenDB 的 `TIMESTAMP` 会随时区换算（实测 +8 位移），而 `DATETIME(6)` + 会话 `time_zone='+00:00'` 已对齐 UTC。
- **`GET_LOCK('')` 报错**：GoldenDB 与 MySQL 8 均报 `3057 Incorrect user-level lock name`；迁移驱动必须传入 `DatabaseName` 生成非空锁名（已在 `migration.go` 修复）。
- **锁等待与死锁**：`innodb_lock_wait_timeout` 默认 8 秒（非 50 秒），`innodb_deadlock_detect=ON`；1205（锁等待超时）与 MySQL 一致，1213 死锁分支（`internal/common/db_retry.go`）暂未实测。
- **迁移包体与分隔符**：`max_allowed_packet=16M`，当前 `000000_init.up.sql` 约 81 KB，单次多语句执行无压力；迁移文件不含触发器/存储过程体，无 `DELIMITER` 问题。
- **账号权限**：应用/迁移账号具备建表、索引、外键、CHECK、视图、存储过程、`GET_LOCK`，但无 SUPER、`SET GLOBAL`、`CREATE ROLE`、`SELECT INTO OUTFILE`、`LOAD DATA INFILE`、`CREATE EVENT`、`SHOW BINARY LOGS`、`performance_schema`/`sys` 权限，运维监控不要依赖受限视图。
- **版本与客户端**：`SELECT VERSION()` 返回 `8.9.99`（以 `8.` 开头，GORM MySQL 分支不会误判为 5.7，可考虑 `SkipInitializeWithVersion: true` 省一次往返）；认证为 `mysql_native_password`、`require_secure_transport=0`（TLS 非强制）。旁路 Java/运维工具不要使用 MySQL 8.4+/9.x 客户端/驱动（默认禁用 `mysql_native_password`）。
