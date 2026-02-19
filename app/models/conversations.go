package models

import (
	"github.com/goravel/framework/database/orm"
)

type Conversation struct {
	orm.Model
	Status          string  `json:"status"`
	CustomerID      string  `json:"customer_id"`
	AssignedAgentID *uint   `json:"assigned_agent_id"`
	TenantID        uint    `json:"tenant_id"`
	AssignedAgent   *User   `json:"assigned_agent"`
	Tenant          *Tenant `json:"-"`
}
