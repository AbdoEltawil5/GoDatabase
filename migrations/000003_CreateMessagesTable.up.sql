CREATE TABLE messages (
    id                   UUID PRIMARY KEY,
    conversation_id      UUID NOT NULL REFERENCES conversations(id),
    direction            SMALLINT NOT NULL,
    type                 SMALLINT NOT NULL,
    content              TEXT,
    whats_app_message_id TEXT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);
