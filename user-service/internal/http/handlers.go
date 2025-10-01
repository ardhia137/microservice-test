package http

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"microservice-test/user-service/internal/model"
	"microservice-test/user-service/internal/service"
	"net/http"
)

type Handler struct{ Svc *service.UserService }

// @Produce json
// @Success 200 {array} model.User
// @Router /users [get]
func (h *Handler) List(c *gin.Context) {
	us, err := h.Svc.List(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, us)
}

// @Summary Get user by ID
// @Tags Users
// @Security Bearer
// @Produce json
// @Param id path string true "id"
// @Success 200 {object} model.User
// @Router /users/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	id := c.Param("id")
	u, err := h.Svc.Get(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, u)
}

// @Summary Create user (admin)
// @Tags Users
// @Security Bearer
// @Accept json
// @Produce json
// @Param data body model.User true "payload"
// @Success 201 {object} model.User
// @Router /users [post]
func (h *Handler) Create(c *gin.Context) {
	var u model.User
	if err := c.BindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.Create(c, &u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, u)
}

// @Summary Update user (admin)
// @Tags Users
// @Security Bearer
// @Accept json
// @Produce json
// @Param id path string true "id"
// @Param data body map[string]interface{} true "payload"
// @Success 204 {string} string ""
// @Router /users/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	var m map[string]interface{}
	if err := c.BindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.Update(c, id, bson.M(m)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Delete user (admin)
// @Tags Users
// @Security Bearer
// @Param id path string true "id"
// @Success 204 {string} string ""
// @Router /users/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.Svc.Delete(c, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
