package routes

import (
	"urlshortener/internal/middlewares"
	"urlshortener/modules/link/handler"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoute(router fiber.Router) {

	linkGroup := router.Group("/link")

	linkGroup.Post("/", middlewares.AuthMiddleware, handler.CreateLink)
	linkGroup.Delete("/:id", middlewares.AuthMiddleware, handler.DeleteLink)
	linkGroup.Get("/", middlewares.AuthMiddleware, handler.GetAllLinks)

	router.Get("/:code", handler.RedirectToLink)
}
