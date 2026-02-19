package models

import (
	"github.com/goravel/framework/database/orm"
)

type Message struct {
	orm.Model
	Message        string        `json:"message"`
	SenderType     string        `json:"sender_type"`
	ConversationID uint          `json:"conversation_id"`
	Conversation   *Conversation `json:"-"`
}
