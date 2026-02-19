package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"sociomile/app/facades"
)

type M20260218104419CreateMessagesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260218104419CreateMessagesTable) Signature() string {
	return "20260218104419_create_messages_table"
}

// Up Run the migrations.
func (r *M20260218104419CreateMessagesTable) Up() error {
	if !facades.Schema().HasTable("messages") {
		return facades.Schema().Create("messages", func(table schema.Blueprint) {
			table.ID()
			table.String("message")
			table.String("sender_type")
			table.UnsignedBigInteger("conversation_id")
			table.TimestampsTz()

			table.Foreign("conversation_id").References("id").On("conversations").CascadeOnDelete()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260218104419CreateMessagesTable) Down() error {
	return facades.Schema().DropIfExists("messages")
}
