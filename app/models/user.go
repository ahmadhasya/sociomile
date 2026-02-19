package models

import (
	"github.com/goravel/framework/database/orm"
)

type User struct {
	orm.Model
	Email    string  `json:"email"`
	Password string  `json:"-"`
	Role     string  `json:"role"`
	TenantID uint    `json:"tenant_id"`
	Tenant   *Tenant `json:"-"`
}
