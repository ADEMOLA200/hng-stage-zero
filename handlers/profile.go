package handlers

import (
	"log"
	"net/http"

	"github.com/ADEMOLA200/hng-stage-zero/models"
	"github.com/ADEMOLA200/hng-stage-zero/services"
	"github.com/ADEMOLA200/hng-stage-zero/utils"
	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
    catFactService *services.CatFactService
}

func NewProfileHandler() *ProfileHandler {
    return &ProfileHandler{
        catFactService: services.NewCatFactService(),
    }
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
    timestamp := utils.GetCurrentUTCTime()

    // Fetch random cat fact
    catFact, err := h.catFactService.GetRandomFact()
    if err != nil {
        log.Printf("Error fetching cat fact: %v", err)
		// If the api is down we default to this
        catFact = "Cats are wonderful, but the fact service is temporarily unavailable."
    }

    response := models.ProfileResponse{
        Status: "success",
        User: models.User{
            Email: "odukoyaabdullahi01@gmail.com",
            Name:  "Odukoya Abdullahi Ademola",
            Stack: "Go/Gin",
        },
        Timestamp: timestamp,
        Fact:      catFact,
    }

    c.JSON(http.StatusOK, response)
}
