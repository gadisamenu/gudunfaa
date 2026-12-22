-- name: ListRegions :many
SELECT id, name_om, name_en, kind, sort FROM catalog_regions ORDER BY sort, id;

-- name: FindEntryIDByNorm :one
SELECT id FROM catalog_entries WHERE headword_norm = $1 AND status <> 'removed';

-- name: InsertEntry :exec
INSERT INTO catalog_entries (id, headword, headword_norm, search_key, part_of_speech, sharing, status, created_by, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: InsertSense :exec
INSERT INTO catalog_senses (id, entry_id, position, definition, definition_lang, region_id, usage_note)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: InsertExample :exec
INSERT INTO catalog_examples (id, sense_id, position, text, translation, region_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: InsertVariant :exec
INSERT INTO catalog_variants (id, entry_id, form, form_norm, search_key, kind, region_id, note)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetVisibleEntry :one
SELECT id, headword, part_of_speech, sharing, version, created_at, updated_at, published_at
FROM catalog_entries
WHERE id = @id AND status = 'published' AND sharing = ANY(@sharing::text[]);

-- name: ListSenses :many
SELECT id, position, definition, definition_lang, region_id, usage_note
FROM catalog_senses
WHERE entry_id = $1
ORDER BY position;

-- name: ListExamplesForEntry :many
SELECT x.id, x.sense_id, x.position, x.text, x.translation, x.region_id
FROM catalog_examples x
JOIN catalog_senses s ON s.id = x.sense_id
WHERE s.entry_id = $1
ORDER BY s.position, x.position;

-- name: ListVariants :many
SELECT id, form, kind, region_id, note
FROM catalog_variants
WHERE entry_id = $1
ORDER BY kind, form_norm;

-- name: BrowseEntries :many
SELECT e.id, e.headword, e.headword_norm, e.part_of_speech,
       coalesce((SELECT s.definition FROM catalog_senses s WHERE s.entry_id = e.id ORDER BY s.position LIMIT 1), '')::text AS summary
FROM catalog_entries e
WHERE e.status = 'published'
  AND e.sharing = ANY(@sharing::text[])
  AND (sqlc.narg('region')::text IS NULL
       OR EXISTS (SELECT 1 FROM catalog_senses rs WHERE rs.entry_id = e.id AND rs.region_id = sqlc.narg('region')::text)
       OR EXISTS (SELECT 1 FROM catalog_variants rv WHERE rv.entry_id = e.id AND rv.region_id = sqlc.narg('region')::text))
  AND (e.headword_norm, e.id) > (@after_norm::text, @after_id::uuid)
ORDER BY e.headword_norm, e.id
LIMIT @lim;

-- name: SearchEntries :many
-- Matches the headword or any variant: exact key first, then prefix, then trigram similarity.
WITH matches AS (
    SELECT e.id AS entry_id, e.search_key AS key
    FROM catalog_entries e
    WHERE e.search_key LIKE @prefix::text OR e.search_key % @key::text
    UNION ALL
    SELECT v.entry_id, v.search_key
    FROM catalog_variants v
    WHERE v.search_key LIKE @prefix::text OR v.search_key % @key::text
), ranked AS (
    SELECT m.entry_id,
           max(CASE WHEN m.key = @key::text THEN 3 WHEN m.key LIKE @prefix::text THEN 2 ELSE 1 END)::int AS rank,
           max(similarity(m.key, @key::text))::real AS score
    FROM matches m
    GROUP BY m.entry_id
)
SELECT e.id, e.headword, e.part_of_speech,
       coalesce((SELECT s.definition FROM catalog_senses s WHERE s.entry_id = e.id ORDER BY s.position LIMIT 1), '')::text AS summary
FROM ranked r
JOIN catalog_entries e ON e.id = r.entry_id
WHERE e.status = 'published' AND e.sharing = ANY(@sharing::text[])
ORDER BY r.rank DESC, r.score DESC, e.headword_norm
LIMIT @lim OFFSET @off;

-- name: GetEntryAny :one
SELECT id, headword, part_of_speech, sharing, status, version, created_at, updated_at, published_at
FROM catalog_entries
WHERE id = $1;

-- name: IsEntryVisible :one
SELECT EXISTS (
    SELECT 1 FROM catalog_entries WHERE id = @id AND status = 'published' AND sharing = ANY(@sharing::text[])
);

-- name: LockEntry :one
SELECT version, status, sharing FROM catalog_entries WHERE id = $1 FOR UPDATE;

-- name: UpdateEntryCore :exec
UPDATE catalog_entries
SET headword = $2, headword_norm = $3, search_key = $4, part_of_speech = $5,
    version = version + 1, updated_at = now()
WHERE id = $1;

-- name: DeleteSenses :exec
DELETE FROM catalog_senses WHERE entry_id = $1;

-- name: DeleteVariants :exec
DELETE FROM catalog_variants WHERE entry_id = $1;

-- name: SetEntryStatus :exec
UPDATE catalog_entries SET status = $2, updated_at = now() WHERE id = $1;

-- name: SetEntrySharing :exec
UPDATE catalog_entries SET sharing = $2, updated_at = now() WHERE id = $1;

-- name: DeleteEntry :exec
DELETE FROM catalog_entries WHERE id = $1;

-- name: FindLikelyDuplicates :many
WITH m AS (
    SELECT id AS entry_id, similarity(search_key, @key::text) AS score
    FROM catalog_entries
    WHERE search_key = @key::text OR search_key % @key::text
    UNION ALL
    SELECT entry_id, similarity(search_key, @key::text)
    FROM catalog_variants
    WHERE search_key = @key::text OR search_key % @key::text
)
SELECT e.id, e.headword, max(m.score)::real AS score
FROM m
JOIN catalog_entries e ON e.id = m.entry_id
WHERE e.status <> 'removed'
GROUP BY e.id, e.headword
ORDER BY score DESC
LIMIT 5;

-- Proverbs (F4) --------------------------------------------------------------

-- name: FindProverbIDByNorm :one
SELECT id FROM catalog_proverbs WHERE text_norm = $1 AND status <> 'removed';

-- name: InsertProverb :exec
INSERT INTO catalog_proverbs (id, text, text_norm, search_key, meaning, meaning_lang, literal, usage, region_id, sharing, status, created_by, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: UpdateProverbCore :exec
UPDATE catalog_proverbs
SET text = $2, text_norm = $3, search_key = $4, meaning = $5, meaning_lang = $6, literal = $7, usage = $8, region_id = $9,
    version = version + 1, updated_at = now()
WHERE id = $1;


-- name: GetProverbAny :one
SELECT id, text, meaning, meaning_lang, literal, usage, region_id, sharing, status, version, updated_at, published_at
FROM catalog_proverbs
WHERE id = $1;

-- name: IsProverbVisible :one
SELECT EXISTS (
    SELECT 1 FROM catalog_proverbs WHERE id = @id AND status = 'published' AND sharing = ANY(@sharing::text[])
);

-- name: LockProverb :one
SELECT version, status, sharing FROM catalog_proverbs WHERE id = $1 FOR UPDATE;

-- name: SetProverbStatus :exec
UPDATE catalog_proverbs SET status = $2, updated_at = now() WHERE id = $1;

-- name: SetProverbSharing :exec
UPDATE catalog_proverbs SET sharing = $2, updated_at = now() WHERE id = $1;

-- name: DeleteProverb :exec
DELETE FROM catalog_proverbs WHERE id = $1;

-- name: ListProverbWords :many
SELECT word_norm FROM catalog_item_words WHERE item_type = 'proverb' AND item_id = $1 ORDER BY position;

-- name: BrowseProverbs :many
SELECT id, text, text_norm, meaning
FROM catalog_proverbs
WHERE status = 'published'
  AND sharing = ANY(@sharing::text[])
  AND (sqlc.narg('region')::text IS NULL OR region_id = sqlc.narg('region')::text)
  AND (text_norm, id) > (@after_norm::text, @after_id::uuid)
ORDER BY text_norm, id
LIMIT @lim;

-- name: SearchProverbs :many
-- A word or phrase anywhere in the proverb first, then the closest fuzzy matches.
SELECT id, text, meaning
FROM catalog_proverbs
WHERE status = 'published'
  AND sharing = ANY(@sharing::text[])
  AND (search_key LIKE @pattern::text OR @key::text <% search_key)
ORDER BY (search_key LIKE @pattern::text) DESC, word_similarity(@key::text, search_key) DESC, text_norm
LIMIT @lim OFFSET @off;

-- name: ProverbsUsingEntry :many
-- F7: proverbs whose words include this entry's headword or one of its variants.
SELECT p.id, p.text, p.meaning
FROM catalog_proverbs p
WHERE p.status = 'published'
  AND p.sharing = ANY(@sharing::text[])
  AND p.id IN (
      SELECT w.item_id FROM catalog_item_words w
      WHERE w.item_type = 'proverb' AND (w.word_norm = (SELECT ce.headword_norm FROM catalog_entries ce WHERE ce.id = @entry_id)
         OR w.word_norm IN (SELECT cv.form_norm FROM catalog_variants cv WHERE cv.entry_id = @entry_id))
  )
ORDER BY p.text_norm
LIMIT 20;

-- name: FindLikelyProverbDuplicates :many
SELECT id, text, similarity(search_key, @key::text)::real AS score
FROM catalog_proverbs
WHERE status <> 'removed' AND (search_key = @key::text OR search_key % @key::text)
ORDER BY score DESC
LIMIT 5;

-- Word links shared by proverbs and works (F7) -------------------------------

-- name: InsertItemWord :exec
INSERT INTO catalog_item_words (item_type, item_id, word_norm, position) VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING;

-- name: DeleteItemWords :exec
DELETE FROM catalog_item_words WHERE item_type = $1 AND item_id = $2;

-- name: ListItemLinks :many
-- Dictionary entries for an item's words, matched on headword or a variant form.
WITH m AS (
    SELECT w.word_norm, w.position, e.id AS entry_id
    FROM catalog_item_words w
    JOIN catalog_entries e ON e.headword_norm = w.word_norm
    WHERE w.item_type = @item_type AND w.item_id = @item_id
    UNION ALL
    SELECT w.word_norm, w.position, v.entry_id
    FROM catalog_item_words w
    JOIN catalog_variants v ON v.form_norm = w.word_norm
    WHERE w.item_type = @item_type AND w.item_id = @item_id
)
SELECT m.word_norm, min(m.position)::int AS position, e.id, e.headword
FROM m
JOIN catalog_entries e ON e.id = m.entry_id
WHERE e.status = 'published' AND e.sharing = ANY(@sharing::text[])
GROUP BY m.word_norm, e.id, e.headword
ORDER BY position, e.headword
LIMIT 200;

-- Works: riddles, folktales and the wider collections (F5, F6, F26–F31) -------

-- name: FindRiddleIDByNorm :one
SELECT id FROM catalog_works WHERE collection = 'riddle' AND title_norm = $1 AND status <> 'removed';

-- name: InsertWork :exec
INSERT INTO catalog_works (id, collection, subtype, title, title_norm, search_key, summary, body, body_lang, translation,
                           answer, context, region_id, lat, lon, sharing, status, created_by, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19);

-- name: UpdateWorkCore :exec
UPDATE catalog_works
SET subtype = $2, title = $3, title_norm = $4, search_key = $5, summary = $6, body = $7, body_lang = $8, translation = $9,
    answer = $10, context = $11, region_id = $12, lat = $13, lon = $14, version = version + 1, updated_at = now()
WHERE id = $1;

-- name: GetWorkAny :one
SELECT id, collection, subtype, title, summary, body, body_lang, translation, answer, context, region_id, lat, lon,
       sharing, status, version, updated_at, published_at
FROM catalog_works
WHERE id = $1;

-- name: IsWorkVisible :one
SELECT EXISTS (
    SELECT 1 FROM catalog_works WHERE id = @id AND status = 'published' AND sharing = ANY(@sharing::text[])
);

-- name: LockWork :one
SELECT collection, version, status, sharing FROM catalog_works WHERE id = $1 FOR UPDATE;

-- name: SetWorkStatus :exec
UPDATE catalog_works SET status = $2, updated_at = now() WHERE id = $1;

-- name: SetWorkSharing :exec
UPDATE catalog_works SET sharing = $2, updated_at = now() WHERE id = $1;

-- name: DeleteWork :exec
DELETE FROM catalog_works WHERE id = $1;

-- name: BrowseWorks :many
SELECT id, collection, subtype, title, title_norm, coalesce(summary, left(body, 240), '')::text AS summary, region_id
FROM catalog_works
WHERE status = 'published'
  AND collection = @collection
  AND sharing = ANY(@sharing::text[])
  AND (sqlc.narg('region')::text IS NULL OR region_id = sqlc.narg('region')::text)
  AND (title_norm, id) > (@after_norm::text, @after_id::uuid)
ORDER BY title_norm, id
LIMIT @lim;

-- name: SearchWorks :many
SELECT id, collection, subtype, title, coalesce(summary, left(body, 240), '')::text AS summary, region_id
FROM catalog_works
WHERE status = 'published'
  AND (sqlc.narg('collection')::text IS NULL OR collection = sqlc.narg('collection')::text)
  AND sharing = ANY(@sharing::text[])
  AND (search_key LIKE @pattern::text OR @key::text <% search_key)
ORDER BY (search_key LIKE @pattern::text) DESC, word_similarity(@key::text, search_key) DESC, title_norm
LIMIT @lim OFFSET @off;

-- name: WorksUsingEntry :many
-- F7: works whose words include this entry's headword or one of its variants.
SELECT cw.id, cw.collection, cw.subtype, cw.title, coalesce(cw.summary, left(cw.body, 240), '')::text AS summary, cw.region_id
FROM catalog_works cw
WHERE cw.status = 'published'
  AND cw.sharing = ANY(@sharing::text[])
  AND cw.id IN (
      SELECT w.item_id FROM catalog_item_words w
      WHERE w.item_type = 'work' AND (w.word_norm = (SELECT ce.headword_norm FROM catalog_entries ce WHERE ce.id = @entry_id)
         OR w.word_norm IN (SELECT cv.form_norm FROM catalog_variants cv WHERE cv.entry_id = @entry_id))
  )
ORDER BY cw.collection, cw.title_norm
LIMIT 30;

-- name: FindLikelyWorkDuplicates :many
SELECT id, title, similarity(search_key, @key::text)::real AS score
FROM catalog_works
WHERE collection = @collection AND status <> 'removed' AND (search_key = @key::text OR search_key % @key::text)
ORDER BY score DESC
LIMIT 5;

-- name: ListMappedWorks :many
-- Works with a location, for the places map (F31).
SELECT id, collection, title, lat::float8 AS lat, lon::float8 AS lon, region_id
FROM catalog_works
WHERE status = 'published' AND sharing = ANY(@sharing::text[]) AND lat IS NOT NULL
ORDER BY published_at DESC
LIMIT 500;

-- name: DailyWork :one
-- The same pick for everyone on a given day.
SELECT id, collection, subtype, title, coalesce(summary, left(body, 240), '')::text AS summary, region_id
FROM catalog_works
WHERE status = 'published' AND sharing = 'public' AND collection = @collection
ORDER BY md5(id::text || @day::text)
LIMIT 1;

-- name: DailyProverb :one
SELECT id, text, meaning
FROM catalog_proverbs
WHERE status = 'published' AND sharing = 'public'
ORDER BY md5(id::text || @day::text)
LIMIT 1;

-- name: CollectionCounts :many
-- Public counts per collection, shown on the home page.
SELECT 'entry'::text AS collection, count(*)::int AS n FROM catalog_entries WHERE status = 'published' AND sharing = 'public'
UNION ALL
SELECT 'proverb', count(*)::int FROM catalog_proverbs WHERE status = 'published' AND sharing = 'public'
UNION ALL
SELECT collection, count(*)::int FROM catalog_works WHERE status = 'published' AND sharing = 'public' GROUP BY collection;

-- name: DailyEntry :one
SELECT e.id, e.headword, e.part_of_speech,
       coalesce((SELECT s.definition FROM catalog_senses s WHERE s.entry_id = e.id ORDER BY s.position LIMIT 1), '')::text AS summary
FROM catalog_entries e
WHERE e.status = 'published' AND e.sharing = 'public'
ORDER BY md5(e.id::text || @day::text)
LIMIT 1;

-- name: InsertRegion :exec
INSERT INTO catalog_regions (id, name_om, name_en, kind, sort) VALUES ($1, $2, $3, $4, $5);

-- name: UpdateRegion :execrows
UPDATE catalog_regions SET name_om = $2, name_en = $3, kind = $4, sort = $5 WHERE id = $1;

-- Export and import (F25) ------------------------------------------------------

-- name: ListItemRefs :many
SELECT 'entry'::text AS item_type, id, ''::text AS collection, status, sharing, version, created_by, created_at, published_at
FROM catalog_entries
WHERE status <> 'removed' AND (NOT @public_only::bool OR (status = 'published' AND sharing = 'public'))
UNION ALL
SELECT 'proverb', id, '', status, sharing, version, created_by, created_at, published_at
FROM catalog_proverbs
WHERE status <> 'removed' AND (NOT @public_only::bool OR (status = 'published' AND sharing = 'public'))
UNION ALL
SELECT 'work', id, collection, status, sharing, version, created_by, created_at, published_at
FROM catalog_works
WHERE status <> 'removed' AND (NOT @public_only::bool OR (status = 'published' AND sharing = 'public'))
ORDER BY 1, 2;

-- name: ListAllRegions :many
SELECT id, name_om, name_en, kind, sort FROM catalog_regions ORDER BY sort, id;

-- name: UpsertRegion :exec
INSERT INTO catalog_regions (id, name_om, name_en, kind, sort) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET name_om = EXCLUDED.name_om, name_en = EXCLUDED.name_en, kind = EXCLUDED.kind, sort = EXCLUDED.sort;

-- name: SetEntryImportState :exec
UPDATE catalog_entries SET version = $2, status = $3, created_at = $4, published_at = $5 WHERE id = $1;

-- name: SetProverbImportState :exec
UPDATE catalog_proverbs SET version = $2, status = $3, created_at = $4, published_at = $5 WHERE id = $1;

-- name: SetWorkImportState :exec
UPDATE catalog_works SET version = $2, status = $3, created_at = $4, published_at = $5 WHERE id = $1;
