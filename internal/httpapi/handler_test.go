package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"p2pregistry/internal/repository/memory"
	"p2pregistry/internal/service"
)

func TestPostNodeAndGetByUser(t *testing.T) {
	h := NewHandler(service.NewNodeService(memory.NewNodeRepository()))
	routes := h.Routes()

	postBody := `{"user_id":"@alice:example.com","device_id":"ABCDEFGH","public_key":"8f3ca1b2d4e5ff9d"}`
	postReq := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(postBody))
	postRec := httptest.NewRecorder()
	routes.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", postRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/nodes/"+url.PathEscape("@alice:example.com"), nil)
	getRec := httptest.NewRecorder()
	routes.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getRec.Code)
	}

	var resp getNodesResponse
	if err := json.NewDecoder(getRec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode get response: %v", err)
	}

	if resp.UserID != "@alice:example.com" {
		t.Fatalf("expected user_id @alice:example.com, got %s", resp.UserID)
	}

	if len(resp.Nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(resp.Nodes))
	}
}

func TestPostNodeUpdatesExistingNode(t *testing.T) {
	h := NewHandler(service.NewNodeService(memory.NewNodeRepository()))
	routes := h.Routes()

	req1 := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(
		`{"user_id":"@alice:example.com","device_id":"ABCDEFGH","public_key":"aaaaaaaa"}`,
	))
	rec1 := httptest.NewRecorder()
	routes.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec1.Code)
	}

	time.Sleep(5 * time.Millisecond)

	req2 := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(
		`{"user_id":"@alice:example.com","device_id":"ABCDEFGH","public_key":"bbbbbbbb"}`,
	))
	rec2 := httptest.NewRecorder()
	routes.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec2.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/nodes/"+url.PathEscape("@alice:example.com"), nil)
	getRec := httptest.NewRecorder()
	routes.ServeHTTP(getRec, getReq)

	var resp getNodesResponse
	if err := json.NewDecoder(getRec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if len(resp.Nodes) != 1 || resp.Nodes[0].PublicKey != "bbbbbbbb" {
		t.Fatalf("unexpected nodes: %+v", resp.Nodes)
	}
}

func TestGetNodesUserNotFound(t *testing.T) {
	h := NewHandler(service.NewNodeService(memory.NewNodeRepository()))
	routes := h.Routes()

	getReq := httptest.NewRequest(http.MethodGet, "/nodes/"+url.PathEscape("@unknown:example.com"), nil)
	getRec := httptest.NewRecorder()
	routes.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", getRec.Code)
	}
}

func TestPostNodeValidationError(t *testing.T) {
	h := NewHandler(service.NewNodeService(memory.NewNodeRepository()))
	routes := h.Routes()

	req := httptest.NewRequest(http.MethodPost, "/nodes", bytes.NewBufferString(
		`{"user_id":"alice","device_id":"***","public_key":"zz"}`,
	))
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
