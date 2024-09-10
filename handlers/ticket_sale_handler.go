package handlers

import (
	"activities/models"
	"activities/services"
	"github.com/gin-gonic/gin"
	criteria "github.com/turispro/go_criteria"
	"net/http"
)

type TicketSaleHandler struct {
	service *services.TicketSaleService
}

func NewTicketSaleHandler(service *services.TicketSaleService) *TicketSaleHandler {
	return &TicketSaleHandler{service: service}
}

func (t *TicketSaleHandler) RegisterRoutes(router *gin.Engine) {
	ts := router.Group("/api/v1/activities")
	{
		ts.GET("/:id/tickets", t.findAll)
		ts.GET("/:id/excel", t.generateExcel)
		ts.POST("/ticket-sale", t.createTicket)
		ts.PUT("ticket-sale/:id", t.updateTicket)
		ts.DELETE("ticket-sale/:id", t.deleteTicket)
	}
}

func (t *TicketSaleHandler) findAll(c *gin.Context) {
	id := c.Param("id")
	filter := criteria.MustFromUrl(c.Request.URL)
	tickets, err := t.service.FindAll(id, filter)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tickets)
}

func (t *TicketSaleHandler) createTicket(c *gin.Context) {
	var ticket models.Ticket
	if err := c.BindJSON(&ticket); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := t.service.Create(ticket)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (t *TicketSaleHandler) updateTicket(c *gin.Context) {
	id := c.Param("id")
	var ticket models.Ticket
	if err := c.BindJSON(&ticket); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := t.service.Update(id, ticket); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusCreated)
}

func (t *TicketSaleHandler) deleteTicket(c *gin.Context) {
	id := c.Param("id")
	if err := t.service.Delete(id); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (t *TicketSaleHandler) generateExcel(c *gin.Context) {
	id := c.Param("id")
	extended := c.Query("extended")
	excel, err := t.service.GenerateExcel(id, extended)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment;filename=reporte_vouchers.xlsx")
	c.Header("File-Name", "reporte_vouchers.xlsx")
	if err := excel.Write(c.Writer); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
