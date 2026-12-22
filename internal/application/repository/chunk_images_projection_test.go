package repository

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// MySQL/GoldenDB have no triggers for chunk_images: the repository maintains
// the projection itself. These tests run against a disposable MySQL 8.0
// database when WEKNORA_REPOSITORY_TEST_MYSQL_DSN is set. The DSN needs
// multiStatements=true so the baseline migration can be executed:
//
//	WEKNORA_REPOSITORY_TEST_MYSQL_DSN='root:pass@tcp(127.0.0.1:3306)/weknora_test?charset=utf8mb4&collation=utf8mb4_bin&parseTime=True&loc=UTC&multiStatements=true'
func mysqlProjectionTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("WEKNORA_REPOSITORY_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set WEKNORA_REPOSITORY_TEST_MYSQL_DSN to run the MySQL chunk_images projection tests")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	var existing int64
	require.NoError(t, db.Raw(
		"SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'chunks'",
	).Scan(&existing).Error)
	if existing == 0 {
		raw, err := os.ReadFile("../../../migrations/mysql/000000_init.up.sql")
		require.NoError(t, err)
		require.NoError(t, db.Exec(string(raw)).Error)
	}
	var triggers int64
	require.NoError(t, db.Raw(
		"SELECT COUNT(*) FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA = DATABASE()",
	).Scan(&triggers).Error)
	require.Zero(t, triggers, "MySQL migrations must not create triggers")
	return db
}

func projectionImage(url, caption, ocrText string, attrs map[string]any) string {
	entry := map[string]any{"url": url, "original_url": url, "caption": caption, "ocr_text": ocrText}
	if attrs != nil {
		entry["attrs"] = map[string]any{"schema": "attrs/2", "attrs": attrs}
	}
	raw, _ := json.Marshal([]map[string]any{entry})
	return string(raw)
}

func projectionRows(t *testing.T, db *gorm.DB, chunkID string) []types.ImageAssetRow {
	t.Helper()
	var rows []types.ImageAssetRow
	require.NoError(t, db.Raw(
		"SELECT chunk_id, knowledge_id, chunk_type, is_enabled, status, created_at, updated_at, "+
			"image_index, url, original_url, caption, ocr_text, CAST(attrs AS CHAR) AS attrs_json "+
			"FROM chunk_images WHERE chunk_id = ? ORDER BY image_index", chunkID,
	).Scan(&rows).Error)
	return rows
}

func newProjectionChunk(tenantID uint64, kbID, knowledgeID, chunkType string, now time.Time) *types.Chunk {
	return &types.Chunk{
		ID:              uuid.NewString(),
		TenantID:        tenantID,
		KnowledgeBaseID: kbID,
		KnowledgeID:     knowledgeID,
		Content:         "body",
		ChunkType:       chunkType,
		IsEnabled:       true,
		Status:          int(types.ChunkStatusIndexed),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

func TestChunkImagesProjectionMySQL(t *testing.T) {
	db := mysqlProjectionTestDB(t)
	ctx := context.Background()
	repo := NewChunkRepository(db)
	const tenantID = uint64(4242)

	now := time.Now().UTC().Truncate(time.Microsecond)
	kbID := uuid.NewString()
	knowledgeID := uuid.NewString()
	chunk := newProjectionChunk(tenantID, kbID, knowledgeID, types.ChunkTypeText, now)
	chunk.ImageInfo = projectionImage("local://a.png", "caption-a", "ocr-a", map[string]any{"color": "red"})
	chunk.IndexStatus = "ready"

	// Insert projects the image_info array.
	require.NoError(t, repo.CreateChunks(ctx, []*types.Chunk{chunk}))
	rows := projectionRows(t, db, chunk.ID)
	require.Len(t, rows, 1)
	require.Equal(t, "local://a.png", rows[0].URL)
	require.Equal(t, "caption-a", rows[0].Caption)
	require.Equal(t, "ocr-a", rows[0].OCRText)
	require.Contains(t, rows[0].AttrsJSON, `"color"`)
	require.True(t, rows[0].IsEnabled)

	// A field-only update patches the copied columns in place, including updated_at.
	require.NoError(t, repo.UpdateChunkFieldsByIDs(ctx, tenantID, []string{chunk.ID},
		map[string]interface{}{"is_enabled": false, "status": int(types.ChunkStatusStored)}))
	rows = projectionRows(t, db, chunk.ID)
	require.Len(t, rows, 1)
	require.False(t, rows[0].IsEnabled)
	require.Equal(t, int(types.ChunkStatusStored), rows[0].Status)
	var stored types.Chunk
	require.NoError(t, db.Where("id = ?", chunk.ID).Take(&stored).Error)
	require.True(t, rows[0].UpdatedAt.Equal(stored.UpdatedAt), "patch must copy updated_at")

	// Updating image_info replaces the projection rows.
	require.NoError(t, repo.UpdateChunkFieldsByIDs(ctx, tenantID, []string{chunk.ID},
		map[string]interface{}{"image_info": projectionImage("local://b.png", "caption-b", "ocr-b", nil)}))
	rows = projectionRows(t, db, chunk.ID)
	require.Len(t, rows, 1)
	require.Equal(t, "local://b.png", rows[0].URL)
	require.Equal(t, "caption-b", rows[0].Caption)

	// Clearing image_info removes the projection.
	require.NoError(t, repo.UpdateChunkFieldsByIDs(ctx, tenantID, []string{chunk.ID},
		map[string]interface{}{"image_info": ""}))
	require.Empty(t, projectionRows(t, db, chunk.ID))

	// Restore an image and exercise UpdateChunks (patch path).
	require.NoError(t, repo.UpdateChunk(ctx, &types.Chunk{
		ID: chunk.ID, TenantID: tenantID, KnowledgeBaseID: kbID, KnowledgeID: knowledgeID,
		Content: "body", ChunkType: types.ChunkTypeText, IsEnabled: true,
		Status: int(types.ChunkStatusIndexed), IndexStatus: "ready",
		ImageInfo: projectionImage("local://c.png", "caption-c", "ocr-c", nil),
		CreatedAt: now, UpdatedAt: now,
	}))
	require.Len(t, projectionRows(t, db, chunk.ID), 1)
	updated := *chunk
	updated.Content = "edited"
	updated.IsEnabled = false
	updated.Status = int(types.ChunkStatusStored)
	require.NoError(t, repo.UpdateChunks(ctx, []*types.Chunk{&updated}))
	rows = projectionRows(t, db, chunk.ID)
	require.Len(t, rows, 1)
	require.False(t, rows[0].IsEnabled)
	require.Equal(t, int(types.ChunkStatusStored), rows[0].Status)

	// Moving the document rebuilds the scope columns.
	targetKB := uuid.NewString()
	require.NoError(t, repo.MoveChunksByKnowledgeID(ctx, tenantID, knowledgeID, targetKB))
	rows = projectionRows(t, db, chunk.ID)
	require.Len(t, rows, 1)
	var movedKB string
	require.NoError(t, db.Raw("SELECT knowledge_base_id FROM chunk_images WHERE chunk_id = ?", chunk.ID).Scan(&movedKB).Error)
	require.Equal(t, targetKB, movedKB)

	// Editing an image OCR chunk rewrites every copy and its projection.
	imgChunk := newProjectionChunk(tenantID, targetKB, knowledgeID, types.ChunkTypeImageOCR, now)
	imgChunk.ImageInfo = projectionImage("local://d.png", "old caption", "old ocr", nil)
	imgChunk.IndexStatus = "ready"
	copyChunk := newProjectionChunk(tenantID, targetKB, knowledgeID, types.ChunkTypeImageCaption, now)
	copyChunk.ImageInfo = projectionImage("local://d.png", "old caption", "old ocr", nil)
	copyChunk.IndexStatus = "ready"
	require.NoError(t, repo.CreateChunks(ctx, []*types.Chunk{imgChunk, copyChunk}))

	editedInfo := projectionImage("local://d.png", "old caption", "new ocr", nil)
	revision := &types.ChunkRevision{
		ID: uuid.NewString(), TenantID: tenantID, KnowledgeBaseID: targetKB, KnowledgeID: knowledgeID,
		ChunkID: imgChunk.ID, Revision: 1, Content: "old ocr", IsEnabled: true,
		EditorID: "tester", EditSource: "manual", EditedAt: now,
	}
	imgChunk.Content = "new ocr"
	imgChunk.ImageInfo = editedInfo
	imgChunk.ContentRevision = 1
	imgChunk.UpdatedAt = now.Add(time.Minute)
	require.NoError(t, repo.SaveChunkRevision(ctx, imgChunk, revision, 0))
	for _, id := range []string{imgChunk.ID, copyChunk.ID} {
		rows = projectionRows(t, db, id)
		require.Len(t, rows, 1)
		require.Equal(t, "new ocr", rows[0].OCRText, "copy projection must follow the edit")
	}

	// Soft delete removes the projection.
	require.NoError(t, repo.DeleteChunk(ctx, tenantID, imgChunk.ID))
	require.Empty(t, projectionRows(t, db, imgChunk.ID))

	// Bulk delete by knowledge removes the remaining projections.
	require.NoError(t, repo.DeleteByKnowledgeList(ctx, tenantID, []string{knowledgeID}))
	require.Empty(t, projectionRows(t, db, copyChunk.ID))
	require.Empty(t, projectionRows(t, db, chunk.ID))
}

func TestChunkImagesProjectionScopedWritesMySQL(t *testing.T) {
	db := mysqlProjectionTestDB(t)
	ctx := context.Background()
	repo := NewChunkRepository(db)
	const tenantID = uint64(4243)

	now := time.Now().UTC().Truncate(time.Microsecond)
	kbID := uuid.NewString()

	// Tag-wide FAQ update patches the projection of exactly the updated rows.
	faqA := newProjectionChunk(tenantID, kbID, uuid.NewString(), types.ChunkTypeFAQ, now)
	faqA.TagID = "tag-a"
	faqA.ImageInfo = projectionImage("local://faq-a.png", "faq-a", "faq-a", nil)
	faqB := newProjectionChunk(tenantID, kbID, uuid.NewString(), types.ChunkTypeFAQ, now)
	faqB.TagID = "tag-a"
	faqB.ImageInfo = projectionImage("local://faq-b.png", "faq-b", "faq-b", nil)
	require.NoError(t, repo.CreateChunks(ctx, []*types.Chunk{faqA, faqB}))

	disabled := false
	newTag := "tag-b"
	affected, err := repo.UpdateChunkFieldsByTagID(ctx, tenantID, kbID, "tag-a", &disabled, 0, 0, &newTag, nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{faqA.ID, faqB.ID}, affected)
	for _, id := range affected {
		rows := projectionRows(t, db, id)
		require.Len(t, rows, 1)
		require.False(t, rows[0].IsEnabled)
		var storedChunk types.Chunk
		require.NoError(t, db.Where("id = ?", id).Take(&storedChunk).Error)
		require.False(t, storedChunk.IsEnabled)
		require.Equal(t, "tag-b", storedChunk.TagID)
	}

	// Flag-only updates go through the same locked ID set and gorm.Expr flags.
	flagAffected, err := repo.UpdateChunkFieldsByTagID(ctx, tenantID, kbID, "tag-b", nil,
		0, types.ChunkFlagRecommended, nil, nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{faqA.ID, faqB.ID}, flagAffected)
	for _, id := range flagAffected {
		var flagged types.Chunk
		require.NoError(t, db.Where("id = ?", id).Take(&flagged).Error)
		require.Equal(t, types.ChunkFlags(0), flagged.Flags)
	}
	flagAffected, err = repo.UpdateChunkFieldsByTagID(ctx, tenantID, kbID, "tag-b", nil,
		types.ChunkFlagRecommended, 0, nil, nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{faqA.ID, faqB.ID}, flagAffected)
	for _, id := range flagAffected {
		var flagged types.Chunk
		require.NoError(t, db.Where("id = ?", id).Take(&flagged).Error)
		require.Equal(t, types.ChunkFlagRecommended, flagged.Flags)
	}

	// Unindexed (stored) chunks are read and deleted in the same transaction.
	storedChunk := newProjectionChunk(tenantID, kbID, uuid.NewString(), types.ChunkTypeText, now)
	storedChunk.Status = int(types.ChunkStatusStored)
	storedChunk.ImageInfo = projectionImage("local://stored.png", "stored", "stored", nil)
	require.NoError(t, repo.CreateChunks(ctx, []*types.Chunk{storedChunk}))
	deleted, err := repo.DeleteUnindexedChunks(ctx, tenantID, storedChunk.KnowledgeID)
	require.NoError(t, err)
	require.Len(t, deleted, 1)
	require.Equal(t, storedChunk.ID, deleted[0].ID)
	require.Empty(t, projectionRows(t, db, storedChunk.ID))

	// Deleting by knowledge removes the projection of every captured chunk.
	knowledgeID := uuid.NewString()
	other := newProjectionChunk(tenantID, kbID, knowledgeID, types.ChunkTypeText, now)
	other.ImageInfo = projectionImage("local://other.png", "other", "other", nil)
	require.NoError(t, repo.CreateChunks(ctx, []*types.Chunk{other}))
	require.NoError(t, repo.DeleteChunksByKnowledgeID(ctx, tenantID, knowledgeID))
	require.Empty(t, projectionRows(t, db, other.ID))

	// A delete issued with the wrong tenant leaves both the chunk and its
	// projection untouched.
	foreign := newProjectionChunk(tenantID, kbID, uuid.NewString(), types.ChunkTypeText, now)
	foreign.ImageInfo = projectionImage("local://foreign.png", "foreign", "foreign", nil)
	require.NoError(t, repo.CreateChunks(ctx, []*types.Chunk{foreign}))
	require.NoError(t, repo.DeleteChunk(ctx, tenantID+1, foreign.ID))
	require.Len(t, projectionRows(t, db, foreign.ID), 1)
	require.NoError(t, repo.DeleteChunks(ctx, tenantID+1, []string{foreign.ID}))
	require.Len(t, projectionRows(t, db, foreign.ID), 1)
	var stillLive types.Chunk
	require.NoError(t, db.Where("id = ?", foreign.ID).Take(&stillLive).Error)

	// Projection replace/patch are tenant-scoped too: wrong-tenant updates
	// leave the chunk and its projection untouched.
	require.NoError(t, repo.UpdateChunkFieldsByIDs(ctx, tenantID+1, []string{foreign.ID},
		map[string]interface{}{"image_info": projectionImage("local://hijack.png", "hijack", "hijack", nil)}))
	rows := projectionRows(t, db, foreign.ID)
	require.Len(t, rows, 1)
	require.Equal(t, "local://foreign.png", rows[0].URL)
	require.NoError(t, repo.UpdateChunkFieldsByIDs(ctx, tenantID+1, []string{foreign.ID},
		map[string]interface{}{"is_enabled": false}))
	rows = projectionRows(t, db, foreign.ID)
	require.Len(t, rows, 1)
	require.True(t, rows[0].IsEnabled)
	require.NoError(t, repo.UpdateChunkFlagsBatch(ctx, tenantID+1, kbID,
		nil, map[string]types.ChunkFlags{foreign.ID: types.ChunkFlagRecommended}))
	var untouched types.Chunk
	require.NoError(t, db.Where("id = ?", foreign.ID).Take(&untouched).Error)
	require.True(t, untouched.IsEnabled)
	require.Equal(t, types.ChunkFlagRecommended, untouched.Flags)
}
