package models

import (
	"github.com/goravel/framework/database/orm"
)

type Tenant struct {
	orm.Model
	Name string `json:"name"`
}
