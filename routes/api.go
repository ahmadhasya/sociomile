package routes

import (
	"sociomile/app/facades"
	"sociomile/app/http/controllers"
	"sociomile/app/http/middleware"
)

func Api() {
	loginController := controllers.NewLoginController()
	messageController := controllers.NewMessageController()
	conversationController := controllers.NewConversationController()

	facades.Route().Post("/api/login", loginController.Login)
	facades.Route().Middleware(middleware.CheckAuth("")).Get("/api/self", loginController.Self)
	facades.Route().Post("/api/channel/webhook", messageController.Webhook)

	facades.Route().Middleware(middleware.CheckAuth("")).Get("/api/agents", conversationController.GetAgents)
	facades.Route().Middleware(middleware.CheckAuth("")).Get("/api/conversations", conversationController.GetConversations)
	facades.Route().Middleware(middleware.CheckAuth("")).Get("/api/conversations/{id}", conversationController.DetailConversations)
	facades.Route().Middleware(middleware.CheckAuth("agent")).Patch("/api/conversations/{id}/assign", conversationController.Assign)
	facades.Route().Middleware(middleware.CheckAuth("agent")).Post("/api/conversations/{id}/messages", conversationController.Message)
	facades.Route().Middleware(middleware.CheckAuth("agent")).Post("/api/conversations/{id}/escalate", conversationController.Escalate)
	facades.Route().Middleware(middleware.CheckAuth("admin")).Patch("/api/conversations/{id}/status", conversationController.UpdateStatus)
	facades.Route().Middleware(middleware.CheckAuth("")).Get("/api/tickets", conversationController.GetTickets)
	facades.Route().Middleware(middleware.CheckAuth("")).Get("/api/tickets/{id}", conversationController.DetailTickets)
}
