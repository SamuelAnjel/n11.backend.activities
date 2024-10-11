package main

import (
	"activities/database"
	"activities/handlers"
	"activities/repositories"
	"activities/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"log"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println(err)
	}
}

func main() {
	router := gin.Default()
	router.Use(cors.Default())
	db, err := database.Start()
	if err != nil {
		panic(err)
	}
	activitiesRepository := repositories.NewActivitiesRepository(db)
	activityService := services.NewActivityService(activitiesRepository)
	activitiesHandler := handlers.NewActivityHandler(activityService)
	activitiesHandler.RegisterRoutes(router)

	ticketSaleRepository := repositories.NewTicketSaleRepository(db)
	counterRepo := repositories.NewCounterRepository(db)
	ticketSaleService := services.NewTicketSaleService(ticketSaleRepository, services.NewCounterService(counterRepo))
	ticketSaleHandler := handlers.NewTicketSaleHandler(ticketSaleService)
	ticketSaleHandler.RegisterRoutes(router)

	router.Run()

}
