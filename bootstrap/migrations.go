package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"sociomile/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20260212034010CreateTenantsTable{},
		&migrations.M20260212035028CreateUsersTable{},
		&migrations.M20260218104405CreateConversationsTable{},
		&migrations.M20260218104419CreateMessagesTable{},
		&migrations.M20260218104432CreateTicketsTable{},
	}
}
