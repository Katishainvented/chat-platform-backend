package sqlstore_test

import (
	"context"
	"testing"

	"messenger.com/chat/internal/app/config"
	"messenger.com/chat/internal/app/model"
	"messenger.com/chat/internal/app/store/sqlstore"

	"github.com/stretchr/testify/assert"
)

func TestMessageRepository_Create(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("dialogues", "messages")

	cfg, err := config.NewConfig("../../../../configs/apiserver.toml")
	if err != nil {
		t.Fatalf("не удалось прочитать тестовый конфиг: %v", err)
	}

	s := sqlstore.New(db, nil, cfg, nil, nil)

	msg1 := &model.Messages{
		FromUserID: 1,
		ToUserID:   2,
		Text:       "Привет!",
	}
	err = s.Message().Create(msg1)
	assert.NoError(t, err)
	assert.NotZero(t, msg1.ID)
	assert.NotZero(t, msg1.DialogID)

	dialog, err := s.Dialogue().FindByUsers(1, 2)
	assert.NoError(t, err)
	assert.NotNil(t, dialog)
	assert.Equal(t, msg1.ID, dialog.LastMessageID.Int64)

	msg2 := &model.Messages{
		FromUserID: 2,
		ToUserID:   1,
		Text:       "И тебе привет!",
	}
	err = s.Message().Create(msg2)
	assert.NoError(t, err)
	assert.Equal(t, dialog.ID, msg2.DialogID)

	dialog, _ = s.Dialogue().FindByUsers(1, 2)
	assert.Equal(t, msg2.ID, dialog.LastMessageID.Int64)

	history, err := s.Message().GetLastMessages(context.Background(), dialog.ID, 10, 0)
	assert.NoError(t, err)
	assert.Len(t, history, 2)
	assert.Equal(t, "И тебе привет!", history[0].Text)
	assert.Equal(t, "Привет!", history[1].Text)
}
