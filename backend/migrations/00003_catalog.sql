-- +goose Up
CREATE TABLE catalog_regions (
    id      text PRIMARY KEY,
    name_om text NOT NULL,
    name_en text NOT NULL,
    kind    text NOT NULL CHECK (kind IN ('region', 'diaspora', 'other')),
    sort    integer NOT NULL DEFAULT 0
);

-- created_by refers to identity_users but has no foreign key: modules stay separable.
CREATE TABLE catalog_entries (
    id             uuid PRIMARY KEY,
    headword       text NOT NULL,
    headword_norm  text NOT NULL,
    search_key     text NOT NULL,
    part_of_speech text,
    sharing        text NOT NULL CHECK (sharing IN ('public', 'community', 'restricted')),
    status         text NOT NULL CHECK (status IN ('published', 'hidden', 'removed')),
    version        integer NOT NULL DEFAULT 1,
    created_by     uuid,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    published_at   timestamptz
);

-- One main entry per written form (D3).
CREATE UNIQUE INDEX catalog_entries_headword_norm_uidx ON catalog_entries (headword_norm) WHERE status <> 'removed';
CREATE INDEX catalog_entries_browse_idx ON catalog_entries (headword_norm, id) WHERE status = 'published';
CREATE INDEX catalog_entries_search_key_trgm_idx ON catalog_entries USING gin (search_key gin_trgm_ops);

CREATE TABLE catalog_senses (
    id              uuid PRIMARY KEY,
    entry_id        uuid NOT NULL REFERENCES catalog_entries (id) ON DELETE CASCADE,
    position        integer NOT NULL,
    definition      text NOT NULL,
    definition_lang text NOT NULL CHECK (definition_lang IN ('om', 'en')),
    region_id       text REFERENCES catalog_regions (id),
    usage_note      text,
    UNIQUE (entry_id, position)
);

CREATE TABLE catalog_examples (
    id          uuid PRIMARY KEY,
    sense_id    uuid NOT NULL REFERENCES catalog_senses (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    text        text NOT NULL,
    translation text,
    region_id   text REFERENCES catalog_regions (id),
    UNIQUE (sense_id, position)
);

CREATE TABLE catalog_variants (
    id         uuid PRIMARY KEY,
    entry_id   uuid NOT NULL REFERENCES catalog_entries (id) ON DELETE CASCADE,
    form       text NOT NULL,
    form_norm  text NOT NULL,
    search_key text NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('regional', 'dialect', 'spelling', 'script')),
    region_id  text REFERENCES catalog_regions (id),
    note       text
);

CREATE INDEX catalog_variants_entry_id_idx ON catalog_variants (entry_id);
CREATE INDEX catalog_variants_search_key_trgm_idx ON catalog_variants USING gin (search_key gin_trgm_ops);

-- +goose Down
DROP TABLE catalog_variants;
DROP TABLE catalog_examples;
DROP TABLE catalog_senses;
DROP TABLE catalog_entries;
DROP TABLE catalog_regions;
