package store

import (
	"context"

	"messenger.com/chat/internal/app/model"
)

type Store interface {
	Dialogue() DialogueRepository
	Message() MessageRepository
}

type DialogueRepository interface {
	Create(d *model.Dialogue) error
	Find(id int64) (*model.Dialogue, error)
	FindByUsers(senderID, getterID int64) (*model.Dialogue, error)
	UpdateLastMessage(dialogueID, messageID int64) error
	GetUserDialogs(userID int64) ([]*model.Dialogue, error)
	Delete(dialogID int64, userID int64) error
}

type MessageRepository interface {
	Create(m *model.Messages) error
	Find(id int64) (*model.Messages, error)
	GetLastMessages(ctx context.Context, dialogueID int64, limit, offset int) ([]*model.Messages, error)
	Delete(messageID int64, userID int64) error
}
