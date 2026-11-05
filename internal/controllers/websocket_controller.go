package controllers

import (
	"fanfiction.moe/internal/ws"

	"github.com/gofiber/fiber/v3"
)

func (s *Service) getAllWebSocketRoutes() []FSetupRoute {
	return []FSetupRoute{
		s.setupWebSocket,
	}
}

func (s *Service) setupWebSocket(r fiber.Router) {
	r.Get("/ws", ws.Handler(s.Hub, s.SessionManager, s.AuthzService, s.SettingsService, s.ChatService))
}
