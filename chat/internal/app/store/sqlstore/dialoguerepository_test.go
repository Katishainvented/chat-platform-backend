package sqlstore_test

import (
	"testing"

	"messenger.com/chat/internal/app/config"
	"messenger.com/chat/internal/app/model"
	"messenger.com/chat/internal/app/store/sqlstore"

	"github.com/stretchr/testify/assert"
)

func TestDialogueRepository_CreateAndFindByUsers(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("dialogues", "messages")

	cfg, err := config.NewConfig("../../../../configs/apiserver.toml")
	if err != nil {
		t.Fatalf("не удалось прочитать тестовый конфиг: %v", err)
	}

	s := sqlstore.New(db, nil, cfg, nil, nil)

	d := &model.Dialogue{
		Sender1ID: 1,
		Getter2ID: 2,
	}
	err = s.Dialogue().Create(d)
	assert.NoError(t, err)
	assert.NotZero(t, d.ID)

	found, err := s.Dialogue().FindByUsers(d.Sender1ID, d.Getter2ID)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, d.ID, found.ID)

	d2 := &model.Dialogue{
		Sender1ID: 2,
		Getter2ID: 1,
	}
	err = s.Dialogue().Create(d2)
	assert.Error(t, err)

	notFound, err := s.Dialogue().FindByUsers(99, 100)
	assert.NoError(t, err)
	assert.Nil(t, notFound)
}
