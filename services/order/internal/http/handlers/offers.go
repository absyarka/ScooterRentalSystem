package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/andrey300902/system_design_group_1/services/order/internal/http/models"
	usecases "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers"
	offersModels "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers/models"
)

type OffersHandler struct {
	offersUsecase      usecases.OffersUsecaseInterface
	idempotencyHandler IdempotencyHandler
}

func NewOffersHandler(offersUsecase usecases.OffersUsecaseInterface, idempotencyHandler IdempotencyHandler) OffersHandler {
	return OffersHandler{
		offersUsecase:      offersUsecase,
		idempotencyHandler: idempotencyHandler,
	}
}

func (h *OffersHandler) CreateOfferRequest(c echo.Context) error {
	offerCreate := new(models.OfferCreateRequest)
	if err := c.Bind(offerCreate); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := offerCreate.Validate(); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	var offerCreateRequest offersModels.OfferCreateRequest
	if fromReqErr := offerCreateRequest.FromRequest(offerCreate); fromReqErr != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": fromReqErr.Error()})
	}

	offer, err := h.offersUsecase.CreateOffer(c.Request().Context(), offerCreateRequest)
	if err != nil {
		return handleError(c, err)
	}

	offerCreateResponse := models.OfferCreateResponseFromModel(offer)
	return c.JSON(http.StatusOK, offerCreateResponse)
}
