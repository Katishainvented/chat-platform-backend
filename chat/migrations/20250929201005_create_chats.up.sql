CREATE TABLE dialogues (
    id SERIAL PRIMARY KEY,
    sender_1_id BIGINT NOT NULL,
    getter_2_id BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_message_id INT
);

CREATE TABLE messages (
    id SERIAL PRIMARY KEY,
    dialog_id INT NOT NULL,
    from_user_id BIGINT NOT NULL,
    to_user_id BIGINT NOT NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT fk_dialog FOREIGN KEY(dialog_id) REFERENCES dialogues(id)
);

CREATE INDEX idx_messages_dialog_created ON messages(dialog_id, created_at DESC);
CREATE INDEX idx_messages_from_user ON messages(from_user_id);
CREATE INDEX idx_messages_to_user ON messages(to_user_id);

CREATE INDEX idx_dialogues_sender1 ON dialogues(sender_1_id);
CREATE INDEX idx_dialogues_getter2 ON dialogues(getter_2_id);
CREATE INDEX idx_dialogues_updated_at ON dialogues(updated_at);

ALTER TABLE dialogues
ADD CONSTRAINT fk_last_message
FOREIGN KEY(last_message_id) REFERENCES messages(id);