package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	secutils "github.com/Tencent/WeKnora/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/mark3labs/mcp-go/mcp"
)

type uploadKnowledgeStub struct {
	interfaces.KnowledgeService
	body        []byte
	fileName    string
	customName  string
	channel     string
	tenantID    uint64
	knowledgeID string
	err         error
}

func (s *uploadKnowledgeStub) CreateKnowledgeFromFile(
	ctx context.Context, kbID string, file *multipart.FileHeader, _ map[string]string,
	_ *bool, customFileName string, _ []string, channel string, _ *types.KnowledgeProcessOverrides,
) (*types.Knowledge, error) {
	if s.err != nil {
		return nil, s.err
	}
	opened, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	s.body, err = io.ReadAll(opened)
	if err != nil {
		return nil, err
	}
	s.fileName = file.Filename
	s.customName = customFileName
	s.channel = channel
	s.tenantID = types.MustTenantIDFromContext(ctx)
	if s.knowledgeID == "" {
		s.knowledgeID = "doc-uploaded"
	}
	return &types.Knowledge{
		ID:              s.knowledgeID,
		TenantID:        1,
		KnowledgeBaseID: kbID,
		Title:           customFileName,
		FileName:        customFileName,
		FileType:        "pdf",
		ParseStatus:     "pending",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}, nil
}

type uploadEndpointRepo struct {
	interfaces.MCPEndpointRepository
	endpoints map[string]*types.MCPEndpoint
}

func (r *uploadEndpointRepo) GetByID(_ context.Context, id string) (*types.MCPEndpoint, error) {
	ep, ok := r.endpoints[id]
	if !ok {
		return nil, nil
	}
	return ep, nil
}

func (r *uploadEndpointRepo) TouchLastUsed(_ context.Context, _ string) error {
	return nil
}

func uploadTestServer(t *testing.T) (*Server, *uploadKnowledgeStub, *types.MCPEndpoint) {
	t.Helper()
	kb := &types.KnowledgeBase{ID: "kb-1", TenantID: 1, Name: "Docs"}
	ep := &types.MCPEndpoint{
		ID: "ep-1", TenantID: 1, Enabled: true, RateLimitPerMinute: 100,
		KnowledgeBaseIDs: types.StringArray{"kb-1"},
		Tools:            types.StringArray{types.MCPEndpointToolPrepareDocumentUpload},
	}
	ks := &uploadKnowledgeStub{}
	srv := newScopeTestServer(kb)
	srv.knowledgeService = ks
	srv.endpointRepo = &uploadEndpointRepo{endpoints: map[string]*types.MCPEndpoint{ep.ID: ep}}
	srv.tenantService = &stubTenantService{tenants: map[uint64]*types.Tenant{
		1: {ID: 1, Status: "active"},
	}}
	return srv, ks, ep
}

func prepareUpload(t *testing.T, srv *Server, ep *types.MCPEndpoint, fileName string) map[string]any {
	t.Helper()
	result, err := srv.handlePrepareDocumentUpload(mcpCallContext(1, ep), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name: types.MCPEndpointToolPrepareDocumentUpload,
			Arguments: map[string]any{
				"knowledge_base_id": "kb-1",
				"file_name":         fileName,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("prepare returned error: %+v", result.Content)
	}
	text, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("unexpected content %T", result.Content[0])
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(text.Text), &payload); err != nil {
		t.Fatalf("bad payload %q: %v", text.Text, err)
	}
	return payload
}

// uploadTestEngine mounts only the upload route, with no MCP endpoint auth
// middleware: the upload URL is authenticated by the capability token issued
// by prepare_document_upload, exactly as in the router.
func uploadTestEngine(srv *Server) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.PUT("/mcp/:endpoint_id/uploads/:upload_id", srv.UploadHandler())
	return r
}

func uploadPutRequest(
	t *testing.T, endpointID string, payload map[string]any, body io.Reader, contentType string,
) *http.Request {
	t.Helper()
	req := httptest.NewRequest(
		http.MethodPut, "/mcp/"+endpointID+"/uploads/"+payload["upload_id"].(string), body,
	)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+payload["upload_token"].(string))
	return req
}

func TestPrepareDocumentUploadReturnsOneTimeURL(t *testing.T) {
	t.Setenv("APP_EXTERNAL_URL", "https://weknora.example")
	srv, _, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "reports/季度报告.pdf")
	uploadID, _ := payload["upload_id"].(string)
	if !isValidUploadID(uploadID) {
		t.Fatalf("upload_id = %q", uploadID)
	}
	token, _ := payload["upload_token"].(string)
	if !isValidUploadID(token) {
		t.Fatalf("upload_token = %q", token)
	}
	if got := payload["upload_url"]; got != "https://weknora.example/mcp/ep-1/uploads/"+uploadID {
		t.Fatalf("upload_url = %v", got)
	}
	if strings.Contains(payload["upload_url"].(string), token) {
		t.Fatal("upload_url must not embed the upload token")
	}
	if payload["max_bytes"] != float64(secutils.GetMaxFileSize()) {
		t.Fatalf("max_bytes = %v", payload["max_bytes"])
	}
	if payload["method"] != http.MethodPut {
		t.Fatalf("method = %v", payload["method"])
	}
	srv.uploadMu.Lock()
	sess := srv.uploads[uploadID]
	srv.uploadMu.Unlock()
	if sess.TokenHash != hashUploadToken(token) {
		t.Fatalf("stored token hash = %q, want hash of the returned token", sess.TokenHash)
	}
	if sess.TokenHash == token {
		t.Fatal("raw upload token must not be stored in the session")
	}
}

func TestPrepareDocumentUploadRejectsUnsupportedFile(t *testing.T) {
	srv, _, ep := uploadTestServer(t)
	result, err := srv.handlePrepareDocumentUpload(mcpCallContext(1, ep), mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      types.MCPEndpointToolPrepareDocumentUpload,
			Arguments: map[string]any{"knowledge_base_id": "kb-1", "file_name": "video.mp4"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError {
		t.Fatal("mp4 must be rejected before an upload session is created")
	}
	if len(srv.uploads) != 0 {
		t.Fatal("no upload session should be created for an unsupported file")
	}
}

func TestUploadRawBodyCreatesDocumentAndConsumesSession(t *testing.T) {
	t.Setenv("APP_EXTERNAL_URL", "https://weknora.example")
	srv, ks, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "docs/report.pdf")
	engine := uploadTestEngine(srv)
	body := []byte("%PDF-1.7 fake report")

	req := uploadPutRequest(t, "ep-1", payload, bytes.NewReader(body), "application/pdf")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if ks.customName != "docs/report.pdf" || ks.fileName != "report.pdf" {
		t.Fatalf("custom name = %q, file name = %q", ks.customName, ks.fileName)
	}
	if ks.channel != askChannel {
		t.Fatalf("channel = %q", ks.channel)
	}
	if ks.tenantID != 1 {
		t.Fatalf("upload ran under tenant %d, want 1", ks.tenantID)
	}
	if !bytes.Equal(ks.body, body) {
		t.Fatalf("uploaded body = %q", ks.body)
	}
	if !strings.Contains(w.Body.String(), `"id":"doc-uploaded"`) {
		t.Fatalf("response = %s", w.Body.String())
	}

	// The session is single use.
	req = uploadPutRequest(t, "ep-1", payload, bytes.NewReader(body), "application/pdf")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("reused session status = %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadMultipartBodyCreatesDocument(t *testing.T) {
	srv, ks, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", "attacker-name.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("pdf bytes")); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := uploadPutRequest(t, "ep-1", payload, &buf, mw.FormDataContentType())
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if ks.fileName != "report.pdf" {
		t.Fatalf("part filename must be replaced by the session name, got %q", ks.fileName)
	}
}

func TestUploadRejectsOversizedBodyAndKeepsSession(t *testing.T) {
	t.Setenv("MAX_FILE_SIZE_MB", "1")
	srv, ks, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	body := bytes.Repeat([]byte("x"), 1024*1024+1)
	engine := uploadTestEngine(srv)

	req := uploadPutRequest(t, "ep-1", payload, bytes.NewReader(body), "application/pdf")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if ks.body != nil {
		t.Fatal("oversized upload must not reach the knowledge service")
	}

	// Nothing was imported, so the same upload URL stays usable.
	req = uploadPutRequest(t, "ep-1", payload, strings.NewReader("small pdf"), "application/pdf")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("retry after oversized body: status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadRequiresPrepareToolOnEndpoint(t *testing.T) {
	srv, _, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	ep.Tools = types.StringArray{types.MCPEndpointToolSearchKnowledge}
	req := uploadPutRequest(t, "ep-1", payload, strings.NewReader("x"), "application/pdf")
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadMapsDuplicateToConflict(t *testing.T) {
	srv, ks, ep := uploadTestServer(t)
	ks.err = types.NewDuplicateFileError(&types.Knowledge{ID: "doc-existing", FileName: "report.pdf"})
	payload := prepareUpload(t, srv, ep, "report.pdf")
	req := uploadPutRequest(t, "ep-1", payload, strings.NewReader("pdf"), "application/pdf")
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadSessionExpires(t *testing.T) {
	srv, _, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	uploadID := payload["upload_id"].(string)
	srv.uploadMu.Lock()
	sess := srv.uploads[uploadID]
	sess.ExpiresAt = time.Now().Add(-time.Minute)
	srv.uploads[uploadID] = sess
	srv.uploadMu.Unlock()
	req := uploadPutRequest(t, "ep-1", payload, strings.NewReader("pdf"), "application/pdf")
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadWrongEndpointIsRefused(t *testing.T) {
	srv, _, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	other := *ep
	other.ID = "ep-2"
	srv.endpointRepo.(*uploadEndpointRepo).endpoints["ep-2"] = &other

	req := uploadPutRequest(t, "ep-2", payload, strings.NewReader("pdf"), "application/pdf")
	w := httptest.NewRecorder()
	engine := uploadTestEngine(srv)
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}

	// A session claimed by the wrong endpoint is put back for the right one.
	req = uploadPutRequest(t, "ep-1", payload, strings.NewReader("pdf"), "application/pdf")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("session must survive a wrong-endpoint attempt: status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadRequiresCapabilityToken(t *testing.T) {
	srv, ks, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	uploadID := payload["upload_id"].(string)
	engine := uploadTestEngine(srv)

	t.Run("missing token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/mcp/ep-1/uploads/"+uploadID, strings.NewReader("pdf"))
		req.Header.Set("Content-Type", "application/pdf")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status %d body %s", w.Code, w.Body.String())
		}
	})

	t.Run("wrong token does not consume session", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/mcp/ep-1/uploads/"+uploadID, strings.NewReader("pdf"))
		req.Header.Set("Content-Type", "application/pdf")
		req.Header.Set("Authorization", "Bearer "+strings.Repeat("0", 64))
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("status %d body %s", w.Code, w.Body.String())
		}
	})

	t.Run("correct token still works", func(t *testing.T) {
		req := uploadPutRequest(t, "ep-1", payload, strings.NewReader("pdf"), "application/pdf")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status %d body %s", w.Code, w.Body.String())
		}
		if ks.customName != "report.pdf" {
			t.Fatalf("custom name = %q", ks.customName)
		}
	})
}

func TestUploadTokenIsBoundToItsSession(t *testing.T) {
	srv, ks, ep := uploadTestServer(t)
	first := prepareUpload(t, srv, ep, "first.pdf")
	second := prepareUpload(t, srv, ep, "second.pdf")
	engine := uploadTestEngine(srv)

	req := httptest.NewRequest(http.MethodPut, "/mcp/ep-1/uploads/"+second["upload_id"].(string), strings.NewReader("pdf"))
	req.Header.Set("Content-Type", "application/pdf")
	req.Header.Set("Authorization", "Bearer "+first["upload_token"].(string))
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}

	req = uploadPutRequest(t, "ep-1", second, strings.NewReader("pdf"), "application/pdf")
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("second session must still work: status %d body %s", w.Code, w.Body.String())
	}
	if ks.customName != "second.pdf" {
		t.Fatalf("custom name = %q", ks.customName)
	}
}

func TestUploadAcceptsXUploadTokenHeader(t *testing.T) {
	srv, _, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	req := httptest.NewRequest(http.MethodPut, "/mcp/ep-1/uploads/"+payload["upload_id"].(string), strings.NewReader("pdf"))
	req.Header.Set("Content-Type", "application/pdf")
	req.Header.Set("X-Upload-Token", payload["upload_token"].(string))
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadRejectsDisabledEndpoint(t *testing.T) {
	srv, _, ep := uploadTestServer(t)
	payload := prepareUpload(t, srv, ep, "report.pdf")
	ep.Enabled = false
	req := uploadPutRequest(t, "ep-1", payload, strings.NewReader("pdf"), "application/pdf")
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "disabled") {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestUploadServiceErrorIsReported(t *testing.T) {
	srv, ks, ep := uploadTestServer(t)
	ks.err = errors.New("storage exploded")
	payload := prepareUpload(t, srv, ep, "report.pdf")
	req := uploadPutRequest(t, "ep-1", payload, strings.NewReader("pdf"), "application/pdf")
	w := httptest.NewRecorder()
	uploadTestEngine(srv).ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "storage exploded") {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}
