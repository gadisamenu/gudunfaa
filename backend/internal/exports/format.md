# Archive export format, version 1

An export is a gzip-compressed tar file. It is the archive's promise that its
content can move if the platform changes (F25). Everything is UTF-8 text or
audio; no special software is needed to read it.

| File | What it holds |
|---|---|
| `manifest.json` | `format` (`hambaa-export`), `version` (1), `scope` (`full` or `public`), `created_at`, and item counts. |
| `README.md` | This description. |
| `regions.json` | The list of regions and language varieties: `id`, `name_om`, `name_en`, `kind`, `sort`. |
| `items.jsonl` | One item per line (see below). |
| `media/<id>.m4a` | Playable recordings (mono AAC). |
| `originals/<id>` | Full export only: recordings as they were uploaded. |

## Items

Every line of `items.jsonl` is a JSON object with:

- `ref`: `type` (`entry`, `proverb` or `work`), `id`, `collection` (for works:
  `riddle`, `folktale`, `song`, `history`, `custom`, `art`, `food`, `place`),
  `status`, `sharing` (`public`, `community`, `restricted`), `version`,
  `created_at`, `published_at`.
- `data`: the content of the latest version, in the same shape the API
  accepts when contributing (an entry with senses, examples and variants; a
  proverb; or a work).
- `credits`: who to credit and under which licence.
- `recordings`: the item's audio, with the speaker (when named) and region.

A **full** export also has, per item, `revisions` (every version, oldest
first), the complete `credits` records including how a knowledge holder gave
consent, `removals` still open or waiting to be purged, and `media` records
with recording consent. Full exports are for admins moving the archive and
must be stored privately.

A **public** export holds only items that are published and public. It is
open data under each item's licence (CC BY-NC-SA 4.0 unless a credit says
`all-rights-reserved`).

Not included: accounts, passwords, sessions, contributions still in review,
and the audit log. Those are in database backups only.
