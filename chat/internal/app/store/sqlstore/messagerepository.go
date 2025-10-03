package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"messenger.com/chat/internal/app/model"

	"messenger.com/chat/internal/app/kafka"
)

type MessageRepository struct {
	store *Store
}

func NewMessageRepository(store *Store) *MessageRepository {
	return &MessageRepository{
		store: store,
	}
}

func (r *MessageRepository) Create(m *model.Messages) error {
	tx, err := r.store.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	dialogue, err := r.store.Dialogue().FindByUsers(m.FromUserID, m.ToUserID)
	if err != nil {
		return err
	}

	if dialogue == nil {
		dialogue = &model.Dialogue{
			Sender1ID: m.FromUserID,
			Getter2ID: m.ToUserID,
		}
		if err := r.store.Dialogue().Create(dialogue); err != nil {
			return err
		}
	}
	m.DialogID = dialogue.ID

	query := `INSERT INTO messages (dialog_id, from_user_id, to_user_id, text) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	if err := tx.QueryRowx(query, m.DialogID, m.FromUserID, m.ToUserID, m.Text).Scan(&m.ID, &m.CreatedAt); err != nil {
		return err
	}

	if _, err := tx.Exec("UPDATE dialogues SET last_message_id = $1, updated_at = NOW() WHERE id = $2", m.ID, dialogue.ID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	if r.store.redis != nil {
		key := getDialogueRedisKey(dialogue.ID)
		r.store.redis.Del(context.Background(), key)
	}

	if r.store.kafkaProducer != nil {
		sender, err := r.store.authClient.FindUserByID(context.Background(), m.FromUserID)
		if err != nil {
			log.Printf("ошибка: не удалось получить отправителя для уведомления: %v\n", err)
			return nil
		}

		notification := &kafka.Notification{
			MessageID:     m.ID,
			FromUserID:    m.FromUserID,
			FromUserLogin: sender.Login,
			ToUserID:      m.ToUserID,
			Text:          m.Text,
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := r.store.kafkaProducer.SendNotification(ctx, notification); err != nil {
				log.Printf("ошибка: не удалось отправить уведомление в Kafka: %v\n", err)
			}
		}()
	}

	return nil
}

func (r *MessageRepository) Find(id int64) (*model.Messages, error) {
	msg := &model.Messages{}
	query := `SELECT * FROM messages WHERE id = $1`
	if err := r.store.db.Get(msg, query, id); err != nil {
		return nil, err
	}
	return msg, nil
}

func (r *MessageRepository) GetLastMessages(ctx context.Context, dialogueID int64, limit, offset int) ([]*model.Messages, error) {
	if r.store.redis != nil && offset == 0 && limit <= 50 {
		key := getDialogueRedisKey(dialogueID)
		cachedData, err := r.store.redis.LRange(ctx, key, 0, -1).Result()
		if err == nil && len(cachedData) > 0 {
			msgs := make([]*model.Messages, 0, len(cachedData))
			for _, item := range cachedData {
				var msg model.Messages
				if json.Unmarshal([]byte(item), &msg) == nil {
					msgs = append(msgs, &msg)
				}
			}
			return msgs, nil
		}
	}

	msgs := []*model.Messages{}
	query := `SELECT * FROM messages WHERE dialog_id = $1 ORDER BY created_at DESC OFFSET $2 LIMIT $3`
	if err := r.store.db.SelectContext(ctx, &msgs, query, dialogueID, offset, limit); err != nil {
		return nil, err
	}

	if r.store.redis != nil && offset == 0 && len(msgs) > 0 {
		key := getDialogueRedisKey(dialogueID)
		pipe := r.store.redis.TxPipeline()
		pipe.Del(ctx, key)
		for i := len(msgs) - 1; i >= 0; i-- {
			msgJSON, _ := json.Marshal(msgs[i])
			pipe.RPush(ctx, key, msgJSON)
		}
		pipe.Expire(ctx, key, 1*time.Hour)
		_, _ = pipe.Exec(ctx)
	}

	return msgs, nil
}

func (r *MessageRepository) Delete(messageID int64, userID int64) error {
	tx, err := r.store.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var msg struct {
		DialogID   int64 `db:"dialog_id"`
		FromUserID int64 `db:"from_user_id"`
	}
	if err := tx.Get(&msg, "SELECT dialog_id, from_user_id FROM messages WHERE id = $1", messageID); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("message not found")
		}
		return err
	}

	if msg.FromUserID != userID {
		return fmt.Errorf("user is not the author")
	}

	var lastMsgID sql.NullInt64
	if err := tx.Get(&lastMsgID, "SELECT last_message_id FROM dialogues WHERE id = $1", msg.DialogID); err != nil {
		return err
	}

	if lastMsgID.Valid && lastMsgID.Int64 == messageID {
		var newLastMsgID sql.NullInt64
		err := tx.Get(&newLastMsgID, `
			SELECT id FROM messages 
			WHERE dialog_id = $1 AND id != $2 
			ORDER BY created_at DESC 
			LIMIT 1
		`, msg.DialogID, messageID)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if _, err := tx.Exec("UPDATE dialogues SET last_message_id = $1 WHERE id = $2", newLastMsgID, msg.DialogID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec("DELETE FROM messages WHERE id = $1", messageID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	if r.store.redis != nil {
		key := getDialogueRedisKey(msg.DialogID)
		r.store.redis.Del(context.Background(), key)
	}

	return nil
}

func getDialogueRedisKey(dialogueID int64) string {
	return "dialog:" + strconv.FormatInt(dialogueID, 10) + ":messages"
}
