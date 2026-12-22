-- +goose Up
-- Audit log of moderator and admin actions (F19). Written in the same
-- transaction as the action. It records who did what to which item, never
-- the item's content, so it can outlive a purge (D8).
CREATE TABLE audit_log (
    id         uuid PRIMARY KEY,
    actor_id   uuid,
    actor_name text NOT NULL,
    action     text NOT NULL,
    item_type  text,
    item_id    uuid,
    detail     jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_created_idx ON audit_log (created_at DESC, id DESC);
CREATE INDEX audit_log_item_idx ON audit_log (item_type, item_id);

-- Reports about content or accounts (F19).
CREATE TABLE moderation_reports (
    id               uuid PRIMARY KEY,
    item_type        text,
    item_id          uuid,
    reported_user_id uuid,
    reason           text NOT NULL CHECK (reason IN ('wrong', 'offensive', 'sensitive', 'copyright', 'spam', 'other')),
    details          text,
    reported_by      uuid NOT NULL,
    status           text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'dismissed')),
    resolution_note  text,
    handled_by       uuid,
    handled_at       timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((item_id IS NOT NULL AND item_type IS NOT NULL) OR reported_user_id IS NOT NULL)
);

CREATE INDEX moderation_reports_status_idx ON moderation_reports (status, created_at, id);
CREATE UNIQUE INDEX moderation_reports_open_uidx ON moderation_reports (reported_by, item_id) WHERE status = 'open' AND item_id IS NOT NULL;

-- +goose Down
DROP TABLE moderation_reports;
DROP TABLE audit_log;
