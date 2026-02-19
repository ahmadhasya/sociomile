package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"sociomile/app/facades"
)

type M20260212035028CreateUsersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260212035028CreateUsersTable) Signature() string {
	return "20260212035028_create_users_table"
}

// Up Run the migrations.
func (r *M20260212035028CreateUsersTable) Up() error {
	if !facades.Schema().HasTable("users") {
		return facades.Schema().Create("users", func(table schema.Blueprint) {
			table.ID()
			table.String("email", 255)
			table.String("password", 255)
			table.String("role", 10)
			table.UnsignedBigInteger("tenant_id")
			table.TimestampsTz()

			table.Unique("email")
			table.Foreign("tenant_id").References("id").On("tenants").CascadeOnDelete()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260212035028CreateUsersTable) Down() error {
	return facades.Schema().DropIfExists("users")
}
