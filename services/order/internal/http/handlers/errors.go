package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

func handleError(c echo.Context, err error) error {
	switch err {
	case models.ErrOrderAlreadyFinished:
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case models.ErrOrderNotActive:
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case models.ErrOfferExpired:
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case models.ErrOfferAlreadyTaken:
		return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case models.ErrIdempotencyKeyAlreadyProcessed:
		return c.JSON(http.StatusConflict, map[string]string{"error": "operation already processed"})
	}

	return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}
