package controllers

import (
	"sociomile/app/facades"
	"sociomile/app/models"
	"strconv"

	"github.com/goravel/framework/contracts/http"
)

type MessageController struct {
	// Dependent services
}

func NewMessageController() *MessageController {
	return &MessageController{
		// Inject services
	}
}

func (r *MessageController) Webhook(ctx http.Context) http.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"tenant_id":            "required",
		"customer_external_id": "required",
		"message":              "required",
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

	tenant_id, _ := strconv.Atoi(ctx.Request().Input("tenant_id"))
	customer_external_id := ctx.Request().Input("customer_external_id")
	message_text := ctx.Request().Input("message")

	var tenant models.Tenant

	err = facades.Orm().Query().FindOrFail(&tenant, tenant_id)
	if err != nil {
		return ctx.Response().Status(404).Json(http.Json{
			"message": err.Error(),
		})
	}

	var conversation models.Conversation

	facades.Orm().Query().Where("tenant_id", tenant_id).
		Where("customer_id", customer_external_id).
		WhereNotIn("status", []any{"closed"}).
		First(&conversation)

	if conversation.ID == 0 {
		conversation = models.Conversation{
			TenantID:   uint(tenant_id),
			CustomerID: customer_external_id,
			Status:     "open",
		}
		err = facades.Orm().Query().Save(&conversation)
		if err != nil {
			return ctx.Response().Status(500).Json(http.Json{
				"message": err.Error(),
			})
		}
	}

	message := models.Message{
		SenderType:     "customer",
		Message:        message_text,
		ConversationID: conversation.ID,
		Conversation:   &conversation,
	}

	err = facades.Orm().Query().Save(&message)

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": err.Error(),
		})
	}

	return ctx.Response().Status(200).Json(message)
}
