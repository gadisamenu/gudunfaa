-- +goose Up
-- Append-only: rows are never updated or deleted, except by the D8 purge.
CREATE TABLE archive_revisions (
    id         uuid PRIMARY KEY,
    item_type  text NOT NULL,
    item_id    uuid NOT NULL,
    version    integer NOT NULL,
    data       jsonb NOT NULL,
    changed_by uuid,
    note       text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (item_type, item_id, version)
);

-- Outbox log: written in the same transaction as the change it describes.
CREATE TABLE events_log (
    id          uuid PRIMARY KEY,
    type        text NOT NULL,
    item_type   text NOT NULL,
    item_id     uuid NOT NULL,
    data        jsonb NOT NULL DEFAULT '{}',
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX events_log_item_idx ON events_log (item_type, item_id);
CREATE INDEX events_log_occurred_at_idx ON events_log (occurred_at);

-- +goose Down
DROP TABLE events_log;
DROP TABLE archive_revisions;
