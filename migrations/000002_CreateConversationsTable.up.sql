CREATE TABLE conversations (
    id               UUID PRIMARY KEY,
    phone_number     TEXT NOT NULL,
    current_node_id  UUID REFERENCES faq_nodes(id),
    status           SMALLINT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ,
    resolved_at      TIMESTAMPTZ
);

CREATE INDEX idx_conversations_phone_number ON conversations(phone_number);
