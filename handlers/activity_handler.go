package handlers

import (
	"activities/models"
	"activities/services"
	"github.com/gin-gonic/gin"
	criteria "github.com/turispro/go_criteria"
	"net/http"
)

type ActivityHandler struct {
	service *services.ActivityService
}

func NewActivityHandler(service *services.ActivityService) *ActivityHandler {
	return &ActivityHandler{service}
}

func (h *ActivityHandler) RegisterRoutes(router *gin.Engine) {
	a := router.Group("/api/v1/activities")
	{
		a.GET("", h.findAll)
		a.POST("", h.create)
		a.PUT("/:id", h.update)
		a.DELETE("/:id", h.delete)
	}
}

func (h *ActivityHandler) delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ActivityHandler) update(c *gin.Context) {
	id := c.Param("id")
	var activity models.Activity
	if err := c.BindJSON(&activity); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Update(id, activity); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusCreated)
}

func (h *ActivityHandler) create(c *gin.Context) {
	var activity models.Activity
	if err := c.BindJSON(&activity); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Create(activity); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusCreated)
}

func (h *ActivityHandler) findAll(c *gin.Context) {
	searchCriteria := criteria.MustFromUrl(c.Request.URL)
	activities, err := h.service.FindAll(searchCriteria)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusOK, activities)
}
