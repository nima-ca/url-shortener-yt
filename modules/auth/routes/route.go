package routes

import (
	"urlshortener/modules/auth/handler"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoute(router fiber.Router) {
	authGroup := router.Group("/auth")

	authGroup.Post("/register", handler.Register)
	authGroup.Post("/login", handler.Login)
}
