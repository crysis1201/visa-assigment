package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/eazhilamuthan/visa-assesment/internal/handler"
	"github.com/eazhilamuthan/visa-assesment/internal/model"
	"github.com/eazhilamuthan/visa-assesment/internal/store"
)

func setupRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	s, err := store.New(":memory:")
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	r := gin.New()
	h := handler.New(s)
	h.RegisterRoutes(r)
	return r
}

func TestCreateAccount(t *testing.T) {
	r := setupRouter(t)

	body := `{"document_number": "12345678900"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var acc model.Account
	json.Unmarshal(w.Body.Bytes(), &acc)
	if acc.DocumentNumber != "12345678900" {
		t.Errorf("expected document_number 12345678900, got %s", acc.DocumentNumber)
	}
	if acc.AccountID == 0 {
		t.Error("expected non-zero account_id")
	}
}

func TestCreateAccountDuplicate(t *testing.T) {
	r := setupRouter(t)

	body := `{"document_number": "12345678900"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Try to create again
	req = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for duplicate, got %d", w.Code)
	}
}

func TestCreateAccountMissingField(t *testing.T) {
	r := setupRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetAccount(t *testing.T) {
	r := setupRouter(t)

	// Create account first
	body := `{"document_number": "12345678900"}`
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var created model.Account
	json.Unmarshal(w.Body.Bytes(), &created)

	// Retrieve it
	req = httptest.NewRequest(http.MethodGet, "/accounts/1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var acc model.Account
	json.Unmarshal(w.Body.Bytes(), &acc)
	if acc.AccountID != 1 || acc.DocumentNumber != "12345678900" {
		t.Errorf("unexpected account: %+v", acc)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	r := setupRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/accounts/999", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestCreateTransaction(t *testing.T) {
	r := setupRouter(t)

	// Create account
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{"document_number": "12345678900"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Create purchase transaction (should become negative)
	body := `{"account_id": 1, "operation_type_id": 1, "amount": 50.0}`
	req = httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var tx model.Transaction
	json.Unmarshal(w.Body.Bytes(), &tx)
	if tx.Amount >= 0 {
		t.Errorf("purchase amount should be negative, got %f", tx.Amount)
	}
	if tx.TransactionID == 0 {
		t.Error("expected non-zero transaction_id")
	}
}

func TestCreateTransactionCreditVoucher(t *testing.T) {
	r := setupRouter(t)

	// Create account
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{"document_number": "12345678900"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Create credit voucher (should be positive)
	body := `{"account_id": 1, "operation_type_id": 4, "amount": 60.0}`
	req = httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var tx model.Transaction
	json.Unmarshal(w.Body.Bytes(), &tx)
	if tx.Amount <= 0 {
		t.Errorf("credit voucher amount should be positive, got %f", tx.Amount)
	}
}

func TestCreateTransactionInvalidAccount(t *testing.T) {
	r := setupRouter(t)

	body := `{"account_id": 999, "operation_type_id": 1, "amount": 50.0}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestCreateTransactionInvalidOpType(t *testing.T) {
	r := setupRouter(t)

	// Create account
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{"document_number": "12345678900"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	body := `{"account_id": 1, "operation_type_id": 99, "amount": 50.0}`
	req = httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
