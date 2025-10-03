package model

import (
	"database/sql"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Dialogue struct {
	ID            int64         `json:"id" db:"id"`
	Sender1ID     int64         `json:"sender_1_id" db:"sender_1_id"`
	Getter2ID     int64         `json:"getter_2_id" db:"getter_2_id"`
	CreatedAt     time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at" db:"updated_at"`
	LastMessageID sql.NullInt64 `json:"last_message_id" db:"last_message_id"`
}

type Messages struct {
	ID         int64     `json:"id" db:"id"`
	DialogID   int64     `json:"dialog_id" db:"dialog_id"`
	FromUserID int64     `json:"from_user_id" db:"from_user_id"`
	ToUserID   int64     `json:"to_user_id" db:"to_user_id"`
	Text       string    `json:"text" db:"text"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

func (m *Messages) Validate() error {
	return validation.ValidateStruct(
		m,
		validation.Field(&m.Text, validation.Required, validation.RuneLength(1, 10000)),
		validation.Field(&m.FromUserID, validation.Required),
		validation.Field(&m.ToUserID, validation.Required),
	)
}

func (d *Dialogue) Validate() error {
	return validation.ValidateStruct(
		d,
		validation.Field(&d.Sender1ID, validation.Required),
		validation.Field(&d.Getter2ID, validation.Required),
	)
}
