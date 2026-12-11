package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// --- helpers ---

func newTestServer() (*TransferService, http.Handler) {
	repo := NewAccountRepository()
	svc := NewTransferService(repo)
	mux := http.NewServeMux()
	mux.Handle("/transfers", recoverMiddleware(transferHandler(svc)))
	return svc, mux
}

func post(t *testing.T, handler http.Handler, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/transfers", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

// --- AC1.1.1: transferência válida ---

func TestTransfer_Success(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "B", "amount_cents": int64(1000),
	})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp TransferResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ID == "" || resp.Timestamp == "" {
		t.Fatal("missing id or timestamp in response")
	}
	if resp.AmountCents != 1000 {
		t.Fatalf("expected amount_cents=1000, got %d", resp.AmountCents)
	}
}

// --- AC1.1.2: atomicidade de débito/crédito ---

func TestTransfer_AtomicDebitCredit(t *testing.T) {
	repo := NewAccountRepository()
	svc := NewTransferService(repo)
	_, err := svc.Transfer("A", "B", 10000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	balA, _ := repo.GetBalance("A")
	balB, _ := repo.GetBalance("B")
	if balA != 0 {
		t.Errorf("expected A balance 0, got %d", balA)
	}
	if balB != 20000 {
		t.Errorf("expected B balance 20000, got %d", balB)
	}
}

// --- AC1.2.1: saldo insuficiente ---

func TestTransfer_InsufficientBalance(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "B", "amount_cents": int64(99999),
	})
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", w.Code)
	}
}

// --- AC1.3.1: mesma conta ---

func TestTransfer_SameAccount(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "A", "amount_cents": int64(100),
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// --- AC1.4.1: origem inexistente ---

func TestTransfer_SourceNotFound(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "INEXISTENTE", "to_account_id": "B", "amount_cents": int64(100),
	})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// --- AC1.4.2: destino inexistente ---

func TestTransfer_DestNotFound(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "INEXISTENTE", "amount_cents": int64(100),
	})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// --- AC1.5.1: campo ausente (amount_cents omitido → zero value) ---

func TestTransfer_MissingField(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "B",
		// amount_cents ausente — JSON omite o campo, Go decodifica como 0
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// --- AC1.5.2: string vazia ---

func TestTransfer_EmptyString(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "", "to_account_id": "B", "amount_cents": int64(100),
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// --- AC1.5.3: valor zero ---

func TestTransfer_ZeroAmount(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "B", "amount_cents": int64(0),
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// --- AC1.5.4: valor negativo ---

func TestTransfer_NegativeAmount(t *testing.T) {
	_, h := newTestServer()
	w := post(t, h, map[string]any{
		"from_account_id": "A", "to_account_id": "B", "amount_cents": int64(-500),
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// --- NFR2: concorrência — saldo nunca negativo ---

func TestTransfer_ConcurrentSafe(t *testing.T) {
	repo := NewAccountRepository()
	svc := NewTransferService(repo)

	const goroutines = 50
	const amount = int64(100)

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			svc.Transfer("A", "B", amount) //nolint:errcheck
		}()
	}
	wg.Wait()

	balA, _ := repo.GetBalance("A")
	balB, _ := repo.GetBalance("B")

	if balA < 0 {
		t.Errorf("account A balance went negative: %d", balA)
	}
	if balA+balB != 20000 {
		t.Errorf("total balance changed: A=%d B=%d sum=%d (expected 20000)", balA, balB, balA+balB)
	}
}
