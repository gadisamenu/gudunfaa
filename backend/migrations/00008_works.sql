-- +goose Up
-- Works: riddles (F5), folktales (F6) and the wider collections (F26–F31).
-- They share one shape; each collection decides which fields it uses
-- (catalog/work.go). title_norm is the stored form (D3), search_key the loose one.
CREATE TABLE catalog_works (
    id           uuid PRIMARY KEY,
    collection   text NOT NULL CHECK (collection IN ('riddle', 'folktale', 'song', 'history', 'custom', 'art', 'food', 'place')),
    subtype      text,
    title        text NOT NULL,
    title_norm   text NOT NULL,
    search_key   text NOT NULL,
    summary      text,
    body         text,
    body_lang    text NOT NULL CHECK (body_lang IN ('om', 'en')),
    translation  text,
    answer       text,
    context      text,
    region_id    text REFERENCES catalog_regions (id),
    lat          double precision CHECK (lat BETWEEN -90 AND 90),
    lon          double precision CHECK (lon BETWEEN -180 AND 180),
    sharing      text NOT NULL CHECK (sharing IN ('public', 'community', 'restricted')),
    status       text NOT NULL CHECK (status IN ('published', 'hidden', 'removed')),
    version      integer NOT NULL DEFAULT 1,
    created_by   uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    CHECK ((lat IS NULL) = (lon IS NULL))
);

-- A riddle is its text, so the same riddle exists once. Tales and songs
-- may share a title across regions; those are flagged for review instead.
CREATE UNIQUE INDEX catalog_works_riddle_uidx ON catalog_works (title_norm) WHERE collection = 'riddle' AND status <> 'removed';
CREATE INDEX catalog_works_browse_idx ON catalog_works (collection, title_norm, id) WHERE status = 'published';
CREATE INDEX catalog_works_region_idx ON catalog_works (region_id, collection) WHERE status = 'published';
CREATE INDEX catalog_works_search_key_trgm_idx ON catalog_works USING gin (search_key gin_trgm_ops);

-- Words of any item (proverb or work) for links to the dictionary (F7).
-- Replaces catalog_proverb_words.
CREATE TABLE catalog_item_words (
    item_type text NOT NULL CHECK (item_type IN ('proverb', 'work')),
    item_id   uuid NOT NULL,
    word_norm text NOT NULL,
    position  integer NOT NULL,
    PRIMARY KEY (item_type, item_id, word_norm)
);

CREATE INDEX catalog_item_words_word_idx ON catalog_item_words (word_norm);

INSERT INTO catalog_item_words (item_type, item_id, word_norm, position)
SELECT 'proverb', proverb_id, word_norm, position FROM catalog_proverb_words;

DROP TABLE catalog_proverb_words;

ALTER TABLE contributions_submissions DROP CONSTRAINT contributions_submissions_kind_check;
ALTER TABLE contributions_submissions ADD CONSTRAINT contributions_submissions_kind_check
    CHECK (kind IN ('new_entry', 'change_entry', 'new_proverb', 'change_proverb', 'new_work', 'change_work'));

-- +goose Down
ALTER TABLE contributions_submissions DROP CONSTRAINT contributions_submissions_kind_check;
ALTER TABLE contributions_submissions ADD CONSTRAINT contributions_submissions_kind_check
    CHECK (kind IN ('new_entry', 'change_entry', 'new_proverb', 'change_proverb'));

CREATE TABLE catalog_proverb_words (
    proverb_id uuid NOT NULL REFERENCES catalog_proverbs (id) ON DELETE CASCADE,
    word_norm  text NOT NULL,
    position   integer NOT NULL,
    PRIMARY KEY (proverb_id, word_norm)
);
CREATE INDEX catalog_proverb_words_word_idx ON catalog_proverb_words (word_norm);
INSERT INTO catalog_proverb_words (proverb_id, word_norm, position)
SELECT item_id, word_norm, position FROM catalog_item_words WHERE item_type = 'proverb';

DROP TABLE catalog_item_words;
DROP TABLE catalog_works;
