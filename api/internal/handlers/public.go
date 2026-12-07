package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"mrseed/api/internal/db"
	"mrseed/api/internal/models"
)

type PublicHandler struct {
	Store *db.Store
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *PublicHandler) Health(w http.ResponseWriter, r *http.Request) {
	stats, err := h.Store.GetAdminStats()
	if err != nil {
		writeErr(w, http.StatusServiceUnavailable, "database unavailable: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"service":  "mrseed-api",
		"db":       "postgresql",
		"banks":    stats.TotalBanks,
		"products": stats.TotalProducts,
		"orders":   stats.TotalOrders,
	})
}

func (h *PublicHandler) ListBanks(w http.ResponseWriter, r *http.Request) {
	origin := r.URL.Query().Get("origin_type")
	banks, err := h.Store.ListBanks(origin, true)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, banks)
}

func (h *PublicHandler) GetBank(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	bank, err := h.Store.GetBankBySlug(slug)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if bank == nil {
		writeErr(w, http.StatusNotFound, "Banco no encontrado")
		return
	}
	products, err := h.Store.ListProducts(db.ProductFilter{
		BankSlug:  slug,
		SeedType:  r.URL.Query().Get("seed_type"),
		THCFilter: r.URL.Query().Get("thc"),
		Flower:    r.URL.Query().Get("flower"),
		Query:     r.URL.Query().Get("q"),
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, models.BankDetailResponse{
		Bank:     *bank,
		Products: products,
	})
}

func (h *PublicHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := db.ProductFilter{
		Category:   q.Get("category"),
		BankSlug:   q.Get("bank"),
		OriginType: q.Get("origin_type"),
		SeedType:   q.Get("seed_type"),
		THCFilter:  q.Get("thc"),
		Flower:     q.Get("flower"),
		Featured:   q.Get("featured") == "true" || q.Get("featured") == "1",
		Query:      q.Get("q"),
	}
	products, err := h.Store.ListProducts(filter)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (h *PublicHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	product, err := h.Store.GetProductBySlug(slug)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if product == nil {
		writeErr(w, http.StatusNotFound, "Producto no encontrado")
		return
	}

	var bank *models.Bank
	if product.BankID != nil {
		bank, _ = h.Store.GetBankByID(*product.BankID)
	}
	crossSell, _ := h.Store.GetCrossSellProducts(product.ID)

	writeJSON(w, http.StatusOK, models.ProductDetailResponse{
		Bank:      bank,
		Product:   *product,
		CrossSell: crossSell,
	})
}

func (h *PublicHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if req.CustomerName == "" || req.CustomerEmail == "" || req.ShippingAddr == "" {
		writeErr(w, http.StatusBadRequest, "Completá nombre, email y dirección de envío")
		return
	}
	order, err := h.Store.CreateOrder(req)
	if err != nil {
		if errors.Is(err, db.ErrInsufficientStock) {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, order)
}
