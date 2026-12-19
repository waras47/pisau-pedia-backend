package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/delivery/http/dto"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/delivery/http/middleware"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/repository"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/usecase"
	"github.com/pisaupediaprojek/pisau-pedia-backend/pkg/response"
)

// OfflineSaleHandler backs the admin Kasir (POS) page.
type OfflineSaleHandler struct {
	usecase *usecase.OfflineSaleUsecase
}

func NewOfflineSaleHandler(u *usecase.OfflineSaleUsecase) *OfflineSaleHandler {
	return &OfflineSaleHandler{usecase: u}
}

func (h *OfflineSaleHandler) ListProducts(c echo.Context) error {
	products, err := h.usecase.ListProducts(c.Request().Context())
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "failed to list products", nil)
	}
	return response.Success(c, http.StatusOK, "OK", dto.ToPosProductResponses(products))
}

func (h *OfflineSaleHandler) Create(c echo.Context) error {
	var req dto.CreateOfflineSaleRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if err := c.Validate(&req); err != nil {
		return response.Error(c, http.StatusUnprocessableEntity, "validation failed", err.Error())
	}
	userID, _ := c.Get(middleware.ContextKeyUserID).(string)
	sale, err := h.usecase.Create(c.Request().Context(), req.ToInput(userID))
	if err != nil {
		var stockErr *repository.InsufficientStockError
		switch {
		case errors.As(err, &stockErr):
			return response.Error(c, http.StatusConflict,
				fmt.Sprintf("Stok %s tidak cukup (tersisa %d, diminta %d)", stockErr.ProductName, stockErr.Available, stockErr.Requested), nil)
		case errors.Is(err, repository.ErrProductNotFound):
			return response.Error(c, http.StatusUnprocessableEntity, "Produk tidak ditemukan", nil)
		case errors.Is(err, usecase.ErrPosEmptySale):
			return response.Error(c, http.StatusUnprocessableEntity, "Keranjang kosong", nil)
		case errors.Is(err, usecase.ErrPosDiscountTooHigh):
			return response.Error(c, http.StatusUnprocessableEntity, "Diskon melebihi subtotal", nil)
		case errors.Is(err, usecase.ErrPosUnderpaid):
			return response.Error(c, http.StatusUnprocessableEntity, "Uang diterima kurang dari total", nil)
		}
		return response.Error(c, http.StatusInternalServerError, "failed to record sale", nil)
	}
	return response.Success(c, http.StatusCreated, "Sale recorded", dto.ToOfflineSaleResponse(sale))
}

func (h *OfflineSaleHandler) List(c echo.Context) error {
	day, err := h.usecase.ListDay(c.Request().Context(), c.QueryParam("date"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid date, use YYYY-MM-DD", nil)
	}
	return response.Success(c, http.StatusOK, "OK", dto.ToOfflineSaleDayResponse(day))
}

func (h *OfflineSaleHandler) GetByID(c echo.Context) error {
	sale, err := h.usecase.GetByID(c.Request().Context(), c.Param("id"))
	if errors.Is(err, repository.ErrOfflineSaleNotFound) {
		return response.Error(c, http.StatusNotFound, "sale not found", nil)
	}
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "failed to get sale", nil)
	}
	return response.Success(c, http.StatusOK, "OK", dto.ToOfflineSaleResponse(sale))
}

func (h *OfflineSaleHandler) Void(c echo.Context) error {
	var req dto.VoidOfflineSaleRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if err := c.Validate(&req); err != nil {
		return response.Error(c, http.StatusUnprocessableEntity, "Alasan pembatalan wajib diisi", err.Error())
	}
	sale, err := h.usecase.Void(c.Request().Context(), c.Param("id"), req.Reason)
	switch {
	case errors.Is(err, repository.ErrOfflineSaleNotFound):
		return response.Error(c, http.StatusNotFound, "sale not found", nil)
	case errors.Is(err, repository.ErrOfflineSaleAlreadyVoid):
		return response.Error(c, http.StatusConflict, "Penjualan ini sudah dibatalkan", nil)
	case err != nil:
		return response.Error(c, http.StatusInternalServerError, "failed to void sale", nil)
	}
	return response.Success(c, http.StatusOK, "Sale voided", dto.ToOfflineSaleResponse(sale))
}
