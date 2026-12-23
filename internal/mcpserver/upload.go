package mcpserver

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/application/access"
	"github.com/Tencent/WeKnora/internal/application/service"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/Tencent/WeKnora/internal/types"
	secutils "github.com/Tencent/WeKnora/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/redis/go-redis/v9"
)

const (
	uploadSessionKeyPrefix = "weknora:mcp:upload:"
	uploadSessionTTL       = 15 * time.Minute
	// Multipart framing adds a small amount of overhead on top of the file
	// itself; the file part is still checked against the exact MAX_FILE_SIZE.
	uploadMultipartOverhead = 1 << 20
	uploadMultipartMemory   = 8 << 20
	uploadBodyMemory        = 1 << 20
)

var (
	errUploadTooLarge = errors.New("file exceeds the maximum upload size")
	errUploadEmpty    = errors.New("uploaded file is empty")
)

// uploadSessionTakeScript atomically checks the capability token and consumes
// the session, so a wrong token never burns the session and two concurrent
// PUTs cannot both succeed. GETDEL is Redis 6.2+, while the Lua form works on
// every Redis version WeKnora supports.
var uploadSessionTakeScript = redis.NewScript(`
local value = redis.call("GET", KEYS[1])
if not value then
  return false
end
local ok, session = pcall(cjson.decode, value)
if not ok or type(session) ~= "table" or session.token_hash ~= ARGV[1] then
  return false
end
redis.call("DEL", KEYS[1])
return value
`)

type documentUploadSession struct {
	ID              string    `json:"id"`
	EndpointID      string    `json:"endpoint_id"`
	TenantID        uint64    `json:"tenant_id"`
	KnowledgeBaseID string    `json:"knowledge_base_id"`
	FileName        string    `json:"file_name"`
	MaxBytes        int64     `json:"max_bytes"`
	ExpiresAt       time.Time `json:"expires_at"`
	// TokenHash is the SHA-256 of the one-time upload token returned to the
	// caller. The token itself is never stored, so a Redis snapshot or a log
	// leak of the session cannot be replayed as an upload credential.
	TokenHash string `json:"token_hash"`
}

func prepareDocumentUploadTool() mcp.Tool {
	return mcp.NewTool(types.MCPEndpointToolPrepareDocumentUpload,
		mcp.WithDescription("Prepare a one-time HTTP upload URL for importing a local file "+
			"into a knowledge base. "+
			"Call this tool with the knowledge base ID or name and the file name. "+
			"The file_name may include a relative folder path such as \"docs/report.pdf\" "+
			"to preserve the folder hierarchy. "+
			"Then send the raw file bytes via HTTP PUT to the returned upload_url, "+
			"using the returned upload_token as the Bearer token "+
			"(\"Authorization: Bearer <upload_token>\"). "+
			"The document is created automatically and indexed asynchronously."),
		mcp.WithString("knowledge_base_id", mcp.Required(), mcp.Description("Knowledge base id or exact name")),
		mcp.WithString("file_name", mcp.Required(), mcp.Description("File name including its extension, e.g. "+
			"\"report.pdf\"; may be folder-qualified (\"docs/report.pdf\")")),
		mcp.WithNumber("size_bytes", mcp.Description("Optional file size in bytes; rejected early when it exceeds "+
			"the workspace upload limit")),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
	)
}

func (s *Server) handlePrepareDocumentUpload(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	ep, err := endpointFromContext(ctx)
	if err != nil {
		return mcp.NewToolResultError("unauthorized"), nil
	}
	selector, err := req.RequireString("knowledge_base_id")
	if err != nil {
		return mcp.NewToolResultError("knowledge_base_id is required"), nil
	}
	rawName := strings.TrimSpace(req.GetString("file_name", ""))
	if rawName == "" {
		return mcp.NewToolResultError("file_name is required"), nil
	}
	if strings.ContainsRune(rawName, '\x00') {
		return mcp.NewToolResultError("file_name contains invalid characters"), nil
	}
	folderPath, baseName := types.SplitKnowledgeRelativePath(rawName)
	if baseName == "" || baseName == "." || baseName == ".." {
		return mcp.NewToolResultError("file_name must include a file name"), nil
	}
	if _, ok := secutils.ValidateInput(baseName); !ok {
		return mcp.NewToolResultError("file_name contains invalid characters"), nil
	}
	if folderPath != "" {
		if _, ok := secutils.ValidateInput(folderPath); !ok {
			return mcp.NewToolResultError("file_name folder path contains invalid characters"), nil
		}
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(baseName)), ".")
	if ext == "" || !secutils.IsSupportedImportExtension(ext) {
		return mcp.NewToolResultErrorf("unsupported file type %q; supported extensions: %s; skip this file and report it to the user",
			ext, strings.Join(secutils.SupportedImportExtensions(), ", ")), nil
	}
	maxBytes := secutils.GetMaxFileSize()
	if _, supplied := req.GetArguments()["size_bytes"]; supplied {
		size := req.GetInt("size_bytes", 0)
		if size <= 0 {
			return mcp.NewToolResultError("size_bytes must be a positive integer"), nil
		}
		if int64(size) > maxBytes {
			return mcp.NewToolResultErrorf("file is %d bytes, exceeding the %d MB upload limit",
				size, secutils.GetMaxFileSizeMB()), nil
		}
	}
	kbs, err := s.selectKnowledgeBases(ctx, ep, []string{selector})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	kb := kbs[0]
	if kb.Type == types.KnowledgeBaseTypeFAQ {
		return mcp.NewToolResultError("FAQ knowledge bases do not accept file uploads"), nil
	}
	scoped, err := s.scopedKBContext(ctx, kb, types.OrgRoleEditor)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if err := access.RequireKBWrite(scoped, kb); err != nil {
		return mcp.NewToolResultError("this endpoint is not allowed to write to knowledge base " + kb.ID), nil
	}
	uploadToken := newUploadToken()
	sess := documentUploadSession{
		ID:              newUploadID(),
		EndpointID:      ep.ID,
		TenantID:        ep.TenantID,
		KnowledgeBaseID: kb.ID,
		FileName:        rawName,
		MaxBytes:        maxBytes,
		ExpiresAt:       time.Now().Add(uploadSessionTTL),
		TokenHash:       hashUploadToken(uploadToken),
	}
	if err := s.putUploadSession(ctx, sess); err != nil {
		logger.Errorf(ctx, "[MCP] failed to create upload session for endpoint %s: %v", ep.ID, err)
		return mcp.NewToolResultError("failed to create upload session"), nil
	}
	return jsonResult(map[string]any{
		"upload_id":          sess.ID,
		"upload_url":         mcpUploadURL(ctx, ep.ID, sess.ID),
		"upload_token":       uploadToken,
		"method":             http.MethodPut,
		"knowledge_base_id":  kb.ID,
		"file_name":          sess.FileName,
		"max_bytes":          sess.MaxBytes,
		"expires_at":         sess.ExpiresAt.UTC().Format(time.RFC3339),
		"expires_in_seconds": int(uploadSessionTTL / time.Second),
		"content_types":      []string{"application/octet-stream", "multipart/form-data"},
		"authorization":      "Authorization: Bearer <upload_token>",
		"instructions": "PUT the raw file bytes (or multipart/form-data with a 'file' field) to upload_url with " +
			"-H \"Authorization: Bearer <upload_token>\" (or X-Upload-Token: <upload_token>), using the " +
			"upload_token from this result. the upload URL is single-use, " +
			"expires at expires_at and needs nothing beyond upload_token. The document is created and indexed " +
			"asynchronously once the upload completes.",
	})
}

// UploadHandler serves PUT /mcp/:endpoint_id/uploads/:upload_id. The route is
// intentionally outside middleware.MCPEndpointAuth: MCP harnesses keep the
// endpoint bearer token in their own MCP configuration and do not expose it to
// the model or its shell, so a client cannot reuse that token for a separate
// HTTP request. Instead prepare_document_upload returns a one-time
// upload_token bound to this endpoint, workspace and knowledge base; the
// handler verifies that capability token, loads the endpoint itself, then
// attaches the same session MCPEndpointAuth would attach so
// CreateKnowledgeFromFile runs under the endpoint's scope and the workspace's
// tenant.
func (s *Server) UploadHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		endpointID := strings.TrimSpace(c.Param("endpoint_id"))
		uploadID := strings.TrimSpace(c.Param("upload_id"))
		token := extractUploadToken(c)
		if token == "" {
			writeUploadError(c, http.StatusUnauthorized, "missing upload token")
			return
		}
		if s.endpointRepo == nil || s.tenantService == nil {
			writeUploadError(c, http.StatusServiceUnavailable, "upload authentication is unavailable")
			return
		}
		ep, err := s.endpointRepo.GetByID(ctx, endpointID)
		if err != nil {
			logger.Errorf(ctx, "[MCP] failed to load endpoint %s for upload: %v", endpointID, err)
			writeUploadError(c, http.StatusInternalServerError, "failed to load MCP endpoint")
			return
		}
		if ep == nil {
			writeUploadError(c, http.StatusNotFound, "upload session not found, expired or already used")
			return
		}
		if !ep.Enabled {
			writeUploadError(c, http.StatusForbidden, "mcp endpoint disabled")
			return
		}
		tenant, err := s.tenantService.GetTenantByID(ctx, ep.TenantID)
		if err != nil || tenant == nil {
			writeUploadError(c, http.StatusInternalServerError, "workspace unavailable")
			return
		}
		if strings.EqualFold(tenant.Status, "inactive") || strings.EqualFold(tenant.Status, "disabled") {
			writeUploadError(c, http.StatusForbidden, "workspace inactive")
			return
		}
		if !ep.HasTool(types.MCPEndpointToolPrepareDocumentUpload) {
			writeUploadError(c, http.StatusForbidden, "prepare_document_upload is not enabled on this endpoint")
			return
		}
		if s.limiter != nil && !s.limiter.Allow(ctx, ep.ID, ep.RateLimitPerMinute) {
			writeUploadError(c, http.StatusTooManyRequests, "rate limit exceeded for this endpoint, retry shortly")
			return
		}
		if s.knowledgeService == nil {
			writeUploadError(c, http.StatusServiceUnavailable, "knowledge service is unavailable")
			return
		}
		sess, err := s.claimUploadSession(ctx, uploadID, token)
		if err != nil {
			logger.Errorf(ctx, "[MCP] failed to read upload session %s: %v", uploadID, err)
			writeUploadError(c, http.StatusInternalServerError, "failed to read upload session")
			return
		}
		if sess == nil {
			writeUploadError(c, http.StatusNotFound, "upload session not found, expired or already used")
			return
		}
		if sess.EndpointID != ep.ID || sess.TenantID != ep.TenantID {
			s.restoreUploadSession(ctx, sess)
			writeUploadError(c, http.StatusForbidden, "upload session does not belong to this endpoint")
			return
		}
		middleware.ApplyMCPEndpointSession(c, ep, tenant)
		ctx = c.Request.Context()
		kbs, err := s.selectKnowledgeBases(ctx, ep, []string{sess.KnowledgeBaseID})
		if err != nil {
			s.restoreUploadSession(ctx, sess)
			writeUploadError(c, http.StatusForbidden, err.Error())
			return
		}
		kb := kbs[0]
		scoped, err := s.scopedKBContext(ctx, kb, types.OrgRoleEditor)
		if err != nil {
			s.restoreUploadSession(ctx, sess)
			writeUploadError(c, http.StatusForbidden, err.Error())
			return
		}
		if err := access.RequireKBWrite(scoped, kb); err != nil {
			s.restoreUploadSession(ctx, sess)
			writeUploadError(c, http.StatusForbidden, "this endpoint is not allowed to write to knowledge base "+kb.ID)
			return
		}
		_, baseName := types.SplitKnowledgeRelativePath(sess.FileName)
		if _, ok := secutils.ValidateInput(baseName); !ok || baseName == "" {
			writeUploadError(c, http.StatusBadRequest, "invalid file_name in upload session")
			return
		}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(baseName)), ".")
		if ext == "" || !secutils.IsSupportedImportExtension(ext) {
			writeUploadError(c, http.StatusBadRequest, fmt.Sprintf("unsupported file type: %s", ext))
			return
		}
		fh, cleanup, err := readUploadFile(c, baseName, sess.MaxBytes)
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			s.restoreUploadSession(ctx, sess)
			switch {
			case errors.Is(err, errUploadTooLarge):
				writeUploadError(c, http.StatusRequestEntityTooLarge,
					fmt.Sprintf("file size must not exceed %d MB", secutils.GetMaxFileSizeMB()))
			case errors.Is(err, errUploadEmpty):
				writeUploadError(c, http.StatusBadRequest, "uploaded file is empty")
			default:
				writeUploadError(c, http.StatusBadRequest, err.Error())
			}
			return
		}
		if err := service.ValidateJSONUploadContent(baseName, fh); err != nil {
			s.restoreUploadSession(ctx, sess)
			writeAppError(c, err, http.StatusBadRequest)
			return
		}
		created, err := s.knowledgeService.CreateKnowledgeFromFile(
			scoped, kb.ID, fh, nil, nil, sess.FileName, nil, askChannel, nil,
		)
		if err != nil {
			var dup *types.DuplicateKnowledgeError
			if errors.As(err, &dup) && dup.Knowledge != nil {
				c.JSON(http.StatusConflict, gin.H{
					"success": false,
					"error":   dup.Message,
					"data": gin.H{
						"knowledge_base_id": kb.ID,
						"duplicate":         true,
						"document":          summarizeKnowledge(dup.Knowledge),
					},
				})
				return
			}
			writeAppError(c, err, http.StatusBadRequest)
			return
		}
		s.touchLastUsed(scoped, ep.ID)
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"knowledge_base_id": kb.ID,
				"document":          summarizeKnowledge(created),
				"note": "Indexing runs asynchronously; the document becomes searchable once parse_status is " +
					"completed.",
			},
		})
	}
}

func writeUploadError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"success": false, "error": message})
}

func writeAppError(c *gin.Context, err error, fallbackStatus int) {
	if appErr, ok := apperrors.IsAppError(err); ok {
		status := appErr.HTTPCode
		if status == 0 {
			status = fallbackStatus
		}
		c.JSON(status, gin.H{"success": false, "error": appErr.Message})
		return
	}
	var quotaErr *types.StorageQuotaExceededError
	if errors.As(err, &quotaErr) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": quotaErr.Error()})
		return
	}
	if errors.Is(err, service.ErrInvalidFileType) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "unsupported file type"})
		return
	}
	c.JSON(fallbackStatus, gin.H{"success": false, "error": err.Error()})
}

// readUploadFile accepts either a raw request body (Content-Type not
// multipart/form-data) or a standard multipart upload with a file part. Both
// forms are streamed to a temporary file by multipart.ReadForm, so memory use
// stays bounded regardless of the file size.
func readUploadFile(c *gin.Context, baseName string, maxBytes int64) (*multipart.FileHeader, func(), error) {
	if maxBytes <= 0 {
		maxBytes = secutils.GetMaxFileSize()
	}
	if c.Request == nil || c.Request.Body == nil {
		return nil, nil, errors.New("request body is required")
	}
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if mediaType == "multipart/form-data" {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+uploadMultipartOverhead)
		if err := c.Request.ParseMultipartForm(uploadMultipartMemory); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) || strings.Contains(err.Error(), "request body too large") {
				return nil, nil, errUploadTooLarge
			}
			return nil, nil, fmt.Errorf("invalid multipart upload: %w", err)
		}
		form := c.Request.MultipartForm
		if form == nil {
			return nil, nil, errors.New("invalid multipart upload")
		}
		cleanup := func() {
			if form != nil {
				_ = form.RemoveAll()
			}
		}
		files := form.File["file"]
		if len(files) == 0 {
			for _, v := range form.File {
				files = append(files, v...)
			}
		}
		if len(files) == 0 {
			cleanup()
			return nil, nil, errors.New(`multipart field "file" is required`)
		}
		fh := files[0]
		if fh.Size > maxBytes {
			cleanup()
			return nil, nil, errUploadTooLarge
		}
		if fh.Size == 0 {
			cleanup()
			return nil, nil, errUploadEmpty
		}
		// The session owns the display name (including any folder path), so
		// the part's filename cannot smuggle a different extension or path.
		fh.Filename = baseName
		return fh, cleanup, nil
	}
	if c.Request.ContentLength > maxBytes {
		return nil, nil, errUploadTooLarge
	}
	fh, cleanup, err := multipartFileFromBody(c.Request.Body, baseName, maxBytes)
	if err != nil {
		return nil, cleanup, err
	}
	if fh.Size > maxBytes {
		if cleanup != nil {
			cleanup()
		}
		return nil, nil, errUploadTooLarge
	}
	if fh.Size == 0 {
		if cleanup != nil {
			cleanup()
		}
		return nil, nil, errUploadEmpty
	}
	fh.Filename = baseName
	return fh, cleanup, nil
}

// multipartFileFromBody wraps a raw request body in a synthetic multipart
// stream and parses it with the standard library, yielding a
// *multipart.FileHeader backed by a temp file without buffering the file in
// memory or adding an extra copy.
func multipartFileFromBody(body io.Reader, baseName string, maxBytes int64) (*multipart.FileHeader, func(), error) {
	boundary := "weknora" + randomHex(16)
	pr, pw := io.Pipe()
	go func() {
		mw := multipart.NewWriter(pw)
		if err := mw.SetBoundary(boundary); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
			"name":     "file",
			"filename": baseName,
		}))
		header.Set("Content-Type", "application/octet-stream")
		part, err := mw.CreatePart(header)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(part, io.LimitReader(body, maxBytes+1)); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if err := mw.Close(); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()
	mr := multipart.NewReader(pr, boundary)
	form, err := mr.ReadForm(uploadBodyMemory)
	if err != nil {
		_ = pr.Close()
		return nil, nil, fmt.Errorf("invalid upload body: %w", err)
	}
	files := form.File["file"]
	if len(files) == 0 {
		_ = form.RemoveAll()
		return nil, nil, errors.New("upload body did not contain a file")
	}
	cleanup := func() { _ = form.RemoveAll() }
	return files[0], cleanup, nil
}

func newUploadID() string {
	return randomHex(32)
}

func newUploadToken() string {
	return randomHex(32)
}

func hashUploadToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func uploadTokenMatches(sess *documentUploadSession, token string) bool {
	if sess == nil || sess.TokenHash == "" || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(sess.TokenHash), []byte(hashUploadToken(token))) == 1
}

// extractUploadToken reads the capability token issued by
// prepare_document_upload. It is not the MCP endpoint token: the upload route
// authenticates the one-time session, not the endpoint bearer token.
func extractUploadToken(c *gin.Context) string {
	if auth := strings.TrimSpace(c.GetHeader("Authorization")); len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		if token := strings.TrimSpace(auth[7:]); token != "" {
			return token
		}
	}
	return strings.TrimSpace(c.GetHeader("X-Upload-Token"))
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand failure is not expected; fall back to a time-based value
		// so the caller still gets a 64-character identifier.
		return fmt.Sprintf("%064x", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func isValidUploadID(id string) bool {
	if len(id) != 64 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func (s *Server) putUploadSession(ctx context.Context, sess documentUploadSession) error {
	raw, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	if s.redisClient != nil {
		return s.redisClient.Set(ctx, uploadSessionKeyPrefix+sess.ID, raw, uploadSessionTTL).Err()
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	if s.uploads == nil {
		s.uploads = map[string]documentUploadSession{}
	}
	now := time.Now()
	for id, existing := range s.uploads {
		if now.After(existing.ExpiresAt) {
			delete(s.uploads, id)
		}
	}
	s.uploads[sess.ID] = sess
	return nil
}

// claimUploadSession atomically verifies the capability token and removes the
// session. A wrong token leaves the session in place so the legitimate holder
// can retry; a matching token wins at most once even under concurrent PUTs.
func (s *Server) claimUploadSession(ctx context.Context, id, token string) (*documentUploadSession, error) {
	if !isValidUploadID(id) || token == "" {
		return nil, nil
	}
	if s.redisClient != nil {
		res, err := uploadSessionTakeScript.Run(
			ctx, s.redisClient, []string{uploadSessionKeyPrefix + id}, hashUploadToken(token),
		).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return nil, nil
			}
			return nil, err
		}
		rawString, ok := res.(string)
		if !ok {
			return nil, nil
		}
		var sess documentUploadSession
		if err := json.Unmarshal([]byte(rawString), &sess); err != nil {
			return nil, nil
		}
		if time.Now().After(sess.ExpiresAt) {
			return nil, nil
		}
		return &sess, nil
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	sess, ok := s.uploads[id]
	if !ok {
		return nil, nil
	}
	if time.Now().After(sess.ExpiresAt) {
		delete(s.uploads, id)
		return nil, nil
	}
	if !uploadTokenMatches(&sess, token) {
		return nil, nil
	}
	delete(s.uploads, id)
	return &sess, nil
}

// restoreUploadSession puts a claimed session back when the request failed
// before anything was imported (oversized, empty or malformed body, or the
// knowledge base stopped being writable), so the caller can retry the same
// upload URL instead of calling prepare_document_upload again. The session was
// already removed, so restoring cannot race with another consumer of the same
// URL; it keeps its original expiry and token hash.
func (s *Server) restoreUploadSession(ctx context.Context, sess *documentUploadSession) {
	if sess == nil {
		return
	}
	remaining := time.Until(sess.ExpiresAt)
	if remaining <= 0 {
		return
	}
	raw, err := json.Marshal(sess)
	if err != nil {
		return
	}
	if s.redisClient != nil {
		if err := s.redisClient.Set(ctx, uploadSessionKeyPrefix+sess.ID, raw, remaining).Err(); err != nil {
			logger.Warnf(ctx, "[MCP] failed to restore upload session %s: %v", sess.ID, err)
		}
		return
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	if s.uploads == nil {
		s.uploads = map[string]documentUploadSession{}
	}
	s.uploads[sess.ID] = *sess
}

type requestOriginKey struct{}

func withHTTPRequestOrigin(ctx context.Context, r *http.Request) context.Context {
	if r == nil {
		return ctx
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := firstHeaderValue(r, "X-Forwarded-Proto"); proto != "" {
		proto = strings.ToLower(proto)
		if proto == "http" || proto == "https" {
			scheme = proto
		}
	}
	host := strings.TrimSpace(r.Host)
	if forwardedHost := firstHeaderValue(r, "X-Forwarded-Host"); forwardedHost != "" {
		host = forwardedHost
	}
	if host == "" {
		return ctx
	}
	prefix := strings.TrimRight(firstHeaderValue(r, "X-Forwarded-Prefix"), "/")
	origin := scheme + "://" + host + prefix
	return context.WithValue(ctx, requestOriginKey{}, origin)
}

func firstHeaderValue(r *http.Request, name string) string {
	value := strings.TrimSpace(r.Header.Get(name))
	if idx := strings.IndexByte(value, ','); idx >= 0 {
		value = strings.TrimSpace(value[:idx])
	}
	return value
}

func mcpUploadURL(ctx context.Context, endpointID, uploadID string) string {
	origin := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_EXTERNAL_URL")), "/")
	if origin == "" {
		if fromRequest, ok := ctx.Value(requestOriginKey{}).(string); ok {
			origin = strings.TrimRight(fromRequest, "/")
		}
	}
	path := "/mcp/" + url.PathEscape(endpointID) + "/uploads/" + url.PathEscape(uploadID)
	if origin == "" {
		return path
	}
	return origin + path
}
