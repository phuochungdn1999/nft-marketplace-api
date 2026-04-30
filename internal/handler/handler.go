package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/binn/nft-marketplace-api/internal/auth"
	"github.com/binn/nft-marketplace-api/internal/store"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	st     *store.Store
	signer *auth.Signer
}

func New(st *store.Store, s *auth.Signer) *Handler {
	return &Handler{st: st, signer: s}
}

func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(loggingMW, recoverMW, timeoutMW(15*time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })

	r.Route("/v1", func(r chi.Router) {
		r.Get("/auth/nonce", h.nonce)
		r.Post("/auth/verify", h.verify)
		r.Get("/listings", h.listListings)

		r.Group(func(r chi.Router) {
			r.Use(h.requireJWT)
			r.Get("/me", h.me)
			r.Post("/listings", h.createListing)
			r.Post("/listings/{id}/offers", h.createOffer)
		})
	})
	return r
}

func (h *Handler) nonce(w http.ResponseWriter, r *http.Request) {
	wallet := strings.ToLower(r.URL.Query().Get("wallet"))
	if wallet == "" {
		http.Error(w, "wallet required", 400)
		return
	}
	n, err := h.st.IssueNonce(r.Context(), wallet)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	msg := fmt.Sprintf("Sign in to NFT Marketplace: %s", n)
	writeJSON(w, map[string]string{"nonce": n, "message": msg})
}

func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Wallet    string `json:"wallet"`
		Signature string `json:"signature"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	wallet := strings.ToLower(body.Wallet)
	nonce, err := h.st.ConsumeNonce(r.Context(), wallet)
	if err != nil {
		http.Error(w, err.Error(), 401)
		return
	}
	msg := fmt.Sprintf("Sign in to NFT Marketplace: %s", nonce)
	if err := auth.VerifyEIP191(msg, body.Signature, wallet); err != nil {
		http.Error(w, "signature invalid", 401)
		return
	}
	if err := h.st.UpsertUser(r.Context(), wallet); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tok, _ := h.signer.Issue(wallet)
	writeJSON(w, map[string]string{"token": tok})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"wallet": walletFromCtx(r)})
}

func (h *Handler) listListings(w http.ResponseWriter, r *http.Request) {
	ls, err := h.st.ListListings(r.Context(), 50)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, ls)
}

func (h *Handler) createListing(w http.ResponseWriter, r *http.Request) {
	var body struct {
		TokenAddress string `json:"tokenAddress"`
		TokenID      string `json:"tokenId"`
		PriceWei     string `json:"priceWei"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	idem := r.Header.Get("Idempotency-Key")
	l, err := h.st.CreateListing(r.Context(), idem, walletFromCtx(r), body.TokenAddress, body.TokenID, body.PriceWei)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, l)
}

func (h *Handler) createOffer(w http.ResponseWriter, r *http.Request) {
	listingID := chi.URLParam(r, "id")
	var body struct {
		AmountWei string `json:"amountWei"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	id, err := h.st.CreateOffer(r.Context(), listingID, walletFromCtx(r), body.AmountWei)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"offerId": id})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(v)
}
