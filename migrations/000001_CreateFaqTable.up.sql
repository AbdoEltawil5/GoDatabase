CREATE TABLE faq_nodes (
    id             UUID PRIMARY KEY,
    parent_id      UUID REFERENCES faq_nodes(id),
    message        TEXT,
    answer         TEXT,
    display_order  INTEGER NOT NULL,
    vertical       SMALLINT NOT NULL DEFAULT 0,
    is_active      BOOLEAN NOT NULL DEFAULT true,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ
);
