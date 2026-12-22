package repository

import (
	"strings"

	"github.com/Tencent/WeKnora/internal/database/dialect"
	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/gorm"
)

// chunk_images is the image-gallery projection of chunks.image_info.
// PostgreSQL and SQLite keep it in step with database triggers
// (migrations/versioned/000113, migrations/sqlite/000032). GoldenDB/MySQL
// deployments may not allow CREATE TRIGGER (binary logging on with
// log_bin_trust_function_creators=0), so on MySQL the chunk write paths
// maintain the projection here, inside the same transaction as the chunk
// write. Every helper is a no-op on other dialects, which keeps call sites
// uniform.
//
// Every helper scopes its writes to the owning tenant (chunk_images.tenant_id
// and chunks.tenant_id), so a caller passing chunk IDs of another tenant
// updates zero chunks and touches zero projection rows.
//
// Write order is always chunks first, chunk_images second, so concurrent
// writers acquire locks in the same order. Any new write path to chunks must
// call one of these helpers; direct SQL outside the repository will not be
// projected.

const chunkImagesBatchSize = 1000

// withChunkImagesTx runs fn inside a transaction on MySQL, where the
// projection must commit atomically with the chunk write. On other dialects
// triggers maintain the projection inside the same statement, so the helpers
// are no-ops and wrapping a single chunk write in a transaction would only add
// an extra round trip.
func withChunkImagesTx(db *gorm.DB, fn func(tx *gorm.DB) error) error {
	if !dialect.IsMySQL(db) {
		return fn(db)
	}
	return db.Transaction(fn)
}

// chunkIDsByTenant groups non-empty chunk IDs by their tenant, preserving the
// order in which tenants first appear.
func chunkIDsByTenant(chunks []*types.Chunk) ([]uint64, map[uint64][]string) {
	tenants := make([]uint64, 0, 1)
	idsByTenant := make(map[uint64][]string)
	for _, chunk := range chunks {
		if chunk == nil || chunk.ID == "" {
			continue
		}
		if _, ok := idsByTenant[chunk.TenantID]; !ok {
			tenants = append(tenants, chunk.TenantID)
		}
		idsByTenant[chunk.TenantID] = append(idsByTenant[chunk.TenantID], chunk.ID)
	}
	return tenants, idsByTenant
}

// chunkImagesReplaceByTenant rebuilds the projections of a chunk slice grouped
// by each chunk's own tenant.
func chunkImagesReplaceByTenant(tx *gorm.DB, chunks []*types.Chunk) error {
	if !dialect.IsMySQL(tx) {
		return nil
	}
	tenants, idsByTenant := chunkIDsByTenant(chunks)
	for _, tenantID := range tenants {
		if err := chunkImagesReplace(tx, tenantID, idsByTenant[tenantID]); err != nil {
			return err
		}
	}
	return nil
}

// chunkImagesPatchByTenant patches the projections of a chunk slice grouped by
// each chunk's own tenant.
func chunkImagesPatchByTenant(tx *gorm.DB, chunks []*types.Chunk) error {
	if !dialect.IsMySQL(tx) {
		return nil
	}
	tenants, idsByTenant := chunkIDsByTenant(chunks)
	for _, tenantID := range tenants {
		if err := chunkImagesPatch(tx, tenantID, idsByTenant[tenantID]); err != nil {
			return err
		}
	}
	return nil
}

// sqlInPlaceholders returns n comma-separated bind placeholders.
func sqlInPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

// chunkImagesReplace rebuilds the projection rows of chunkIDs owned by
// tenantID from the authoritative chunks rows. It always deletes the old rows
// first, so a chunk that was soft-deleted, hard-deleted, cleared its image_info
// or stopped carrying an array loses its projection too.
func chunkImagesReplace(tx *gorm.DB, tenantID uint64, chunkIDs []string) error {
	if !dialect.IsMySQL(tx) || len(chunkIDs) == 0 {
		return nil
	}
	for start := 0; start < len(chunkIDs); start += chunkImagesBatchSize {
		end := start + chunkImagesBatchSize
		if end > len(chunkIDs) {
			end = len(chunkIDs)
		}
		batch := chunkIDs[start:end]
		if err := chunkImagesDelete(tx, tenantID, batch); err != nil {
			return err
		}
		if err := chunkImagesInsertFromChunks(tx, tenantID, batch); err != nil {
			return err
		}
	}
	return nil
}

// chunkImagesPatch refreshes the columns the projection copies from chunks
// (is_enabled, status, created_at, updated_at) without touching image_info or
// scope columns. It is used by write paths that cannot change image_info,
// tenant/knowledge scope, chunk_type or deleted_at. Chunks that are no longer
// live lose their projection rows instead of being patched.
func chunkImagesPatch(tx *gorm.DB, tenantID uint64, chunkIDs []string) error {
	if !dialect.IsMySQL(tx) || len(chunkIDs) == 0 {
		return nil
	}
	for start := 0; start < len(chunkIDs); start += chunkImagesBatchSize {
		end := start + chunkImagesBatchSize
		if end > len(chunkIDs) {
			end = len(chunkIDs)
		}
		batch := chunkIDs[start:end]
		args := make([]any, 0, len(batch)+1)
		for _, id := range batch {
			args = append(args, id)
		}
		args = append(args, tenantID)
		in := sqlInPlaceholders(len(batch))
		if err := tx.Exec(
			"DELETE i FROM chunk_images i INNER JOIN chunks c ON c.id = i.chunk_id "+
				"WHERE c.id IN ("+in+") AND c.tenant_id = ? AND c.deleted_at IS NOT NULL",
			args...,
		).Error; err != nil {
			return err
		}
		if err := tx.Exec(
			"UPDATE chunk_images i INNER JOIN chunks c ON c.id = i.chunk_id "+
				"SET i.is_enabled = c.is_enabled, i.status = COALESCE(c.status, 0), "+
				"i.created_at = c.created_at, i.updated_at = c.updated_at "+
				"WHERE c.id IN ("+in+") AND c.tenant_id = ? AND c.deleted_at IS NULL AND c.image_info LIKE '[%'",
			args...,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

// chunkImagesDelete removes the projection rows of chunkIDs owned by tenantID.
// The tenant predicate keeps a wrong-tenant caller (whose chunks delete matched
// no rows) from deleting another tenant's projection.
func chunkImagesDelete(tx *gorm.DB, tenantID uint64, chunkIDs []string) error {
	if !dialect.IsMySQL(tx) || len(chunkIDs) == 0 {
		return nil
	}
	for start := 0; start < len(chunkIDs); start += chunkImagesBatchSize {
		end := start + chunkImagesBatchSize
		if end > len(chunkIDs) {
			end = len(chunkIDs)
		}
		batch := chunkIDs[start:end]
		args := make([]any, 0, len(batch)+1)
		args = append(args, tenantID)
		for _, id := range batch {
			args = append(args, id)
		}
		if err := tx.Exec(
			"DELETE FROM chunk_images WHERE tenant_id = ? AND chunk_id IN ("+sqlInPlaceholders(len(batch))+")",
			args...,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

// chunkImagesInsertFromChunks projects the live, array-valued image_info of
// the listed chunks owned by tenantID. The expressions mirror the PostgreSQL
// trigger definition (migrations/versioned/000113) field by field, which is
// also what the removed MySQL triggers projected. The CASE feeds JSON_TABLE a
// valid document even for malformed or non-array image_info, so one bad row
// cannot fail the write.
func chunkImagesInsertFromChunks(tx *gorm.DB, tenantID uint64, chunkIDs []string) error {
	args := make([]any, 0, len(chunkIDs)+1)
	for _, id := range chunkIDs {
		args = append(args, id)
	}
	args = append(args, tenantID)
	sql := `
INSERT INTO chunk_images (
	chunk_id, image_index, tenant_id, knowledge_base_id, knowledge_id, chunk_type,
	image_key, url, original_url, caption, ocr_text, attrs,
	is_enabled, status, created_at, updated_at
)
SELECT c.id, jt.idx - 1, c.tenant_id, c.knowledge_base_id, c.knowledge_id,
	COALESCE(c.chunk_type, ''),
	COALESCE(NULLIF(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.url')), ''),
	         NULLIF(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.original_url')), ''),
	         CONCAT(c.id, '#', jt.idx - 1)),
	COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.url')), ''),
	COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.original_url')), ''),
	COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.caption')), ''),
	COALESCE(JSON_UNQUOTE(JSON_EXTRACT(jt.img, '$.ocr_text')), ''),
	CASE WHEN JSON_TYPE(JSON_EXTRACT(jt.img, '$.attrs.attrs')) = 'OBJECT'
	     THEN JSON_EXTRACT(jt.img, '$.attrs.attrs') ELSE JSON_OBJECT() END,
	c.is_enabled, COALESCE(c.status, 0), c.created_at, c.updated_at
FROM chunks c
INNER JOIN JSON_TABLE(
	CASE WHEN c.image_info LIKE '[%' AND JSON_VALID(c.image_info)
	          AND JSON_TYPE(c.image_info) = 'ARRAY'
	     THEN c.image_info ELSE JSON_ARRAY() END,
	'$[*]' COLUMNS (idx FOR ORDINALITY, img JSON PATH '$')
) AS jt
WHERE c.id IN (` + sqlInPlaceholders(len(chunkIDs)) + `)
	AND c.tenant_id = ?
	AND c.deleted_at IS NULL
	AND JSON_TYPE(jt.img) = 'OBJECT'`
	return tx.Exec(sql, args...).Error
}

// chunkFieldsRequireImageReplace reports whether an UpdateChunkFieldsByIDs
// column map can change image_info, scope columns or soft deletion. Unknown
// columns take the conservative replace path; only columns that cannot affect
// the projection besides the patchable ones are patched in place.
func chunkFieldsRequireImageReplace(fields map[string]interface{}) bool {
	for column := range fields {
		switch strings.ToLower(column) {
		case "is_enabled", "status", "created_at", "updated_at",
			"content", "source_content", "source_locators", "content_revision",
			"metadata", "index_status", "flags", "tag_id", "last_editor_id", "content_hash":
			// Patchable projection columns or columns the projection ignores.
		default:
			return true
		}
	}
	return false
}
