package seeders

import (
	"sociomile/app/facades"
	"sociomile/app/models"
)

type CreateUsers struct {
}

// Signature The name and signature of the seeder.
func (s *CreateUsers) Signature() string {
	return "CreateUsers"
}

// Run executes the seeder logic.
func (s *CreateUsers) Run() error {
	password, err := facades.Hash().Make("123")

	if err != nil {
		return err
	}

	tenant := models.Tenant{
		Name: "Tenant 1",
	}

	err = facades.Orm().Query().Create(&tenant)

	if err != nil {
		return err
	}

	user := models.User{
		Email:    "admin@gmail.com",
		Password: password,
		Role:     "admin",
		TenantID: tenant.ID,
	}

	err = facades.Orm().Query().Create(&user)

	if err != nil {
		return err
	}

	agent := models.User{
		Email:    "agent@gmail.com",
		Password: password,
		Role:     "agent",
		TenantID: tenant.ID,
	}

	facades.Orm().Query().Create(&agent)

	tenant_2 := models.Tenant{
		Name: "Tenant 2",
	}

	err = facades.Orm().Query().Create(&tenant_2)

	if err != nil {
		return err
	}

	user_2 := models.User{
		Email:    "admin2@gmail.com",
		Password: password,
		Role:     "admin",
		TenantID: tenant_2.ID,
	}

	err = facades.Orm().Query().Create(&user_2)

	if err != nil {
		return err
	}

	agent_2 := models.User{
		Email:    "agent2@gmail.com",
		Password: password,
		Role:     "agent",
		TenantID: tenant_2.ID,
	}

	return facades.Orm().Query().Create(&agent_2)
}
