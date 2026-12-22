-- +goose Up
-- Proverbs and sayings (F4). text_norm is the stored form (D3); search_key the loose one.
CREATE TABLE catalog_proverbs (
    id           uuid PRIMARY KEY,
    text         text NOT NULL,
    text_norm    text NOT NULL,
    search_key   text NOT NULL,
    meaning      text NOT NULL,
    meaning_lang text NOT NULL CHECK (meaning_lang IN ('om', 'en')),
    literal      text,
    usage        text,
    region_id    text REFERENCES catalog_regions (id),
    sharing      text NOT NULL CHECK (sharing IN ('public', 'community', 'restricted')),
    status       text NOT NULL CHECK (status IN ('published', 'hidden', 'removed')),
    version      integer NOT NULL DEFAULT 1,
    created_by   uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE UNIQUE INDEX catalog_proverbs_text_norm_uidx ON catalog_proverbs (text_norm) WHERE status <> 'removed';
CREATE INDEX catalog_proverbs_browse_idx ON catalog_proverbs (text_norm, id) WHERE status = 'published';
CREATE INDEX catalog_proverbs_search_key_trgm_idx ON catalog_proverbs USING gin (search_key gin_trgm_ops);

-- Words of a proverb, normalised, plus any dictionary forms the contributor
-- named (e.g. "mana" for "manni"). Links to entries are resolved when read,
-- so words added to the dictionary later link up without changing the proverb.
CREATE TABLE catalog_proverb_words (
    proverb_id uuid NOT NULL REFERENCES catalog_proverbs (id) ON DELETE CASCADE,
    word_norm  text NOT NULL,
    position   integer NOT NULL,
    PRIMARY KEY (proverb_id, word_norm)
);

CREATE INDEX catalog_proverb_words_word_idx ON catalog_proverb_words (word_norm);
CREATE INDEX catalog_variants_form_norm_idx ON catalog_variants (form_norm);

-- Submissions can now be about any catalog item.
ALTER TABLE contributions_submissions DROP CONSTRAINT contributions_submissions_kind_check;
ALTER TABLE contributions_submissions ADD CONSTRAINT contributions_submissions_kind_check
    CHECK (kind IN ('new_entry', 'change_entry', 'new_proverb', 'change_proverb'));
ALTER TABLE contributions_submissions DROP CONSTRAINT contributions_submissions_check;
ALTER TABLE contributions_submissions ADD CONSTRAINT contributions_submissions_target_check
    CHECK ((kind LIKE 'change\_%') = (target_id IS NOT NULL AND base_version IS NOT NULL));
ALTER TABLE contributions_submissions RENAME COLUMN headword TO title;
ALTER TABLE contributions_submissions RENAME COLUMN result_entry_id TO result_id;

-- +goose Down
ALTER TABLE contributions_submissions RENAME COLUMN result_id TO result_entry_id;
ALTER TABLE contributions_submissions RENAME COLUMN title TO headword;
ALTER TABLE contributions_submissions DROP CONSTRAINT contributions_submissions_target_check;
ALTER TABLE contributions_submissions ADD CONSTRAINT contributions_submissions_check
    CHECK ((kind = 'change_entry') = (target_id IS NOT NULL AND base_version IS NOT NULL));
ALTER TABLE contributions_submissions DROP CONSTRAINT contributions_submissions_kind_check;
ALTER TABLE contributions_submissions ADD CONSTRAINT contributions_submissions_kind_check
    CHECK (kind IN ('new_entry', 'change_entry'));
DROP INDEX catalog_variants_form_norm_idx;
DROP TABLE catalog_proverb_words;
DROP TABLE catalog_proverbs;
