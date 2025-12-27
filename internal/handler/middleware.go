package handler

import (
	"errors"
	"file-storage-service/internal/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeader = "Authorization"
	idName              = "id"
	roleName            = "role"
)

func (h *Handler) userIdentity(c *gin.Context) {
	header := c.GetHeader(authorizationHeader)
	if header == "" {
		response.NewErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if !strings.HasPrefix(header, "Bearer ") {
		response.NewErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return
	}

	token := header[7:]

	user, err := h.services.ParseToken(token)

	if err != nil {
		response.NewErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	c.Set(idName, user.Id)
	c.Set(roleName, user.Role)
}

func getUserId(c *gin.Context) (int, error) {
	id, ok := c.Get(idName)
	if !ok {
		response.NewErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, errors.New("Unauthorized")
	}

	idCon, ok := id.(int)
	if !ok {
		response.NewErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, errors.New("Unauthorized")
	}

	return idCon, nil
}

func (h *Handler) roleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get(roleName)
		if !ok {
			response.NewErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		role, ok = role.(string)
		if !ok {
			response.NewErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		for _, r := range roles {
			if r == role {
				return
			}
		}
		response.NewErrorResponse(c, http.StatusForbidden, "Forbidden")
	}
}
