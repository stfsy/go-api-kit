package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testPayload struct {
	Name string `json:"name" validate:"required"`
}

func TestValidatingHandler_Success(t *testing.T) {
	payload := testPayload{Name: "test"}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlerCalled := false
	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		handlerCalled = true
		if p == nil {
			t.Errorf("expected payload, got nil")
		} else if p.Name != payload.Name {
			t.Errorf("expected name %s, got %v", payload.Name, p)
		}
	}

	ValidatingHandler[testPayload](handler)(w, req)

	if w.Result().StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Result().StatusCode)
	}

	if !handlerCalled {
		t.Error("handler was not called on valid payload")
	}
}

func TestValidatingHandler_ValidationFail(t *testing.T) {
	payload := testPayload{}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlerCalled := false
	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		handlerCalled = true
		if p == nil || p.Name != payload.Name {
			t.Errorf("expected name %s, got %v", payload.Name, p)
		}
	}

	ValidatingHandler[testPayload](handler)(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Result().StatusCode)
	}

	var resp HttpError
	err := json.NewDecoder(w.Result().Body).Decode(&resp)
	if err != nil {
		t.Errorf("error decoding response body: %v", err)
	}

	details := resp.Details.(map[string]any)
	if details["name"] == nil {
		t.Error("expected validation error for 'name' field")
	}

	if handlerCalled {
		t.Error("handler shouldn't have been called on invalid payload")
	}
}

func TestValidatingHandler_NoBodyMethods(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodHead, http.MethodOptions}
	for _, method := range methods {
		req := httptest.NewRequest(method, "/", nil)
		w := httptest.NewRecorder()
		handlerCalled := false
		handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
			handlerCalled = true
			if p != nil {
				t.Errorf("expected nil payload, got %v", p)
			}
		}
		ValidatingHandler[testPayload](handler)(w, req)
		if !handlerCalled {
			t.Errorf("handler was not called for method %s", method)
		}
		if w.Result().StatusCode != http.StatusOK {
			t.Errorf("expected status %d, got %d for method %s", http.StatusOK, w.Result().StatusCode, method)
		}
	}
}

func TestValidatingHandler_InvalidJSON(t *testing.T) {
	invalidJSON := []byte(`{"name":}`)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(invalidJSON))
	w := httptest.NewRecorder()

	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		t.Error("handler should not be called on invalid JSON")
	}

	ValidatingHandler[testPayload](handler)(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Result().StatusCode)
	}
}

func TestValidatingHandler_DeleteWithNoBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	w := httptest.NewRecorder()
	handlerCalled := false
	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		handlerCalled = true
		if p != nil {
			t.Errorf("expected nil payload, got %v", p)
		}
	}
	ValidatingHandler[testPayload](handler)(w, req)
	if !handlerCalled {
		t.Error("handler was not called for DELETE with no body")
	}

	var body string
	decoder := json.NewDecoder(w.Result().Body)

	if err := decoder.Decode(&body); err != nil {
		SendBadRequest(w, nil)
		return
	}

	if w.Result().StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d and body %s for DELETE", http.StatusOK, w.Result().StatusCode, body)
	}
}

func TestValidatingHandler_UnknownFields(t *testing.T) {
	// Unknown field 'unknown' should trigger BadRequest
	body := []byte(`{"name":"test", "unknown":"value"}`)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		t.Error("handler should not be called on payload with unknown fields")
	}

	ValidatingHandler(handler)(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Result().StatusCode)
	}
}

type optionalPayload struct {
	Name string `json:"name" validate:"omitempty,min=2"`
}

func TestValidatingHandler_PostZeroContentLength(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte{}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Length", "0")
	w := httptest.NewRecorder()

	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		t.Error("handler should not be called when required fields are missing")
	}

	ValidatingHandler[testPayload](handler)(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Result().StatusCode)
	}
}

func TestValidatingHandler_PostEmptyBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		t.Error("handler should not be called when required fields are missing")
	}

	ValidatingHandler[testPayload](handler)(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Result().StatusCode)
	}
}

func TestValidatingHandler_PostEOFBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte{}))
	req.ContentLength = -1
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler := func(w http.ResponseWriter, r *http.Request, p *testPayload) {
		t.Error("handler should not be called on EOF body when required fields are missing")
	}

	ValidatingHandler[testPayload](handler)(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Result().StatusCode)
	}
}

func TestValidatingHandler_EmptyBodyOptionalStruct(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch} {
		req := httptest.NewRequest(method, "/", http.NoBody)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handlerCalled := false
		handler := func(w http.ResponseWriter, r *http.Request, p *optionalPayload) {
			handlerCalled = true
			if p == nil {
				t.Errorf("expected non-nil zero-value payload for %s with optional struct, got nil", method)
			}
			w.WriteHeader(http.StatusOK)
		}

		ValidatingHandler[optionalPayload](handler)(w, req)

		if !handlerCalled {
			t.Errorf("expected handler to be called for %s with optional struct", method)
		}
		if w.Result().StatusCode != http.StatusOK {
			t.Errorf("expected status 200 for %s, got %d", method, w.Result().StatusCode)
		}
	}
}

