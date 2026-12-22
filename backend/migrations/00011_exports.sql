-- +goose Up
-- Backups (F24) and exports (F25). Files live in object storage under
-- backups/ and exports/; this table records each run and its outcome.
CREATE TABLE exports_runs (
    id           uuid PRIMARY KEY,
    kind         text NOT NULL CHECK (kind IN ('backup', 'export')),
    scope        text CHECK (scope IN ('full', 'public')),
    -- withdrawn: deleted because an item in it was removed (D8).
    status       text NOT NULL CHECK (status IN ('running', 'done', 'failed', 'withdrawn')),
    key          text,
    bytes        bigint,
    counts       jsonb NOT NULL DEFAULT '{}',
    verified     boolean NOT NULL DEFAULT false,
    error        text,
    requested_by uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    finished_at  timestamptz,
    CHECK ((kind = 'export') = (scope IS NOT NULL))
);

CREATE INDEX exports_runs_kind_idx ON exports_runs (kind, created_at DESC);

-- +goose Down
DROP TABLE exports_runs;
