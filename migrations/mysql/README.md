# migrations/mysql —— MySQL 8.0 / GoldenDB 6.1 迁移集

MySQL/GoldenDB 6.1（集中式，MySQL 8.0.2x 兼容）支持已在本地 `mysql:8.0 + milvus` 上跑通核心流程；
使用前请阅读文末「限制与注意事项」。

## 文件说明

| 文件 | 内容 |
| --- | --- |
| `000000_init.up.sql` / `.down.sql` | 由 `migrations/versioned` 最终 schema 转换而来的完整基线（87 张表、索引、外键、CHECK），并包含迁移建立的**初始数据与序列起点**：`model_catalog_configs` 种子行（migration 000111：`id=1, version=0, overlay={"providers":{}}, history=[]`）、`tenants.id` AUTO_INCREMENT=10000（000000 `RESTART WITH 10000`）、`chunks.seq_id`=100000000 与 `knowledge_tags.seq_id`=10000000（000010 `START WITH`）；**不包含** pgvector/ParadeDB 的 `embeddings` 表与列（向量检索走 Milvus 等外部引擎） |
| `000001_triggers.up.sql` / `.down.sql` | `chunks` → `chunk_images` 投影触发器（insert/update/delete）与 `mcp_services.updated_at` 触发器；需要执行迁移的账号有建触发器权限（binlog 开启时需 DBA 设置 `log_bin_trust_function_creators=1` 或授予 SUPER）。PG 的 `wiki_source_attempt_fence` 触发器未迁移（MySQL 无事务级咨询锁，代码对非 PG 走与 SQLite 相同的跳过路径） |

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
- 如需重新生成后比对，请在本地 `mysql:8.0` 容器（`--collation-server=utf8mb4_bin --lower-case-table-names=1 --log-bin-trust-function-creators=1`）导入验证。

## 与 PostgreSQL 迁移的一致性核对

对全新 PG（执行完 `migrations/versioned/*.up.sql`）与全新 MySQL（执行 `000000_init` + `000001_triggers`）逐项对比：

| 项 | 结果 |
| --- | --- |
| 表 | 87 / 87 一致（MySQL 另有 golang-migrate 的 `schema_migrations`） |
| 列 | 无缺失、无多余；PG 多出且仅多出 `memory_item_embeddings.embedding`（pgvector `halfvec`，按设计移除，`memory_vector.go` 自动走非 PG 回退）；可空性 0 差异 |
| 主键 / 唯一性 | 87 个主键全部存在；唯一约束/唯一索引语义一致（部分唯一索引用函数唯一索引 `IF(pred, col, NULL)` 保留） |
| 外键 / CHECK | 24 个外键、4 个 CHECK 全部存在 |
| 索引 | 仅缺少 9 个 GIN（含 pg_trgm/JSONB containment）与 2 个表达式索引（`idx_knowledges_kb_metadata_external_id`、`idx_sessions_unconsumed_fork`），均为性能索引，已在生成脚本输出告警 |
| 初始数据（种子） | 全新 PG 迁移后唯一有数据的业务表为 `model_catalog_configs`（1 行），MySQL 基线已同步种子行；其余数据迁移（000001/000006/000043/000065/000090 等）均为存量数据回填/条件迁移，全新库不会产生行，MySQL 无需种子 |
| 序列起点 | `tenants=10000`、`chunks.seq_id=100000000`、`knowledge_tags.seq_id=10000000`，其余自增从 1 开始，与 PG 序列 `nextval` 一致 |
| 函数 / 触发器 | PG 5 个函数 5 个触发器：MySQL 移植了 `chunk_images` 投影（3 个）与 `mcp_services.updated_at`（1 个）；`unify_prompt_placeholder` 仅被 000006 存量数据回填使用，无需移植；`wiki_source_attempt_fence` 依赖 PG 事务级咨询锁，未移植（代码对非 PG 跳过） |

**仍有意的差异**：`memory_item_embeddings.embedding` 向量列、11 个性能索引、`wiki_source_attempt_fence` 触发器；其余 schema、约束、种子数据与序列初始值均与 PG 对齐。应用层首次启动时第 1 个租户 ID 在 MySQL 上同样为 10000（与 PG 一致）。

## 已完成的代码适配

- 驱动/迁移：`DB_DRIVER=mysql`、`gorm.io/driver/mysql`、golang-migrate mysql 驱动、`MySQLFS` embed；DSN 固定 `collation=utf8mb4_bin`、`loc=UTC`，会话设置 `time_zone='+00:00'`、`autocommit=1`；
- 仓储层方言：`internal/application/repository/sql_dialect.go` 提供 JSON 取值/大小写/随机排序辅助；已改写 `chunk.go`、`knowledge.go`、`model_usage.go`、`organization.go`、`session.go`、`user.go`、`mcp_metadata.go`、`wiki_recovery.go`、`wiki_page.go`、`wiki_page_links.go`、`image_source_order.go`、`chunk_image_assets.go`、`temporary_document.go`、`task_queue.go`（含 anchor 领取 SQL）、`knowledge_span_repo.go`、`mcp_tool_approval_repository.go`、`system_setting.go`（`key` 保留字加反引号）、`attachment_descriptions.go`、`knowledge_publication.go`、`document_progress.go`、行锁辅助（`sandbox_allocation`/`storagebackend`/`vectorstore`/`wiki_ingest_progress`）；
- 向量检索走 Milvus：无需改代码，`RETRIEVE_DRIVER=milvus` + `MILVUS_ADDRESS` 等。

### 二轮静态检查修复（MySQL 方言加固）

- **DSN 会话时区/自动提交**：`BuildMySQLGORMDSN` 与迁移 DSN 对每条连接下发 `time_zone='+00:00'` 与 `autocommit=1`，与 `loc=UTC` 对齐，避免 GoldenDB 服务端默认 +08:00 / 会话 autocommit 关闭导致 `DATETIME(6)` 与 `NOW()/CURRENT_TIMESTAMP` 混用错 8 小时或写入未提交；
- **LIKE ESCAPE 字面量**：`chunk_image_assets.go`、`document_progress.go` 的 MySQL 分支使用 `ESCAPE '\\'`（MySQL 默认 sql_mode 下原 `ESCAPE '\'` 非法），其余 LIKE 均为 `ESCAPE ?` 绑定参数；
- **`mcp_metadata.SaveMetadata` 并发保护**：MySQL 不支持 `ON CONFLICT ... WHERE`，改为 `IF(VALUES(synced_at) >= mcp_metadata.synced_at, VALUES(col), col)`，旧刷新不会覆盖新刷新；
- **`wikiPageRepository.DeleteFolder`**：MySQL 报 1093（子查询直接引用 UPDATE 目标表），MySQL 分支把子文件夹探测包成带 `LIMIT 1` 的派生表（强制物化、阻止 `derived_merge`，并把谓词下推到子查询）；
- **非主键自增 `SeqID`**：GORM/MySQL 只回填主键自增；`CreateChunks` 与 `knowledgeTagRepository.Create` 插入后按主键回读 `seq_id`，FAQ/标签返回值不再为 0；
- **`StartImage`**：`clause.Returning` 在 MySQL 无效，改为事务内 `UPDATE ... WHERE ...` 后回读 `claim_epoch/fail_count`，保留 epoch 递增、租约（30 分钟）与旧代次拒绝语义。

## 本地验证记录（MySQL 8.0.37 + Milvus v2.6.11）

MySQL 容器按 GoldenDB 默认对齐：`--collation-server=utf8mb4_bin --lower-case-table-names=1 --default-time-zone=+08:00 --log-bin-trust-function-creators=1 --sql-mode=STRICT_TRANS_TABLES,ONLY_FULL_GROUP_BY,NO_ENGINE_SUBSTITUTION`。

已验证通过（含二轮修复代码的镜像）：DSN 实测会话 `@@session.time_zone=+00:00`、`autocommit=1`；`CreateChunks`/标签创建返回非零 `seq_id`（标签首值 10000000）；`mcp_metadata` 旧时间戳刷新不覆盖新值；`StartImage` 首次领取 epoch=1、释放后再领取 prior=1 且旧代次被拒；`DeleteFolder` 非空返回 409、删子后父子均 204；`document_progress` 搜索与图库 keyword 过滤均 200。空库自动迁移（000000+000001 触发器；种子行存在、`tenants/chunks/knowledge_tags` 自增起点分别为 10000/100000000/10000000，首个注册租户 ID=10000，`model_catalog` 启动同步不再报 record not found）、注册/登录、新建/列出知识库、模型列表、向量库列表（显示 Milvus）、系统信息、系统设置读写、Wiki 页面创建/列表/搜索/详情/统计/lint/graph/rebuild-links、图片资产列表（默认排序与按 page 排序）、文件上传与后台任务入队/执行（因未配置 embedding 模型，解析最终停在 `failed: model ID cannot be empty`，但入库/队列/错误回写 SQL 均正常）。

## 限制与注意事项

- 触发器迁移需要账号权限：binlog 开启时需 DBA 设置 `log_bin_trust_function_creators=1` 或授予 SUPER；若无法开启，可跳过 `000001_triggers`（`AUTO_MIGRATE=false` 手工执行 `000000`），但 `chunk_images` 画廊投影不会自动维护。
- PG 的 `wiki_source_attempt_fence` 触发器未移植，MySQL 走与 SQLite 相同的跳过路径（并发解析栅栏弱于 PG）。
- 部分唯一索引用函数唯一索引 `IF(pred, col, NULL)` 保留语义；少数超长唯一键对长文本列使用 191 前缀（`memory_topic_stats.normalized_key`、`tenant_user_env_vars.principal_id/name`）；部分非唯一索引退化为普通索引，GIN/pg_trgm/表达式索引被跳过（仅影响性能）。
- `gorm:"type:jsonb"` 的 struct tag 仅影响 AutoMigrate（未用于建表），运行时查询不受影响。
- 未在真实 GoldenDB 6.1 实例上跑过（仅本地 MySQL 8.0 模拟默认值）；未配置真实 LLM/Embedding 模型，因此"解析→分块→Milvus 向量写入→检索"链路只验证到队列与错误回写，分块写入与向量检索需在配好 embedding 模型后再回归。
- 现有 Go 测试主要覆盖 PG/SQLite 双驱动，尚未补充 MySQL 变体。
