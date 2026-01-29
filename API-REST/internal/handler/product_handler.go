package handler

import (
	"API-REST/API-REST/internal/domain"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ProductService interface {
	CreateProduct(req domain.CreateProductRequest) (domain.Product, error)
	ListProducts() []domain.Product
	GetProduct(id int) (domain.Product, error)
	UpdateProduct(id int, req domain.UpdateProductRequest) (domain.Product, error)
	DeleteProduct(id int) error
}

type ProductHandler struct {
	service ProductService
}

func NewProductHandler(service ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

// CreateProduct godoc
// @Summary Criar produto
// @Tags produtos
// @Accept json
// @Produce json
// @Param product body domain.CreateProductRequest true "Dados do produto"
// @Success 201 {object} domain.Product
// @Failure 400 {object} ErrorResponse
// @Router /products [post]
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	product, err := h.service.CreateProduct(req)
	if err != nil {
		statusCode := http.StatusBadRequest
		if errors.Is(err, domain.ErrProductNotFound) {
			statusCode = http.StatusNotFound
		}
		respondError(w, statusCode, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, product)
}

// ListProducts godoc
// @Summary Listar produtos
// @Tags produtos
// @Produce json
// @Success 200 {array} domain.Product
// @Router /products [get]
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products := h.service.ListProducts()
	respondJSON(w, http.StatusOK, products)
}

// GetProduct godoc
// @Summary Obter produto por ID
// @Tags produtos
// @Produce json
// @Param id path int true "ID do produto"
// @Success 200 {object} domain.Product
// @Failure 404 {object} ErrorResponse
// @Router /products/{id} [get]
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	product, err := h.service.GetProduct(id)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, domain.ErrProductNotFound) {
			statusCode = http.StatusNotFound
		}
		respondError(w, statusCode, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, product)
}

// UpdateProduct godoc
// @Summary Atualizar produto
// @Tags produtos
// @Accept json
// @Produce json
// @Param id path int true "ID do produto"
// @Param product body domain.UpdateProductRequest true "Dados do produto"
// @Success 200 {object} domain.Product
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /products/{id} [put]
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	var req domain.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	product, err := h.service.UpdateProduct(id, req)
	if err != nil {
		statusCode := http.StatusBadRequest
		if errors.Is(err, domain.ErrProductNotFound) {
			statusCode = http.StatusNotFound
		}
		respondError(w, statusCode, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, product)
}

// DeleteProduct godoc
// @Summary Deletar produto
// @Tags produtos
// @Param id path int true "ID do produto"
// @Success 204
// @Failure 404 {object} ErrorResponse
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	if err := h.service.DeleteProduct(id); err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, domain.ErrProductNotFound) {
			statusCode = http.StatusNotFound
		}
		respondError(w, statusCode, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, statusCode int, message string) {
	respondJSON(w, statusCode, ErrorResponse{Error: message})
}