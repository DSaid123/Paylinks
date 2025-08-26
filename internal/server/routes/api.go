package routes

import (
	"encoding/json"
	"net/http"

	"paylinks/internal/domain"
	"paylinks/internal/storage"
	"paylinks/pkg/respond"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func API(db *storage.DB) http.Handler {
	r := chi.NewRouter()

	r.Post("/accounts", func(w http.ResponseWriter, req *http.Request) {
		var in struct {
			Name     string `json:"name"`
			Currency string `json:"currency"`
		}
		if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
			respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
			return
		}
		cur := domain.NormalizeCurrency(in.Currency)
		if !domain.ValidateCurrency(cur) || in.Name == "" {
			respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid input"})
			return
		}
		id := uuid.New()
		a := domain.Account{ID: id, Name: in.Name, Currency: cur}
		if err := storage.CreateAccount(req.Context(), db, &a); err != nil {
			respond.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db"})
			return
		}
		respond.JSON(w, http.StatusCreated, a)
	})

	r.Get("/accounts/{id}/balance", func(w http.ResponseWriter, req *http.Request) {
		id, err := uuid.Parse(chi.URLParam(req, "id"))
		if err != nil {
			respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "bad id"})
			return
		}
		bal, cur, err := storage.GetBalance(req.Context(), db, id)
		if err != nil {
			respond.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		respond.JSON(w, http.StatusOK, map[string]any{"account_id": id, "balance": bal, "currency": cur})
	})

	r.Post("/transactions", func(w http.ResponseWriter, req *http.Request) {
		idem := req.Header.Get("Idempotency-Key")
		var in struct {
			Description string         `json:"description"`
			Entries     []domain.Entry `json:"entries"`
		}
		if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
			respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
			return
		}
		t := domain.Transaction{ID: uuid.New(), Description: in.Description, Entries: in.Entries}
		if err := t.Validate(); err != nil {
			respond.JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if idem != "" {
			if txID, err := storage.EnsureIdempotency(req.Context(), db, idem, t.ID); err == nil {
				if txID != t.ID {
					if got, err := storage.GetTransaction(req.Context(), db, txID); err == nil {
						respond.JSON(w, http.StatusOK, got)
						return
					}
				}
			}
		}
		if err := storage.InsertTransaction(req.Context(), db, &t); err != nil {
			respond.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db"})
			return
		}
		respond.JSON(w, http.StatusCreated, t)
	})

	r.Get("/transactions/{id}", func(w http.ResponseWriter, req *http.Request) {
		id, err := uuid.Parse(chi.URLParam(req, "id"))
		if err != nil {
			respond.JSON(w, http.StatusBadRequest, map[string]string{"error": "bad id"})
			return
		}
		t, err := storage.GetTransaction(req.Context(), db, id)
		if err != nil {
			respond.JSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		respond.JSON(w, http.StatusOK, t)
	})

	return r
}
