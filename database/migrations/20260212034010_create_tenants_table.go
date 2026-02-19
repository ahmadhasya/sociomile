package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"sociomile/app/facades"
)

type M20260212034010CreateTenantsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260212034010CreateTenantsTable) Signature() string {
	return "20260212034010_create_tenants_table"
}

// Up Run the migrations.
func (r *M20260212034010CreateTenantsTable) Up() error {
	if !facades.Schema().HasTable("tenants") {
		return facades.Schema().Create("tenants", func(table schema.Blueprint) {
			table.ID()
			table.String("name")
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260212034010CreateTenantsTable) Down() error {
	return facades.Schema().DropIfExists("tenants")
}
