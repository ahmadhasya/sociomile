package models

import (
	"github.com/goravel/framework/database/orm"
)

type Ticket struct {
	orm.Model
	Title           string        `json:"title"`
	Description     string        `json:"description"`
	Status          string        `json:"status"`
	Priority        string        `json:"priority"`
	AssignedAgentID uint          `json:"assigned_agent_id"`
	AssignedAgent   *User         `json:"-"`
	TenantID        uint          `json:"tenant_id"`
	Tenant          *Tenant       `json:"-"`
	ConversationID  uint          `json:"conversation_id"`
	Conversation    *Conversation `json:"conversation"`
}
