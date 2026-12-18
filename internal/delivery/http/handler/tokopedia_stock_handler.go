package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/delivery/http/dto"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/usecase"
	"github.com/pisaupediaprojek/pisau-pedia-backend/pkg/response"
)

type TokopediaStockHandler struct {
	usecase *usecase.TokopediaStockUsecase
}

func NewTokopediaStockHandler(u *usecase.TokopediaStockUsecase) *TokopediaStockHandler {
	return &TokopediaStockHandler{usecase: u}
}

// Apply is called by the n8n sync (integration key auth) with the
// Tokopedia order lines it saw since its last run.
func (h *TokopediaStockHandler) Apply(c echo.Context) error {
	var req dto.ApplyTokopediaStockRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", nil)
	}
	if err := c.Validate(&req); err != nil {
		return response.Error(c, http.StatusUnprocessableEntity, "validation failed", err.Error())
	}
	results, err := h.usecase.Apply(c.Request().Context(), req.ToLines())
	if err != nil {
		// Lines before the failing one are committed and listed, so the
		// caller can resend everything: they come back as "duplicate".
		return response.Error(c, http.StatusInternalServerError, "failed to apply tokopedia stock", dto.ToTokopediaStockEventResponses(results))
	}
	return response.Success(c, http.StatusOK, "OK", dto.ToTokopediaStockEventResponses(results))
}

// ListRecent backs the admin Integrasi Tokopedia panel.
func (h *TokopediaStockHandler) ListRecent(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	events, err := h.usecase.ListRecent(c.Request().Context(), limit)
	if err != nil {
		return response.Error(c, http.StatusInternalServerError, "failed to list tokopedia stock events", nil)
	}
	return response.Success(c, http.StatusOK, "OK", dto.ToTokopediaStockEventResponses(events))
}
