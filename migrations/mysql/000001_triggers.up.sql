-- MySQL triggers mirroring the PostgreSQL trigger definitions.
-- Requires the account running migrations to be allowed to create triggers
-- (with binary logging on: log_bin_trust_function_creators=1 or SUPER).
-- The wiki_source_attempt_fence trigger (PG advisory-lock fence) is not ported:
-- MySQL has no transaction-scoped advisory lock usable from a trigger; the
-- application treats MySQL like SQLite for that narrow concurrency fence.

-- chunk_images is the image-gallery projection of chunks.image_info (one row
-- per object entry in the JSON array). Keep it in step with chunks.

CREATE TRIGGER trg_chunk_images_insert AFTER INSERT ON chunks FOR EACH ROW
BEGIN
    IF NEW.deleted_at IS NULL AND NEW.image_info IS NOT NULL
       AND JSON_VALID(NEW.image_info) AND JSON_TYPE(NEW.image_info) = 'ARRAY' THEN
        INSERT INTO chunk_images (
            chunk_id, image_index, tenant_id, knowledge_base_id, knowledge_id, chunk_type,
            image_key, url, original_url, caption, ocr_text, attrs,
            is_enabled, status, created_at, updated_at
        )
        SELECT NEW.id, jt.idx - 1, NEW.tenant_id, NEW.knowledge_base_id, NEW.knowledge_id,
               COALESCE(NEW.chunk_type, ''),
               COALESCE(NULLIF(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.url')), ''),
                        NULLIF(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.original_url')), ''),
                        CONCAT(NEW.id, '#', jt.idx - 1)),
               COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.url')), ''),
               COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.original_url')), ''),
               COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.caption')), ''),
               COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.ocr_text')), ''),
               CASE WHEN JSON_TYPE(JSON_EXTRACT(jt.img, '$.attrs.attrs')) = 'OBJECT'
                    THEN JSON_EXTRACT(jt.img, '$.attrs.attrs') ELSE JSON_OBJECT() END,
               NEW.is_enabled, COALESCE(NEW.status, 0), NEW.created_at, NEW.updated_at
        FROM JSON_TABLE(NEW.image_info, '$[*]' COLUMNS (
            idx FOR ORDINALITY,
            img JSON PATH '$'
        )) AS jt
        WHERE JSON_TYPE(jt.img) = 'OBJECT';
    END IF;
END;

CREATE TRIGGER trg_chunk_images_update AFTER UPDATE ON chunks FOR EACH ROW
BEGIN
    IF (OLD.image_info LIKE '[%' OR NEW.image_info LIKE '[%') THEN
        IF OLD.deleted_at IS NULL AND NEW.deleted_at IS NULL
           AND OLD.image_info <=> NEW.image_info
           AND OLD.tenant_id <=> NEW.tenant_id
           AND OLD.knowledge_base_id <=> NEW.knowledge_base_id
           AND OLD.knowledge_id <=> NEW.knowledge_id
           AND OLD.chunk_type <=> NEW.chunk_type THEN
            UPDATE chunk_images
            SET is_enabled = NEW.is_enabled, status = COALESCE(NEW.status, 0),
                created_at = NEW.created_at, updated_at = NEW.updated_at
            WHERE chunk_id = NEW.id;
        ELSE
            DELETE FROM chunk_images WHERE chunk_id = OLD.id;
            IF NEW.deleted_at IS NULL AND NEW.image_info IS NOT NULL
               AND JSON_VALID(NEW.image_info) AND JSON_TYPE(NEW.image_info) = 'ARRAY' THEN
                INSERT INTO chunk_images (
                    chunk_id, image_index, tenant_id, knowledge_base_id, knowledge_id, chunk_type,
                    image_key, url, original_url, caption, ocr_text, attrs,
                    is_enabled, status, created_at, updated_at
                )
                SELECT NEW.id, jt.idx - 1, NEW.tenant_id, NEW.knowledge_base_id, NEW.knowledge_id,
                       COALESCE(NEW.chunk_type, ''),
                       COALESCE(NULLIF(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.url')), ''),
                                NULLIF(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.original_url')), ''),
                                CONCAT(NEW.id, '#', jt.idx - 1)),
                       COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.url')), ''),
                       COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.original_url')), ''),
                       COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.caption')), ''),
                       COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.ocr_text')), ''),
                       CASE WHEN JSON_TYPE(JSON_EXTRACT(jt.img, '$.attrs.attrs')) = 'OBJECT'
                            THEN JSON_EXTRACT(jt.img, '$.attrs.attrs') ELSE JSON_OBJECT() END,
                       NEW.is_enabled, COALESCE(NEW.status, 0), NEW.created_at, NEW.updated_at
                FROM JSON_TABLE(NEW.image_info, '$[*]' COLUMNS (
                    idx FOR ORDINALITY,
                    img JSON PATH '$'
                )) AS jt
                WHERE JSON_TYPE(jt.img) = 'OBJECT';
            END IF;
        END IF;
    END IF;
END;

CREATE TRIGGER trg_chunk_images_delete AFTER DELETE ON chunks FOR EACH ROW
BEGIN
    IF OLD.image_info LIKE '[%' THEN
        DELETE FROM chunk_images WHERE chunk_id = OLD.id;
    END IF;
END;

CREATE TRIGGER trigger_mcp_services_updated_at BEFORE UPDATE ON mcp_services FOR EACH ROW
BEGIN
    SET NEW.updated_at = CURRENT_TIMESTAMP(6);
END;
