package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"sociomile/app/facades"
)

type M20260218104432CreateTicketsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260218104432CreateTicketsTable) Signature() string {
	return "20260218104432_create_tickets_table"
}

// Up Run the migrations.
func (r *M20260218104432CreateTicketsTable) Up() error {
	if !facades.Schema().HasTable("tickets") {
		return facades.Schema().Create("tickets", func(table schema.Blueprint) {
			table.ID()
			table.String("title")
			table.String("description")
			table.String("status").Default("open")
			table.String("priority")
			table.UnsignedBigInteger("conversation_id")
			table.UnsignedBigInteger("tenant_id")
			table.UnsignedBigInteger("assigned_agent_id")
			table.TimestampsTz()

			table.Foreign("conversation_id").References("id").On("conversations").CascadeOnDelete()
			table.Foreign("tenant_id").References("id").On("tenants").CascadeOnDelete()
			table.Foreign("assigned_agent_id").References("id").On("users").CascadeOnDelete()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260218104432CreateTicketsTable) Down() error {
	return facades.Schema().DropIfExists("tickets")
}
