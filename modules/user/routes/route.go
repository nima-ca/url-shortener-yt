package routes

import (
	"urlshortener/internal/middlewares"
	"urlshortener/modules/user/handler"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoute(router fiber.Router) {
	userGroup := router.Group("/user")

	userGroup.Get("/profile", middlewares.AuthMiddleware, handler.GetProfile)
	userGroup.Patch("/profile", middlewares.AuthMiddleware, handler.UpdateProfile)
}
