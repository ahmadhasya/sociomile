package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"sociomile/app/facades"
)

type M20260218104405CreateConversationsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260218104405CreateConversationsTable) Signature() string {
	return "20260218104405_create_conversations_table"
}

// Up Run the migrations.
func (r *M20260218104405CreateConversationsTable) Up() error {
	if !facades.Schema().HasTable("conversations") {
		return facades.Schema().Create("conversations", func(table schema.Blueprint) {
			table.ID()
			table.String("customer_id")
			table.String("status").Default("open")
			table.UnsignedBigInteger("assigned_agent_id").Nullable()
			table.UnsignedBigInteger("tenant_id")
			table.TimestampsTz()

			table.Foreign("tenant_id").References("id").On("tenants").CascadeOnDelete()
			table.Foreign("assigned_agent_id").References("id").On("users").CascadeOnDelete()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260218104405CreateConversationsTable) Down() error {
	return facades.Schema().DropIfExists("conversations")
}
