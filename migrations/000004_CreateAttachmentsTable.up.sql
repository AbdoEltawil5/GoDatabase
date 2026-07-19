CREATE TABLE attachments (
    id            UUID PRIMARY KEY,
    message_id    UUID NOT NULL REFERENCES messages(id),
    type          SMALLINT NOT NULL,
    storage_path  TEXT,
    status        SMALLINT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_attachments_message_id ON attachments(message_id);
