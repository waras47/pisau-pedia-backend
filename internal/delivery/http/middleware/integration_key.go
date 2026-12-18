package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/labstack/echo/v4"
)

// IntegrationKey guards machine-to-machine endpoints (the n8n sync) with a
// shared secret sent in the X-Integration-Key header. With no key
// configured the endpoints stay closed rather than open.
func IntegrationKey(key string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if len(key) < 32 {
				return echo.NewHTTPError(http.StatusServiceUnavailable, "integration is not configured")
			}
			got := c.Request().Header.Get("X-Integration-Key")
			if subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid integration key")
			}
			return next(c)
		}
	}
}
