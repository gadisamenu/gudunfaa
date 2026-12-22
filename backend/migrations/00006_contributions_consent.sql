-- +goose Up
-- A submission is a proposed new entry, or a full proposed new version of an
-- existing one (a correction). Nothing reaches the catalog until approved (N6).
CREATE TABLE contributions_submissions (
    id               uuid PRIMARY KEY,
    kind             text NOT NULL CHECK (kind IN ('new_entry', 'change_entry')),
    target_id        uuid,
    base_version     integer,
    payload          jsonb NOT NULL,
    headword         text NOT NULL,
    status           text NOT NULL CHECK (status IN ('pending', 'changes_requested', 'approved', 'rejected', 'withdrawn')),
    sharing          text NOT NULL CHECK (sharing IN ('public', 'community', 'restricted')),
    attribution_mode text NOT NULL CHECK (attribution_mode IN ('named', 'chosen_name', 'anonymous')),
    attribution_name text,
    licence          text NOT NULL CHECK (licence IN ('cc-by-nc-sa-4.0', 'all-rights-reserved')),
    holder           jsonb,
    note             text,
    duplicate_of     uuid,
    submitted_by     uuid NOT NULL,
    submitter_name   text NOT NULL,
    reviewed_by      uuid,
    review_note      text,
    reviewed_at      timestamptz,
    result_entry_id  uuid,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'change_entry') = (target_id IS NOT NULL AND base_version IS NOT NULL))
);

CREATE INDEX contributions_submissions_queue_idx ON contributions_submissions (status, created_at, id);
CREATE INDEX contributions_submissions_mine_idx ON contributions_submissions (submitted_by, created_at DESC);
CREATE INDEX contributions_submissions_target_idx ON contributions_submissions (target_id) WHERE target_id IS NOT NULL;
CREATE INDEX contributions_submissions_result_idx ON contributions_submissions (result_entry_id) WHERE result_entry_id IS NOT NULL;

-- Who an item is credited to, and on what terms (F16, D7). display_name and
-- holder_name are NULL when that person chose to stay anonymous.
CREATE TABLE consent_credits (
    id             uuid PRIMARY KEY,
    item_type      text NOT NULL,
    item_id        uuid NOT NULL,
    contributor_id uuid NOT NULL,
    display_name   text,
    has_holder     boolean NOT NULL DEFAULT false,
    holder_name    text,
    holder         jsonb,
    licence        text NOT NULL CHECK (licence IN ('cc-by-nc-sa-4.0', 'all-rights-reserved')),
    submission_id  uuid,
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX consent_credits_item_idx ON consent_credits (item_type, item_id, created_at);

-- Removal requests and their outcome (F17, D8). Only the action is kept, never the content.
CREATE TABLE consent_removals (
    id            uuid PRIMARY KEY,
    item_type     text NOT NULL,
    item_id       uuid NOT NULL,
    requested_by  uuid NOT NULL,
    relation      text NOT NULL CHECK (relation IN ('contributor', 'knowledge_holder', 'family', 'reviewer', 'other')),
    reason        text NOT NULL CHECK (reason IN ('consent_withdrawn', 'sensitive', 'incorrect', 'other')),
    details       text,
    status        text NOT NULL CHECK (status IN ('open', 'hidden', 'restored', 'rejected', 'purged')),
    item_hidden   boolean NOT NULL DEFAULT false,
    decided_by    uuid,
    decision_note text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    decided_at    timestamptz,
    hidden_at     timestamptz,
    purge_after   timestamptz
);

CREATE INDEX consent_removals_queue_idx ON consent_removals (status, created_at, id);
CREATE INDEX consent_removals_item_idx ON consent_removals (item_type, item_id);
CREATE INDEX consent_removals_purge_idx ON consent_removals (purge_after) WHERE status = 'hidden';

CREATE TABLE consent_sharing_log (
    id           uuid PRIMARY KEY,
    item_type    text NOT NULL,
    item_id      uuid NOT NULL,
    from_sharing text NOT NULL,
    to_sharing   text NOT NULL,
    changed_by   uuid NOT NULL,
    actor_role   text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX consent_sharing_log_item_idx ON consent_sharing_log (item_type, item_id);

-- +goose Down
DROP TABLE consent_sharing_log;
DROP TABLE consent_removals;
DROP TABLE consent_credits;
DROP TABLE contributions_submissions;
