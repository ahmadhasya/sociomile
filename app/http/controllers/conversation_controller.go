package controllers

import (
	"math"
	"sociomile/app/facades"
	"sociomile/app/models"
	"strconv"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"
)

type ConversationController struct {
	// Dependent services
}

func NewConversationController() *ConversationController {
	return &ConversationController{
		// Inject services
	}
}

func (r *ConversationController) GetAgents(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	var users []models.User

	err = facades.Orm().Query().Where("role", "agent").Where("tenant_id", user.TenantID).Get(&users)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	return ctx.Response().Status(200).Json(users)
}

func (r *ConversationController) GetConversations(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	page, _ := strconv.Atoi(ctx.Request().Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Request().Query("limit", "10"))
	assigned_agent_id, _ := strconv.Atoi(ctx.Request().Query("assigned_agent_id", "0"))
	status := ctx.Request().Query("status")

	var conversations []models.Conversation
	var total int64

	query := facades.Orm().Query().With("AssignedAgent").Where("tenant_id", user.TenantID).OrderBy("id", "desc")

	if status != "" {
		query = query.Where("status", status)
	}

	if assigned_agent_id > 0 {
		query = query.Where("assigned_agent_id", assigned_agent_id)
	}

	query.Paginate(int(page), int(limit), &conversations, &total)

	return ctx.Response().Status(200).Json(http.Json{
		"page":       page,
		"limit":      limit,
		"total":      total,
		"total_page": math.Ceil(float64(total) / float64(limit)),
		"data":       conversations,
	})
}

func (r *ConversationController) DetailConversations(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	id := ctx.Request().RouteInt("id")

	var conversation models.Conversation

	err = facades.Orm().Query().With("AssignedAgent").Where("tenant_id", user.TenantID).FindOrFail(&conversation, id)
	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	var messages []models.Message

	err = facades.Orm().Query().Where("conversation_id", id).Get(&messages)
	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	var ticket models.Ticket

	err = facades.Orm().Query().Where("conversation_id", id).First(&ticket)
	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	var ticket_result any

	if ticket.ID > 0 {
		ticket_result = ticket
	}

	return ctx.Response().Status(200).Json(http.Json{
		"status":            conversation.Status,
		"customer_id":       conversation.CustomerID,
		"assigned_agent_id": conversation.AssignedAgentID,
		"tenant_id":         conversation.TenantID,
		"assigned_agent":    conversation.AssignedAgent,
		"messages":          messages,
		"ticket":            ticket_result,
	})
}

func (r *ConversationController) Assign(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	id := ctx.Request().RouteInt("id")

	var conversation models.Conversation

	err = facades.Orm().Query().Where("tenant_id", user.TenantID).FindOrFail(&conversation, id)

	if err != nil {
		return ctx.Response().Status(404).Json(http.Json{
			"message": err.Error(),
		})
	}

	if conversation.AssignedAgentID != nil {
		return ctx.Response().Status(409).Json(http.Json{
			"message": "Conversation already assigned",
		})
	}

	conversation.AssignedAgentID = &user.ID
	conversation.Status = "assigned"

	facades.Orm().Query().Save(&conversation)

	return ctx.Response().Status(200).Json(conversation)
}

func (r *ConversationController) Message(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	id := ctx.Request().RouteInt("id")

	validator, err := ctx.Request().Validate(map[string]string{
		"message": "required",
	})

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	if validator.Fails() {
		return ctx.Response().Status(400).Json(http.Json{
			"message": "Unprocessable Entity",
			"data":    validator.Errors().All(),
		})
	}

	message_text := ctx.Request().Input("message")

	var conversation models.Conversation

	err = facades.Orm().Query().Where("assigned_agent_id", user.ID).FindOrFail(&conversation, id)

	if err != nil {
		return ctx.Response().Status(404).Json(http.Json{
			"message": err.Error(),
		})
	}

	message := models.Message{
		Message:        message_text,
		SenderType:     "agent",
		ConversationID: uint(id),
	}

	err = facades.Orm().Query().Save(&message)

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	return ctx.Response().Status(200).Json(message)
}

func (r *ConversationController) Escalate(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	id := ctx.Request().RouteInt("id")

	validator, err := ctx.Request().Validate(map[string]string{
		"title":       "required",
		"description": "required",
		"priority":    "required",
	})

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	if validator.Fails() {
		return ctx.Response().Status(400).Json(http.Json{
			"message": "Unprocessable Entity",
			"data":    validator.Errors().All(),
		})
	}

	title := ctx.Request().Input("title")
	description := ctx.Request().Input("description")
	priority := ctx.Request().Input("priority")

	var conversation models.Conversation

	err = facades.Orm().Query().Where("assigned_agent_id", user.ID).Where("tenant_id", user.TenantID).FindOrFail(&conversation, id)

	if err != nil {
		return ctx.Response().Status(404).Json(http.Json{
			"message": err.Error(),
		})
	}

	ticket_exists, err := facades.Orm().Query().Model(&models.Ticket{}).Where("conversation_id", id).Exists()

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	if ticket_exists {
		return ctx.Response().Status(409).Json(http.Json{
			"message": "This conversation already has ticket",
		})
	}

	ticket := models.Ticket{
		Title:           title,
		Description:     description,
		Status:          "open",
		Priority:        priority,
		AssignedAgentID: user.ID,
		TenantID:        conversation.TenantID,
		ConversationID:  conversation.ID,
	}

	err = facades.Orm().Query().Save(&ticket)

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	return ctx.Response().Status(200).Json(ticket)
}

func (r *ConversationController) UpdateStatus(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	id := ctx.Request().RouteInt("id")

	validator, err := ctx.Request().Validate(map[string]string{
		"status": "required",
	})

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	if validator.Fails() {
		return ctx.Response().Status(400).Json(http.Json{
			"message": "Unprocessable Entity",
			"data":    validator.Errors().All(),
		})
	}

	status := ctx.Request().Input("status")

	err = facades.Orm().Transaction(func(tx orm.Query) error {
		var conversation models.Conversation

		err = facades.Orm().Query().WhereNotNull("assigned_agent_id").Where("tenant_id", user.TenantID).FindOrFail(&conversation, id)
		if err != nil {
			return err
		}

		var ticket models.Ticket

		err = facades.Orm().Query().Where("conversation_id", id).WhereNotIn("status", []any{"closed"}).FirstOrFail(&ticket)
		if err != nil {
			return err
		}

		ticket.Status = status

		if status == "closed" || status == "resolved" {
			conversation.Status = "closed"
			err = facades.Orm().Query().Save(&conversation)
			if err != nil {
				return err
			}
		}

		err = facades.Orm().Query().Save(&ticket)
		return err
	})

	if err != nil {
		return ctx.Response().Status(400).Json(http.Json{
			"message": err.Error(),
		})
	}

	var ticket models.Ticket

	facades.Orm().Query().Where("conversation_id", id).First(&ticket)

	return ctx.Response().Status(200).Json(ticket)
}

func (r *ConversationController) GetTickets(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	page, _ := strconv.Atoi(ctx.Request().Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Request().Query("limit", "10"))
	assigned_agent_id, _ := strconv.Atoi(ctx.Request().Query("assigned_agent_id", "0"))
	status := ctx.Request().Query("status")

	var tickets []models.Ticket
	var total int64

	query := facades.Orm().Query().With("Conversation").With("Conversation.AssignedAgent").Where("tenant_id", user.TenantID)

	if status != "" {
		query = query.Where("status", status)
	}

	if assigned_agent_id > 0 {
		query = query.Where("assigned_agent_id", assigned_agent_id)
	}

	query.Paginate(int(page), int(limit), &tickets, &total)

	return ctx.Response().Status(200).Json(http.Json{
		"page":       page,
		"limit":      limit,
		"total":      total,
		"total_page": math.Ceil(float64(total) / float64(limit)),
		"data":       tickets,
	})
}

func (r *ConversationController) DetailTickets(ctx http.Context) http.Response {
	var user models.User
	err := facades.Auth(ctx).User(&user)
	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": err.Error(),
		})
	}

	id := ctx.Request().RouteInt("id")

	var ticket models.Ticket

	err = facades.Orm().Query().With("Conversation").Where("tenant_id", user.TenantID).FindOrFail(&ticket, id)
	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	return ctx.Response().Status(200).Json(ticket)
}
