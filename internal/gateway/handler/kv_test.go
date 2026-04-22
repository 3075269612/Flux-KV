package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeKVClient struct {
	getValue string
	getFound bool
	getErr   error
}

func (f *fakeKVClient) Set(key, value string) error {
	return nil
}

func (f *fakeKVClient) Get(key string) (string, bool, error) {
	return f.getValue, f.getFound, f.getErr
}

func (f *fakeKVClient) Del(key string) error {
	return nil
}

func TestHandleGetReturnsFoundValue(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewKVHandler(&fakeKVClient{
		getValue: "world",
		getFound: true,
	})

	r := gin.New()
	r.GET("/kv", h.HandleGet)

	req := httptest.NewRequest(http.MethodGet, "/kv?key=hello", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if body["value"] != "world" {
		t.Fatalf("expected value 'world', got %#v", body["value"])
	}
}

func TestHandleGetReturns404WhenMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewKVHandler(&fakeKVClient{
		getFound: false,
	})

	r := gin.New()
	r.GET("/kv", h.HandleGet)

	req := httptest.NewRequest(http.MethodGet, "/kv?key=missing", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.Code)
	}
}

func TestHandleGetReturns500OnBackendError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewKVHandler(&fakeKVClient{
		getErr: errors.New("backend down"),
	})

	r := gin.New()
	r.GET("/kv", h.HandleGet)

	req := httptest.NewRequest(http.MethodGet, "/kv?key=broken", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.Code)
	}
}
