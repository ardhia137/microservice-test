package http

import (
	"github.com/gin-gonic/gin"
	"microservice-test/auth-service/internal/service"
	jwtc "microservice-test/pkg/common/jwt"
	"net/http"
	"time"
)

type Handler struct {
	Svc    *service.AuthService
	Secret string
}

type registerReq struct{ Email, Name, Password string }

// @Summary Register
// @Tags Auth
// @Accept json
// @Produce json
// @Param data body registerReq true "payload"
// @Success 201 {object} map[string]any
// @Router /user/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req registerReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := h.Svc.Register(c, req.Email, req.Name, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": u.ID, "email": u.Email, "name": u.Name, "roles": u.Roles})
}

type loginReq struct{ Email, Password string }

// @Summary Login
// @Tags Auth
// @Accept json
// @Produce json
// @Param data body loginReq true "payload"
// @Success 200 {object} map[string]string
// @Router /user/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tok, refresh, err := h.Svc.Login(c, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": tok, "refresh_token": refresh})
}

// @Summary Me
// @Tags Auth
// @Security Bearer
// @Produce json
// @Success 200 {object} map[string]any
// @Router /user/me [get]
func (h *Handler) Me(c *gin.Context) {
	tok := c.GetHeader("Authorization")
	if tok == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}
	claims, err := jwtc.Parse(h.Secret, trimBearer(tok))
	if err != nil || h.Svc.IsBlacklisted(c, claims.JTI) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": claims.UserID, "roles": claims.Roles})
}

// @Summary Logout
// @Tags Auth
// @Security Bearer
// @Produce json
// @Success 204 {string} string ""
// @Router /user/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	tok := c.GetHeader("Authorization")
	claims, err := jwtc.Parse(h.Secret, trimBearer(tok))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	if err := h.Svc.Logout(c, claims.JTI, time.Until(claims.ExpiresAt.Time)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func trimBearer(s string) string {
	if len(s) > 7 && s[:7] == "Bearer " {
		return s[7:]
	}
	return s
}
