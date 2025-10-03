package sqlstore

import (
	"database/sql"
	"fmt"

	"messenger.com/chat/internal/app/model"
)

type DialogueRepository struct {
	store *Store
}

func (r *DialogueRepository) Create(d *model.Dialogue) error {
	existing, err := r.FindByUsers(d.Sender1ID, d.Getter2ID)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("dialog between users %d and %d already exists", d.Sender1ID, d.Getter2ID)
	}

	query := `
		INSERT INTO dialogues (sender_1_id, getter_2_id)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`
	return r.store.db.QueryRowx(query, d.Sender1ID, d.Getter2ID).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

func (r *DialogueRepository) Find(id int64) (*model.Dialogue, error) {
	d := &model.Dialogue{}
	query := `SELECT * FROM dialogues WHERE id = $1`
	if err := r.store.db.Get(d, query, id); err != nil {
		return nil, err
	}
	return d, nil
}

func (r *DialogueRepository) FindByUsers(senderID, getterID int64) (*model.Dialogue, error) {
	d := &model.Dialogue{}
	query := `
		SELECT * FROM dialogues
		WHERE (sender_1_id = $1 AND getter_2_id = $2)
		   OR (sender_1_id = $2 AND getter_2_id = $1)
	`
	err := r.store.db.Get(d, query, senderID, getterID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return d, nil
}

func (r *DialogueRepository) UpdateLastMessage(dialogueID, messageID int64) error {
	query := `UPDATE dialogues SET last_message_id = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.store.db.Exec(query, messageID, dialogueID)
	return err
}

func (r *DialogueRepository) GetUserDialogs(userID int64) ([]*model.Dialogue, error) {
	dialogs := []*model.Dialogue{}
	query := `SELECT * FROM dialogues WHERE sender_1_id = $1 OR getter_2_id = $1 ORDER BY updated_at DESC`
	if err := r.store.db.Select(&dialogs, query, userID); err != nil {
		return nil, err
	}
	return dialogs, nil
}

func (r *DialogueRepository) Delete(dialogID int64, userID int64) error {
	d, err := r.Find(dialogID)
	if err != nil {
		return err
	}
	if d.Sender1ID != userID && d.Getter2ID != userID {
		return fmt.Errorf("user is not a participant")
	}

	tx, err := r.store.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("UPDATE dialogues SET last_message_id = NULL WHERE id = $1", dialogID); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM messages WHERE dialog_id = $1", dialogID); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM dialogues WHERE id = $1", dialogID); err != nil {
		return err
	}

	return tx.Commit()
}
