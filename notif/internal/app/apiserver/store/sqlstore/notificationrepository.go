package sqlstore

import (
	"encoding/json"
	"time"
)

type MissedNotification struct {
	ID               int64           `db:"id"`
	UserID           int64           `db:"user_id"`
	NotificationData json.RawMessage `db:"notification_data"`
	CreatedAt        time.Time       `db:"created_at"`
}

type NotificationRepository struct {
	store *Store
}

func (r *NotificationRepository) Create(userID int64, data []byte) error {
	query := "INSERT INTO missed_notifications (user_id, notification_data) VALUES ($1, $2)"
	_, err := r.store.db.Exec(query, userID, data)
	return err
}

func (r *NotificationRepository) FindAndClearByUser(userID int64) ([]json.RawMessage, error) {
	notifications := []MissedNotification{}

	tx, err := r.store.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := tx.Select(&notifications, "SELECT * FROM missed_notifications WHERE user_id = $1 ORDER BY created_at ASC", userID); err != nil {
		return nil, err
	}

	if len(notifications) > 0 {
		if _, err := tx.Exec("DELETE FROM missed_notifications WHERE user_id = $1", userID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	data := make([]json.RawMessage, len(notifications))
	for i, n := range notifications {
		data[i] = n.NotificationData
	}

	return data, nil
}
