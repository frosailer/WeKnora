# 检索引擎与向量存储（Retrieval Engines）

检索引擎负责保存索引并执行向量、关键词或混合检索。默认 PostgreSQL 部署使用 ParadeDB 镜像提供 pgvector 和 BM25，可与业务数据共用数据库。需要独立扩容或复用现有基础设施时，可选择其他后端。

选择后端时，结合部署依赖、容量和数据隔离要求：

| 情况 | 考虑 |
| --- | --- |
| 单机或桌面部署，使用内嵌数据库 | SQLite（内嵌，零依赖） |
| 需要独立扩容向量检索服务 | Qdrant、Milvus |
| 公司已有 Elasticsearch / OpenSearch 栈 | 复用现有集群 |
| 要按知识库分开存放数据 | 保持默认引擎，另在「设置 → 向量存储」注册实例并绑定到指定知识库 |

切换引擎需要重建索引。知识库绑定的向量存储在创建后不可修改，应在建库前确定实例。

## 调整混合检索

检索设置将召回、融合等参数分组展示。RRF 使用各路结果的排名融合向量和关键词检索，可调整平滑参数及两路权重。建议用同一组有代表性的问题比较结果，再决定是否保存；提高某一路权重不等于提高模型回答准确率。

只有一路结果时不执行双路 RRF。

## 多模态 Embedding 与图片召回

支持图片输入的向量模型可将文本和图片编码到同一空间。知识库默认不开启图片向量，需要同时配置多模态与「图片向量检索」；已有文档需重新解析，扫描 PDF 页不生成图片向量。画廊只展示已有图片，不依赖此开关。

命中图片可交给支持图片输入的重排模型评估，视觉对话模型能直接看到保留的命中原图；纯文本模型使用描述等文本信息。原图向量与描述/OCR 文本索引分别管理，关闭开关停止图片向量召回，不自动删除已有向量。

## 能力矩阵与选型对比

| 引擎 | RETRIEVE_DRIVER 值 | 向量检索 | 关键词/全文 | 关键词打分 | 中文分词 | 维度管理 | 阈值下推 | 部署复杂度 | 适用场景 |
|------|-------------------|----------|------------|-----------|---------|----------|---------|-----------|----------|
| PostgreSQL | `postgres` | pgvector halfvec + HNSW 表达式索引 | pg_search BM25（`\|\|\|`） | BM25（优先 `paradedb.score`，兼容 `pgsearch.score`） | pg_search tokenizer | 单表混维，表达式索引按维 cast | 距离阈值 SQL 内 | 低（默认镜像内置） | 默认选择；与业务同库，事务一致 |
| SQLite | `sqlite` | sqlite-vec vec0（cosine） | FTS5 contentless | FTS5 | 应用侧 bigram | 每维一张 vec0 虚表 | 应用侧 | 极低（内嵌） | 桌面版 / 开发 / 微型部署 |
| Elasticsearch v8 | `elasticsearch_v8` | script_score cosineSimilarity | match（BM25） | BM25 | ES analyzer | dense_vector 单索引 | 应用侧 | 中 | 已有 ES 8 集群 |
| Elasticsearch v7 | `elasticsearch_v7` | 不支持（Support 仅 keywords） | match（BM25） | BM25 | ES analyzer | — | — | 中 | 存量 ES 7，仅作关键词引擎，需与其他向量引擎组合 |
| OpenSearch | `opensearch` | k-NN 插件 knn（HNSW） | match（BM25） | BM25 | OS analyzer | knn_vector 声明式 mapping + 指纹校验 | k-NN 原生 | 中 | 需审计/别名/reindex 的生产 ES 系方案；版本 2.11+/3.x |
| Qdrant | `qdrant` | 原生 HNSW Cosine | 全文索引 MatchText（token OR） | 无打分（Scroll 命中即回，靠 RRF rank） | 多语言 tokenizer | 每维一个 collection | score_threshold 原生 | 中 | 纯向量为主、需 payload 过滤的场景 |
| Milvus | `milvus` | HNSW（IP/COSINE/L2） | BM25 Function 稀疏向量 | BM25 | Milvus analyzer | 每维一个 collection | 应用侧 | 中高 | 大规模向量、需要原生 BM25 混检 |
| Weaviate | `weaviate` | nearVector（certainty） | 原生 BM25 | BM25 | Weaviate tokenizer | 动态 Class | certainty 原生 | 中 | GraphQL 生态、需副本/分片配置 |
| Doris | `doris` | ANN HNSW inner_product/cosine | 倒排索引 MATCH_ANY | 倒排命中 | 建表声明 chinese parser | 每维一张表 | SQL 内 | 高 | 已有 Doris 数仓，检索与分析一体 |
| 腾讯云 VectorDB | `tencent_vectordb` | HNSW COSINE | 稀疏向量 BM25（SPARSE_INVERTED） | BM25 | SDK SparseEncoder | 每维一个 collection | 应用侧 | 低（云托管） | 腾讯云托管、免运维 |

## 引擎实现参考

### 分层架构：Repository → KVHybridRetrieveEngine → Composite → Registry

每个后端实现 `interfaces.RetrieveEngineRepository`（`EngineType()` / `Support()` / `Save` / `BatchSave` / `Retrieve` / `DeleteBy*` / `CopyIndices` / `BatchUpdateChunkEnabledStatus` / `BatchUpdateChunkTagID` / `EstimateStorageSize`）。其上依次是：

- **KVHybridRetrieveEngine**（`retriever/keywords_vector_hybrid_indexer.go`）：把 Repository 包装成 `RetrieveEngineService`，负责在 Index 时按支持的检索类型计算 embedding 并写入；
- **CompositeRetrieveEngine**（`retriever/composite.go`）：组合模式。`Retrieve` 按每个 `RetrieveParams.RetrieverType`（`vector` / `keywords`）路由到第一个支持该类型的引擎并发执行；`Index` / `Delete` / `CopyIndices` 等写操作广播到所有成员引擎；
- **RetrieveEngineRegistry**（`retriever/registry.go`）：双索引注册表——`byEngineType`（`RETRIEVE_DRIVER` 环境变量驱动的"env store"，每类型仅一个）与 `byStoreID`（数据库 `VectorStore` 表驱动的实例级注册，同一引擎类型可注册多实例，如两个 ES 集群）。

##### 按需重建（rehydrate）

启动时某个向量存储恰好不可用（后端还没起来、网络抖动），它就不会进入 `byStoreID`；此后所有绑定该 store 的知识库检索、甚至删除知识库都会一直失败。注册表因此支持**按需重建**：

- `GetOrLoadByStoreID` 命中不到时，用注入的 `VectorStoreRepository` + `EngineFactory` 现场构建引擎并注册；仓库或工厂任一为 nil 时退化为普通查找；
- 单次构建有 `EngineBuildTimeout`（10s）上限，`singleflight` 把并发请求合并成一次构建；
- 构建失败进入 `rebuildCooldown`（30s）冷却，避免后端持续不可用时每个请求都白等一个完整超时；
- 用 `storeGen` 代际计数防止竞态：构建开始前采样，只有代际没变才发布结果，因此构建期间发生的注册或删除不会被旧结果覆盖。

删除知识库时若引擎尚未就绪，也会走这条重建路径重试，而不是直接判失败。

#### 引擎注册：initRetrieveEngineRegistry

`internal/container/container.go`。启动时解析 `RETRIEVE_DRIVER`（逗号分隔），逐驱动构建客户端并 `registry.Register(retriever.NewKVHybridRetrieveEngine(repo, engineType))`；单个驱动初始化失败只记日志不阻断启动。随后 `loadDBStoresIntoRegistry` 从 `vector_stores` 表加载租户自建的向量存储实例，经 `createEngineServiceFromStore`（`engine_factory.go`）构建引擎后 `RegisterWithStoreID` 注册。

#### 检索时的引擎选择

检索入口 `HybridSearch`（`knowledgebase_search.go`）按 KB 的绑定关系选择引擎：

1. `resolveStoreGroups` 把参与检索的 KB 按 `(VectorStoreID, 属主租户)` 分组；
2. 每组调用 `retriever.CreateRetrieveEngineForKB`（`factory.go`）：
   - KB 未绑定 store（`VectorStoreID` 为空，当前默认）→ 走租户的 `GetRetrieverEngines()`：租户配置了 `RetrieverEngines.Engines` 则用之，否则 `GetDefaultRetrieverEngines()` 按 `RETRIEVE_DRIVER` 环境变量生成（`internal/types/tenant.go`）；
   - KB 绑定了 store → 先 `ownership.StoreOwnedBy` 校验租户属主（防跨租户探测，失败返回 `ErrVectorStoreForbidden`），再 `registry.GetByStoreID` 取实例（未注册返回 `ErrVectorStoreNotFound`），包装为单成员 Composite；
3. `buildRetrievalParams` 按引擎 `SupportRetriever` 能力与 KB 类型生成向量/关键词两类 `RetrieveParams`（FAQ 库只走 FAQ 向量索引，文档库走默认向量索引 + 关键词索引）；
4. 多组时 `retrieveFromStores` errgroup 并发 fan-out（上限 4 组、每组超时 `MULTI_STORE_RETRIEVE_TIMEOUT_SEC` 默认 30s），结果跨引擎类型时做分数归一化。

```mermaid
flowchart TD
    ENV["环境变量 RETRIEVE_DRIVER=postgres,qdrant,..."] --> REG
    DB["DB 表 vector_stores (实例级绑定)"] --> LOAD["loadDBStoresIntoRegistry"]
    LOAD --> REG["RetrieveEngineRegistry"]
    REG --> BET["byEngineType: postgres / elasticsearch / opensearch / qdrant / milvus / weaviate / doris / sqlite / tencent_vectordb"]
    REG --> BSI["byStoreID: store-uuid 到引擎实例"]

    Q["HybridSearch(kbIDs, params)"] --> GRP["resolveStoreGroups 按 (VectorStoreID, 属主租户) 分组"]
    GRP --> F1{"KB 绑定 VectorStore ?"}
    F1 -- "否 (默认)" --> TEN["租户 GetRetrieverEngines 或 RETRIEVE_DRIVER 默认"]
    TEN --> BET
    F1 -- "是" --> OWN["StoreOwnedBy 属主校验"]
    OWN --> BSI
    BET --> COMP["CompositeRetrieveEngine"]
    BSI --> COMP
    COMP --> RT{"RetrieverType 路由"}
    RT -- "vector" --> VE["向量检索 (支持 vector 的引擎)"]
    RT -- "keywords" --> KE["关键词检索 (支持 keywords 的引擎)"]
    VE --> FAN["retrieveFromStores fan-out (并发上限4, 每组30s)"]
    KE --> FAN
    FAN --> NORM["EngineAwareNormalizer 跨引擎向量分归一化"]
    NORM --> RRF["RRF 加权融合 (vector + keyword)"]
```

### 引擎逐个详解

引擎类型常量见 `internal/types/retriever.go`：`postgres`、`elasticsearch`、`opensearch`、`qdrant`、`milvus`、`weaviate`、`doris`、`sqlite`、`tencent_vectordb`（另有 `infinity`、`elasticfaiss` 为遗留枚举，无可部署实现）。除特别注明外，所有引擎的 `Support()` 均返回 `[keywords, vector]` 两类。

#### PostgreSQL（pgvector + ParadeDB）— 默认引擎

`internal/application/repository/retriever/postgres/repository.go`。数据与业务库同库（`embeddings` 表，GORM 管理）。

- **按维度自动建 HNSW 索引**：迁移只为 3584 / 798 / 1024 维建好了索引，其它维度过去每次向量检索都是顺序扫描。现在某个维度**第一次写入或检索**时，会在后台用 `CREATE INDEX CONCURRENTLY` 建部分索引 `embeddings_embedding_idx_<dim>`（`WHERE dimension = <dim>`），请求本身不等待，也不会因此失败。已有同表达式且覆盖整个维度的**有效** HNSW 索引（不论名字）会跳过；只覆盖某个知识库等更窄范围的手建部分索引不会代替全维度索引。覆盖识别只接受无条件索引或 PostgreSQL 反解析文本为 `(dimension = <dim>)` 的条件；其它等价写法也可能额外建索引，原手建索引保留。同名索引的类型或覆盖不符时只报错，不删除有效的运维索引；上次没建完留下的同名无效索引会先删再建；超过 4000 维（pgvector 对 `halfvec` 的上限）不建；`AUTO_MIGRATE=false` 时不建。多副本之间用会话级 advisory lock 轮流，不会删掉彼此正在建的索引。建索引的那个会话会把 `statement_timeout` 临时设为 0、结束后复原，避免角色或库级超时把长时间的构建取消、留下无效索引。

  > **升级影响**：升级后该维度的**第一次检索**就会触发（不需要有新写入），在生产库上后台建索引。已有大量该维度数据时，构建会持续占用较多 CPU / I/O，耗时与 `maintenance_work_mem` 强相关——HNSW 图放不进内存时会明显变慢。建议在低峰期升级，或提前手动建好，语句与自动构建一致：
  >
  > ```sql
  > CREATE INDEX CONCURRENTLY IF NOT EXISTS embeddings_embedding_idx_<dim> ON embeddings
  >   USING hnsw ((embedding::halfvec(<dim>)) halfvec_cosine_ops)
  >   WITH (m = 16, ef_construction = 64) WHERE (dimension = <dim>);
  > ```
- **关键词检索**：`pg_search` BM25——`content ||| query`（任意 token 匹配）。首次关键词查询探测评分函数，优先使用 `paradedb.score(anyelement) -> real`，兼容部分 PolarDB 实例的 `pgsearch.score(anyelement) -> real`；仅缓存成功结果，探测失败可重试。缓存按检索仓库实例隔离，纯向量查询不触发探测。
- **兼容边界**：评分函数适配不会安装扩展、创建包装函数或修改数据库结构；仍须预先具备兼容的 `pg_search`、`|||` 操作符及有效 BM25 索引。不代表所有 PolarDB 版本均受支持；没有匹配评分函数时，关键词检索返回明确错误。
- **过滤**：`knowledge_base_id` / `knowledge_id` / `tag_id` IN 过滤（AND 语义），`is_enabled` 为 NULL 或 true。
- **建索引**：`BatchSave` + `ON CONFLICT DO NOTHING`；删除按 chunk/source/knowledge ID 物理删除。

#### Weaviate

`internal/application/repository/retriever/weaviate/repository.go`。HTTP + gRPC 双通道。

- **类管理**：动态创建 Class（`WEAVIATE_COLLECTION` 解析），支持 ReplicationConfig / ShardingConfig。
- **向量检索**：GraphQL `nearVector` + certainty 阈值下推；certainty = `(2-distance)/2 = (1+cos)/2`。驱动下推 `(1+threshold)/2`，返回时换回 cosine 相似度（`2*certainty-1`），与其他引擎同一尺度。
- **关键词检索**：GraphQL **BM25** 查询（`Bm25ArgBuilder`）。
- **过滤**：GraphQL where 过滤 KB/knowledge/tag/is_enabled。
- 配置：`WEAVIATE_HOST` / `WEAVIATE_GRPC_ADDRESS` / `WEAVIATE_SCHEME` / `WEAVIATE_AUTH_ENABLED` + `WEAVIATE_API_KEY`。

#### Neo4j — 图谱检索（不在 Registry 体系内）

`internal/application/repository/retriever/neo4j/repository.go` 实现的是 `RetrieveGraphRepository`（`SearchNode(ctx, NameSpace, entities)`），不是向量/关键词引擎：按 `NameSpace{KnowledgeBase, Knowledge}` 检索实体节点与关系，服务于 chat pipeline 的 `ENTITY_SEARCH` 阶段（GraphRAG）。由 `NEO4J_ENABLE=true` + `NEO4J_URI`/`NEO4J_USERNAME`/`NEO4J_PASSWORD` 启用。

### Embedding 维度管理

智源允许不同 KB 使用不同 embedding 模型（维度各异），各引擎的维度隔离策略：

| 引擎 | 策略 |
|------|------|
| PostgreSQL | 单表 `embeddings` 混存，行内 `dimension` 列；HNSW 建在 `embedding::halfvec(dim)` 表达式上，检索时 `WHERE dimension = ?` + 同维 cast 命中对应索引 |
| SQLite | 每维度一张 `vec0` 虚表（启动时按存量数据维度自动补建） |
| Qdrant / Milvus / TencentVectorDB | 每维度一个 collection：`{base}_{dim}`，首写时 `ensureCollection` 惰性创建（sync.Map 记忆已建维度） |
| Doris | 每维度一张表：`{prefix}_{dim}`，`schema.go` 生成 DDL 并轮询 ANN 索引就绪 |
| Elasticsearch | 单索引 `dense_vector` mapping（`ELASTICSEARCH_INDEX`），维度在 mapping 中固定 |
| OpenSearch | 按维度创建 `{OPENSEARCH_INDEX}_{dim}` 别名及物理索引；另有无维度的关键词索引 |

查询向量生成后会与模型配置的维度比对。不一致时（如模型服务更换了输出维度）直接返回错误码 2201，详情包含模型名、期望维度与实际维度，提示检查 Embedding 模型配置并重建索引；不会继续发往向量库后得到含糊的失败或空结果。

检索侧的一致性由 `validateSameEmbeddingModel`（`knowledgebase_search_shared.go`）保证：一次多库检索中的所有 KB 必须共享同一 embedding 模型身份（`model.Name + BaseURL`，跨租户可等价），否则拒绝——避免跨向量空间的分数不可比。查询向量按模型身份分组只计算一次（`ResolveEmbeddingModelKeys` + `GetQueryEmbedding`），随 `params.QueryEmbedding` 传播到所有 store 组，杜绝重复 embedding API 调用。

### 混合检索打分与归一化

#### 跨引擎向量分归一化（EngineAwareNormalizer）

所有驱动返回的向量分都是 **cosine 相似度**，向量阈值也按 cosine 相似度解释；引擎原生尺度不同时由驱动自己换算：

| 引擎 | 引擎原生分数 | 驱动换算 |
|------|---------|--------|
| Postgres / SQLite | cosine 距离 | `1 - distance` |
| Qdrant / TencentVectorDB / Doris | cosine（或归一化向量的内积） | 直通 |
| Milvus（IP / COSINE） | 内积 / cosine | 直通 |
| Milvus（L2） | 平方欧氏距离，单位向量下 = `2 - 2cos` | 分数 `1 - d/2`，阈值换成半径 `2(1 - threshold)` |
| Elasticsearch v8 | `cosineSimilarity` script_score（Lucene 要求非负） | 直通 |
| OpenSearch | k-NN COSINESIMIL：`(1+cos)/2` | 分数 `2*score-1`，阈值 `(1+threshold)/2` |
| Weaviate | certainty：`(1+cos)/2` | 分数 `2*certainty-1`，阈值 `(1+threshold)/2` |

`internal/application/service/retriever/normalizer.go` 在多 store fan-out 且结果跨引擎类型时（`hasMixedEngineTypes`）再对向量分做一次 clamp01，兜住理论上的负 cosine 与 NaN/Inf；未知引擎同样 clamp01，并每请求打一次 WARN。

**关键词（BM25）分数在这一步不归一化**——其值域无上界，压缩会坍缩长尾；融合阶段再按各自列表处理（见下）。`clamp01` 同时消化 NaN/Inf，保护下游排序的严格弱序不变量。

#### RRF 加权融合

`knowledgebase_search_fusion.go`。向量与关键词两路都有结果时：

```go
// fuseWithRRF
rrf   = vectorWeight/(rrfK + vectorRank) + keywordWeight/(rrfK + keywordRank)
score = rrf / ((vectorWeight + keywordWeight) / (rrfK + 1))   // 归一化到 [0,1]
```

- 每个 `RetrieveResult`（不同引擎、store 组、文档/FAQ 参数各是一个列表）**单独**按分数排名，chunk 取它在各列表中的最好名次。各列表按 goroutine 完成顺序拼接，拼接后的下标没有意义——否则后到列表的第 1 名会被当成第 N+1 名；
- 分数除以理论最大值，两路都排第一的 chunk 得 1，只在一路排第一的得该路权重占比（缺省 0.7 / 0.3）。未归一化的 RRF 最高约 0.016，与单路检索的 cosine（约 0.5–0.9）混排时会被整体压到后面，复合打分的基础分项和 MMR 的相关性项也失去作用；
- `rrfK`、`vectorWeight`、`keywordWeight` 来自租户 `RetrievalConfig`（`GetEffectiveRRFK` / `GetEffectiveRRFWeights` 提供缺省）；
- 单路结果时不走 RRF，`deduplicateByScore` 保留每 chunk 最高分。只有向量结果时保持 cosine 相似度；只有关键词结果时，每个列表按自己的最高分折算到 [0,1]（不同引擎的 BM25 不可比），保持相对顺序，避免无上界的 BM25 分数让后续复合打分饱和。检索 trace 中仍记录原始 BM25 分数。

三条路径的输出都在 [0,1]，所以不同检索调用（按文档/标签的 target、不同 embedding 模型分组、FAQ 与文档调用）的结果可以放在一起排序。

### 检索执行数据流

```mermaid
sequenceDiagram
    participant P as Chat Pipeline / Agent 工具
    participant H as HybridSearch
    participant G as resolveStoreGroups
    participant C as CompositeRetrieveEngine
    participant V as 向量引擎 (如 pgvector)
    participant K as 关键词引擎 (如 ParadeDB)
    participant F as fuseOrDeduplicate

    P->>H: SearchParams(query, kbIDs, thresholds, topK)
    H->>H: 授权校验 + validateSameEmbeddingModel
    H->>H: 过召回 matchCount = max(topK*5,50)*n, 上限500
    H->>H: GetQueryEmbedding 每模型身份一次
    H->>G: 按 (VectorStoreID, 属主租户) 分组
    G->>G: CreateRetrieveEngineForKB 解析引擎
    G->>G: buildRetrievalParams (FAQ库/文档库分索引路由)
    H->>C: retrieveFromStores (errgroup 并发上限4, 每组30s)
    par 向量检索
        C->>V: Retrieve(vector, embedding, threshold, 过滤)
        V-->>C: IndexWithScore 列表 (score 已排序)
    and 关键词检索
        C->>K: Retrieve(keywords, query, threshold, 过滤)
        K-->>C: IndexWithScore 列表 (BM25 分)
    end
    C-->>H: RetrieveResult (带 RetrieverEngineType)
    H->>H: 跨引擎类型时 EngineAwareNormalizer 归一化向量分
    H->>F: classifyRetrievalResults 分路
    F->>F: 双路则 RRF（各列表单独排名，除以最大值归一化到 [0,1]）
    F-->>H: 融合去重排序结果
    H->>H: FAQ 库: 迭代扩召回 / 负例问题过滤
    H-->>P: SearchResult (截断至 matchCount)
```
