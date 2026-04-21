package product

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) (*Handler, *Service) {
	t.Helper()
	svc := NewService(NewMemoryRepository())
	return NewHandler(svc), svc
}

func serve(t *testing.T, h *Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	mux := http.NewServeMux()
	h.Register(mux)
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandler_CreateAndGet(t *testing.T) {
	h, _ := newTestHandler(t)

	rec := serve(t, h, http.MethodPost, "/products", CreateInput{
		Name: "Book", PriceCents: 1999, Stock: 5,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}
	var created Product
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.ID == "" {
		t.Error("expected generated ID")
	}

	rec = serve(t, h, http.MethodGet, "/products/"+created.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", rec.Code)
	}
}

func TestHandler_Create_InvalidJSON(t *testing.T) {
	h, _ := newTestHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader("{not-json"))
	rec := httptest.NewRecorder()
	mux := http.NewServeMux()
	h.Register(mux)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandler_Create_ValidationError(t *testing.T) {
	h, _ := newTestHandler(t)
	rec := serve(t, h, http.MethodPost, "/products", CreateInput{Name: "", PriceCents: 10})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestHandler_Get_NotFound(t *testing.T) {
	h, _ := newTestHandler(t)
	rec := serve(t, h, http.MethodGet, "/products/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestHandler_Update(t *testing.T) {
	h, svc := newTestHandler(t)
	p, _ := svc.Create(context.Background(), CreateInput{Name: "old", PriceCents: 10})

	newName := "new"
	rec := serve(t, h, http.MethodPatch, "/products/"+p.ID, UpdateInput{Name: &newName})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got Product
	_ = json.NewDecoder(rec.Body).Decode(&got)
	if got.Name != "new" {
		t.Errorf("Name = %q, want %q", got.Name, "new")
	}
}

func TestHandler_Delete(t *testing.T) {
	h, svc := newTestHandler(t)
	p, _ := svc.Create(context.Background(), CreateInput{Name: "x", PriceCents: 10})

	rec := serve(t, h, http.MethodDelete, "/products/"+p.ID, nil)
	if rec.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rec.Code)
	}
}

func TestHandler_List(t *testing.T) {
	h, svc := newTestHandler(t)
	_, _ = svc.Create(context.Background(), CreateInput{Name: "a", PriceCents: 10})
	_, _ = svc.Create(context.Background(), CreateInput{Name: "b", PriceCents: 20})

	rec := serve(t, h, http.MethodGet, "/products", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var list []Product
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("len = %d, want 2", len(list))
	}
}

func TestHandler_Health(t *testing.T) {
	h, _ := newTestHandler(t)
	rec := serve(t, h, http.MethodGet, "/health", nil)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}
