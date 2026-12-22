-- +goose Up
-- Audio recordings (F3). Files live in object storage; this table holds who
-- is speaking, where from, and the consent for the recording (D7). A file
-- is uploaded with a contribution and attached to its item on approval.
CREATE TABLE media_files (
    id               uuid PRIMARY KEY,
    item_type        text CHECK (item_type IN ('entry', 'proverb', 'work')),
    item_id          uuid,
    uploaded_by      uuid NOT NULL,
    status           text NOT NULL CHECK (status IN ('processing', 'ready', 'failed')),
    original_key     text NOT NULL,
    original_type    text NOT NULL,
    original_bytes   bigint NOT NULL,
    key              text,
    bytes            bigint,
    duration_ms      integer,
    error            text,
    title            text,
    speaker_name     text,
    speaker_mode     text NOT NULL CHECK (speaker_mode IN ('named', 'anonymous')),
    region_id        text,
    consent_method   text NOT NULL CHECK (consent_method IN ('spoken', 'written', 'recorded', 'self')),
    consent_date     date,
    created_at       timestamptz NOT NULL DEFAULT now(),
    attached_at      timestamptz,
    CHECK ((item_type IS NULL) = (item_id IS NULL))
);

CREATE INDEX media_files_item_idx ON media_files (item_type, item_id) WHERE item_id IS NOT NULL;
CREATE INDEX media_files_unattached_idx ON media_files (created_at) WHERE item_id IS NULL;

-- Recordings a contribution brings with it, attached on approval.
ALTER TABLE contributions_submissions ADD COLUMN media uuid[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE contributions_submissions DROP COLUMN media;
DROP TABLE media_files;
