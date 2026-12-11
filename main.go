package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
)

// --- Tipos (Step 2) ---

type TransferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	AmountCents   int64  `json:"amount_cents"`
}

type TransferResponse struct {
	ID            string `json:"id"`
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	AmountCents   int64  `json:"amount_cents"`
	Timestamp     string `json:"timestamp"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// --- Erros de domínio ---

var (
	ErrMissingField        = errors.New("missing or empty required field")
	ErrSameAccount         = errors.New("source and destination accounts must differ")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrAccountNotFound     = errors.New("account not found")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// --- AccountRepository (Step 3) ---
// Acesso ao mapa é serializado pelo mutex global do TransferService (ADR-002).
// Os métodos não adquirem mutex próprio; devem ser chamados com o mutex do serviço já adquirido.

type AccountRepository struct {
	accounts map[string]int64
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{
		accounts: map[string]int64{
			"A": 10000,
			"B": 10000,
			"C": 10000,
		},
	}
}

// GetBalance retorna o saldo e se a conta existe. Deve ser chamado com mutex do serviço adquirido.
func (r *AccountRepository) GetBalance(id string) (int64, bool) {
	bal, ok := r.accounts[id]
	return bal, ok
}

// UpdateBalance aplica delta ao saldo. Deve ser chamado com mutex do serviço adquirido.
func (r *AccountRepository) UpdateBalance(id string, delta int64) {
	r.accounts[id] += delta
}

// --- TransferService (Step 4) ---

type TransferService struct {
	repo *AccountRepository
	mu   sync.Mutex // mutex global — serializa todas as transferências (ADR-002)
}

func NewTransferService(repo *AccountRepository) *TransferService {
	return &TransferService{repo: repo}
}

func (s *TransferService) Transfer(from, to string, amount int64) (*TransferResponse, error) {
	// BR1.1: campos não-vazios
	if from == "" || to == "" {
		return nil, ErrMissingField
	}
	// BR2.1: contas distintas
	if from == to {
		return nil, ErrSameAccount
	}
	// BR1.2: amount > 0
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	// BR5.1: mutex global garante atomicidade (defer garante unlock mesmo em panic)
	s.mu.Lock()
	defer s.mu.Unlock()

	// BR3.1: origem existe
	fromBal, ok := s.repo.GetBalance(from)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrAccountNotFound, from)
	}
	// BR3.2: destino existe
	_, ok = s.repo.GetBalance(to)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrAccountNotFound, to)
	}
	// BR4.1: saldo suficiente
	if fromBal < amount {
		return nil, ErrInsufficientBalance
	}

	// Débito + crédito atômico
	s.repo.UpdateBalance(from, -amount)
	s.repo.UpdateBalance(to, amount)

	return &TransferResponse{
		ID:            uuid.New().String(),
		FromAccountID: from,
		ToAccountID:   to,
		AmountCents:   amount,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// --- RecoverMiddleware (Step 5) ---

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered: %v", rec)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(ErrorResponse{Error: "internal server error"}) //nolint:errcheck
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// --- TransferHandler (Step 6) ---

func transferHandler(svc *TransferService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req TransferRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		// BR1.1: validação de campos ausentes/vazios antes do service
		if req.FromAccountID == "" || req.ToAccountID == "" || req.AmountCents == 0 {
			writeError(w, http.StatusBadRequest, "from_account_id, to_account_id and amount_cents are required")
			return
		}

		resp, err := svc.Transfer(req.FromAccountID, req.ToAccountID, req.AmountCents)
		if err != nil {
			switch {
			case errors.Is(err, ErrMissingField):
				writeError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, ErrSameAccount):
				writeError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, ErrInvalidAmount):
				writeError(w, http.StatusBadRequest, err.Error())
			case errors.Is(err, ErrAccountNotFound):
				writeError(w, http.StatusNotFound, err.Error())
			case errors.Is(err, ErrInsufficientBalance):
				writeError(w, http.StatusUnprocessableEntity, err.Error())
			default:
				log.Printf("unexpected error: %v", err)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp) //nolint:errcheck
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: msg}) //nolint:errcheck
}

// --- main (Step 7) ---

func main() {
	repo := NewAccountRepository()
	svc := NewTransferService(repo)

	mux := http.NewServeMux()
	mux.Handle("/transfers", recoverMiddleware(transferHandler(svc)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
