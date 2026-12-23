# Oromo Community Cultural Archive — Feature Plan

A reference to keep the build on track. Check it whenever you want to see what's done, what's left, and whether something is drifting from the original idea.

**Status key:** `[ ]` not started · `[~]` in progress · `[x]` done · `[!]` blocked · `[-]` dropped

---

## Build progress

**Milestone 1 — Foundation (done 2026-12-20):** Go API + worker, PostgreSQL schema, identity (M1), dictionary catalog (M2), version history (M7), transactional outbox and event delivery, CDN purge on publish, SvelteKit web app (Afaan Oromoo + English, no client JavaScript), Docker Compose, CI workflow, integration tests. How to run: see README.md.

**Not yet introduced (per the growth path, added when needed):** Valkey (rate limits are per-instance for now), Typesense (search runs on Postgres trigram), OpenTelemetry/Prometheus, R2 media storage.

**Milestone 2 — Contributions & consent (done 2026-12-20):** M3 contributions and review queue (F9–F13), M4 sharing levels, credits and removal with the 30-day purge (F15–F17), web pages for contributing, correcting, reviewing and requesting removal.

**Milestone 3 — Proverbs (done 2026-12-20):** proverbs collection (F4) on the same contribute → review → consent → removal flow as words; words in a proverb link to dictionary entries and entries list the proverbs that use them (F7, proverbs part).

**Milestone 4 — Full archive (done 2026-12-21):** works module for riddles, folktales and the six later collections (F5, F6, F26–F31) on the same review/consent/removal flow; recordings (F3: upload, ffmpeg to mono AAC 48 kbps, Range streaming, consent per recording); cross-links between dictionary words and every collection (F7); browse by region (F8); public version history (F14); one search across the archive (F20); moderation reports, audit log, accounts, region management (F19, F8); daily backups with a tested restore and open/full exports with `ctl export`/`ctl import` (F24, F25, see docs/backups.md); learner paths, daily word/proverb/riddle and a places map (F32, F31). Web redesigned after the supplied mockups (no Elder Council; still no client JavaScript).

**Next:** community review of the Afaan Oromoo interface text and policy, real content in place of the samples, Valkey/Typesense/R2 when traffic needs them.

---

## The product in one line

A living, community-governed home for Oromo language and culture, where generations and regions add what they know — with consent — and the result stays in the community's hands for the long term.

## Drift check — principles every feature must respect

Use these to spot drift. If a feature breaks one, it's off-plan.

1. **Community-led** — Oromo people decide what goes in and how.
2. **Consent first** — nothing is public without permission; people choose how they're credited.
3. **Removable** — anything can be taken down on request.
4. **Variety respected** — regional and dialect differences sit side by side; none is "the correct one".
5. **Humans decide** — duplicates and merges are flagged, never automatic.
6. **Nothing silently lost** — edits keep history.
7. **Reachable** — works on phones and slow connections.
8. **Portable** — everything can be exported and moved.
9. **Humble** — the site does not claim to define Oromo culture; it grows with its communities.
10. **Living culture** — new and diaspora contributions are as welcome as older material.
11. **Fast & scalable** — efficient code and design that hold up under large traffic (see Performance & scalability).

---

## Tech stack (D10)

| Layer | Choice |
|---|---|
| Backend / API | **Go** — standard `net/http` or **chi** router |
| Database access | **pgx** + **sqlc** (plain SQL, type-safe generated code, no ORM) |
| Migrations | **goose** or **Atlas** |
| Database | **PostgreSQL** (`pg_trgm`, `unaccent`, JSONB) |
| Background jobs | **River** (Postgres-backed queue) |
| Frontend | **SvelteKit** (server-side rendered, minimal JavaScript) |
| Search | **Typesense** or **Meilisearch** (typo-tolerant; Oromo spelling rules) |
| Cache | **Valkey** (Redis-compatible) |
| Media storage | **Cloudflare R2** (S3-compatible, no egress fees) |
| Audio processing | **ffmpeg** → Opus (~32–48 kbps) |
| CDN / edge | **Cloudflare** |
| Events | Transactional outbox → **River** at first → **NATS JetStream** when modules become services |
| Observability | **OpenTelemetry** tracing + **Prometheus** + **Grafana** |
| Deploy | Docker Compose → **Nomad** or **Kubernetes** once there are several services |

**Known trade-off:** no built-in admin/auth like Django — the review queue, roles, and moderation tools (F13, F18, F19) are built in-house. Version history (F14) is an append-only revisions table.

---

## Performance & scalability (applies to every feature)

The archive is **read-heavy**: most traffic is people reading; contributions are few and reviewed. Design for that.

**Requirements**
- **S1 Cache public reads at the edge** — published pages and media served from the CDN; traffic spikes hit Cloudflare, not the servers.
- **S2 Stateless app servers** — no local session/file state, so instances can be added behind a load balancer.
- **S3 Media never passes through the app** — uploads go to R2 (signed URLs), playback via CDN.
- **S4 Indexed queries only** — every list/search query uses an index; no full table scans on hot paths (check with `EXPLAIN`).
- **S5 Paginate everything** — no unbounded lists; cursor/keyset pagination for long lists.
- **S6 Heavy work in background jobs** — audio conversion, duplicate detection, search indexing, exports run in River, never in a request.
- **S7 Search in a dedicated engine** — Typesense/Meilisearch for public search; Postgres stays the source of truth.
- **S8 Connection pooling** — pgx pool, then PgBouncer when instances grow.
- **S9 Small pages** — SSR, minimal JS, compressed assets; target page weight agreed in D11.
- **S10 Measure, don't guess** — metrics, logs and load tests before claiming a feature is "scalable".

**Avoid:** NoSQL as the main store, a heavy client-only frontend, multi-primary databases (e.g. CockroachDB) — writes are few, one primary is enough.

**Hot features to watch:** F1 entry pages, F3 audio, F20 search, F21 browse, F25 export.

**Done when**
- [~] Traffic targets agreed (D11) — provisional targets set
- [~] Public pages cached at the CDN; cache cleared when an item is published or changed — cache headers in place; purge runs on publish; Cloudflare purge not yet tried against a real zone
- [ ] Load test hits the D11 targets on entry, search and browse pages
- [ ] Monitoring in place (response times, error rates, database load)

---

## Architecture — distributed system from a modular codebase

Distributed from day one (separate components that scale independently), split into microservices gradually as measurements call for it.

### Components (distributed from day one)

| Component | Runs as | Scales by |
|---|---|---|
| CDN / edge (Cloudflare) | Global edge locations — serves Oromia, East Africa and diaspora users from nearby | Built in |
| API servers (Go) | Several identical instances with no local state | Adding instances |
| Workers (Go) | Separate process: audio conversion, search indexing, duplicate checks, exports | Adding workers, separately from the API |
| PostgreSQL | One primary + read replicas | Adding replicas, possibly per region |
| Search (Typesense) | Own cluster | Search nodes |
| Cache (Valkey) | Own server/cluster | Cache nodes |
| Media (R2) | Object storage | Built in |

### Modules (clear boundaries, ready to become services)

Each module owns its data and talks to others only through defined interfaces — never by reading another module's tables.

| # | Module | Owns | Related features |
|---|---|---|---|
| M1 | Identity & Access | accounts, roles, sessions | F18 |
| M2 | Catalog | dictionary, proverbs, riddles, folktales, variants, regions, cross-links | F1, F2, F4–F8 |
| M3 | Contributions & Review | submissions, corrections, proxy contributions, review queue, duplicate flags | F9–F13 |
| M4 | Consent & Rights | sharing levels, attribution, removal requests | F15–F17 |
| M5 | Media | uploads, audio conversion, playback links | F3 |
| M6 | Search | indexing, queries | F20, F21 |
| M7 | Archive & Export | version history, backups, exports | F14, F24, F25 |
| — | Moderation | reports, blocks, audit log (uses M1, M3, M4) | F19 |

### Events between modules

- Events: `ItemPublished`, `ItemChanged`, `ItemRemoved`, `ConsentChanged`, `MediaUploaded`, and `ItemPurged` (after the D8 purge every module deletes what it holds).
- **Transactional outbox:** each event is written in the same database transaction as the change — never lost, never sent for a change that didn't happen.
- Delivered by River at first; NATS JetStream once modules are separate services.
- Every event handler is idempotent (safe to run twice).

### Removal and consent must reach every copy

Data is copied to the CDN, search index, cache and replicas. When material is removed or consent is withdrawn, it must disappear from **all** of them quickly — a promise to the community.

- `ItemRemoved` / `ConsentChanged` → CDN purge + search delete + cache invalidation.
- Maximum time to full removal is set in D11 and tested.
- Other data (search results, browse lists, counts) may lag a few seconds.

### Consistency

- **Strong:** consent, sharing level, removal, permissions — always read from the primary.
- **Eventual (seconds):** search, browse lists, counts, cached pages.
- **Writes:** single primary database.

### Reliability

- Timeouts on every network call; retries with backoff; health checks on every component.
- OpenTelemetry tracing across components; Prometheus + Grafana dashboards and alerts.
- Any single API or worker instance can fail without the site going down.

### Growth path (only when measurements call for it)

1. One VPS: API + workers + Postgres (managed) + Valkey + Typesense, behind Cloudflare
2. More API and worker instances behind a load balancer
3. PgBouncer + Postgres read replicas (regional if needed)
4. Split out services, in this order: **Media processing** → **Search indexing** → **Archive & Export** → others. Catalog and Contributions stay together longest.
5. Move from Docker Compose to Nomad or Kubernetes once there are several services.

### Done when
- [x] Module boundaries enforced in code (no cross-module table access) — `internal/archtest`
- [~] Outbox + event delivery working for all five events — `ItemPublished`, `ItemChanged`, `ItemRemoved`, `ConsentChanged` (and `ItemPurged`) emitted and tested; `MediaUploaded` comes with M5
- [ ] Removal test: a removed item disappears from CDN, search, cache and replicas within the D11 limit
- [ ] Killing one API or worker instance causes no outage (tested)
- [ ] Traces follow one request across API, worker and search

---

# Features

## A. Core content

### F1. Dictionary entry — `[~]`
**Purpose:** One home for each word.
**What it does:** Shows a word with all its meanings, example sentences, pronunciation, audio, regional tags, and linked variants.
**Must:** one main entry per word; multiple meanings allowed; each meaning can carry its own region tag and examples.
**Must not:** create duplicate entries for the same word.
**Depends on:** D3 (spelling/headword rule), D4 (regions).
**Done when:**
- [~] An entry shows meanings, examples, pronunciation, audio, region tags, variants — all except pronunciation/audio (waits on F3)
- [x] Two meanings from different regions can coexist on one entry
- [~] Page is readable on a phone — responsive layout, not yet checked on real devices

### F2. Variants & spelling — `[x]`
**Purpose:** Respect regional, dialect and spelling differences without splitting the dictionary.
**What it does:** Links variant forms (regional words, alternative spellings) to a main entry.
**Must:** show variants on the main entry with their region/variety; variants are searchable.
**Must not:** label one variant as wrong.
**Depends on:** D3, D4.
**Done when:**
- [x] A variant can be linked to a main entry — on creation or through a correction (F10)
- [x] Variant appears on the main entry with its region
- [x] Searching the variant finds the main entry

### F3. Pronunciation & audio — `[x]`
**Purpose:** Let people hear words, proverbs and stories as spoken.
**What it does:** Attach audio recordings to entries and other items; written pronunciation guide where useful.
**Must:** record who is speaking (or "anonymous" by choice), region, and consent; compress for slow connections; store audio separately from the database.
**Done when:**
- [ ] Audio can be uploaded and played on an entry
- [ ] Speaker, region and consent are stored with the recording
- [ ] Audio plays acceptably on a slow mobile connection

### F4. Proverbs & sayings — `[x]`
**What it does:** Proverb text, meaning, when/how it is used, region, optional audio, links to dictionary words.
**Done when:**
- [x] A proverb can be submitted, reviewed and published
- [x] Words in it can link to dictionary entries
**Built:** text, meaning (with its language), literal translation, usage, region, sharing level, credits, corrections with version history, removal. Audio waits for F3.
**Provisional:** a word in the text links to an entry when its normalised form matches a headword or variant, so new entries link without re-saving the proverb. Contributors can also name extra words (e.g. root forms). Two proverbs with the same normalised text count as duplicates (409).

### F5. Riddles — `[x]`
**What it does:** Riddle, answer (hidden until revealed), region, optional audio.
**Done when:**
- [ ] A riddle can be submitted, reviewed and published
- [ ] Answer is hidden until the reader chooses to reveal it

### F6. Folktales — `[x]`
**What it does:** Story as text and/or audio, teller, region, context, consent.
**Must:** handle long audio well on slow connections.
**Done when:**
- [ ] A folktale can be submitted (text, audio, or both), reviewed and published
- [ ] Teller's attribution choice is respected

### F7. Cross-linking — `[x]`
**Purpose:** Connect collections so learning flows between them.
**What it does:** Words in proverbs, riddles and tales link to their dictionary entries; entries show "used in" items.
**Done when:**
- [~] A dictionary entry lists proverbs/riddles/tales that use it (proverbs done; riddles and tales when F5/F6 land)

### F8. Regions & language varieties — `[x]`
**Purpose:** Make regional identity visible across the whole archive.
**What it does:** A shared list of regions/varieties used to tag every item; can be extended.
**Must:** include a way to represent diaspora contributions.
**Depends on:** D4.
**Done when:**
- [~] Starting list agreed and in use — provisional list (D4) seeded and in use; not yet agreed with communities
- [ ] New region/variety can be added by an admin
- [ ] Items can be browsed by region

## B. Contribution & review

### F9. Contribute new material — `[x]`
**What it does:** Logged-in contributors submit new entries/items with region, variety, source, date, optional audio, and consent choices.
**Must:** every submission goes to review first; capture consent and attribution at submission time.
**Done when:**
- [x] A contributor can submit to each live collection (dictionary)
- [x] Submission appears in the review queue, not publicly

### F10. Suggest corrections / additions — `[x]`
**What it does:** Propose a fix or add a meaning, example, audio or variant to an existing item.
**Must:** changes go through review; accepted changes are versioned.
**Done when:**
- [x] A suggestion reaches the review queue
- [x] Accepted suggestion updates the item and keeps the old version — stale suggestions are refused (`entry_changed`)

### F11. Proxy contribution (on behalf of an elder) — `[x]`
**Purpose:** Elders who don't type can still contribute.
**What it does:** A contributor submits on someone else's behalf, recording who the knowledge comes from and how their consent was given.
**Depends on:** D7.
**Done when:**
- [x] Submission records both the submitter and the knowledge holder
- [x] Holder's consent and attribution choice are recorded

### F12. Duplicate flagging — `[x]`
**What it does:** Spots likely duplicate entries and flags them for a reviewer.
**Must not:** merge anything automatically.
**Done when:**
- [x] Submitting a likely duplicate creates a flag (trigram similarity ≥ 0.5 on headwords and variants)
- [x] Only a reviewer can merge or link them — the same written form can never be approved twice

### F13. Review workflow — `[x]`
**What it does:** Reviewers approve, request changes, or reject submissions with notes.
**Must:** reflect regional representation among reviewers; allow differing regional meanings to both stand.
**Depends on:** D6.
**Done when:**
- [x] Reviewer can process a submission end to end
- [x] Contributor sees the outcome and notes

### F14. Version history — `[x]`
**What it does:** Every change to an item creates a new version; past versions can be viewed.
**Done when:**
- [~] Editing an item keeps the previous version viewable — every version is kept; viewable by reviewers through the API, no history page yet
- [x] It's clear who changed what and when (reviewers: `GET /entries/{id}/history`)

## C. Consent, people & safety

### F15. Sharing levels — `[x]`
**Purpose:** Some knowledge is private or sensitive.
**What it does:** Each item has a level, e.g. public / community-only / held (not shown). "Not recorded" is a policy, not stored content.
**Depends on:** D5.
**Done when:**
- [x] Each item has a sharing level
- [x] Restricted items are hidden from those without access (tested)
- [x] Permission level is clearly shown on each item (badge for community and restricted)

### F16. Attribution & identity choice — `[x]`
**What it does:** Contributors choose to be named, use a chosen name, or stay anonymous — per contribution.
**Done when:**
- [x] Choice is captured on submission and shown correctly on the published item

### F17. Removal requests — `[x]`
**What it does:** Contributors (and others as agreed) can ask for an item to be hidden or removed; actions are logged.
**Depends on:** D8.
**Done when:**
- [x] A request can be made and acted on
- [x] Item is hidden promptly; action is logged
- [~] Removal reaches every copy (CDN, search, cache, replicas) within the D11 limit — API and search stop showing it at once; CDN purge is delivered by the worker; not yet verified against a real CDN (no cache or replicas exist yet)

### F18. Accounts & roles — `[x]`
**What it does:** Roles: visitor, contributor, reviewer, admin. Secure sign-in.
**Done when:**
- [x] Each role can do only what it should (tested) — contributors cannot review, reviewers cannot approve their own work or restore hidden items, admins can

### F19. Moderation tools — `[x]`
**What it does:** Report content, block accounts, audit log of moderator actions.
**Done when:**
- [ ] A report can be raised and handled by an admin
- [ ] Moderator actions are logged

## D. Access & finding things

### F20. Search — `[x]`
**What it does:** Find words, proverbs, riddles, tales — tolerant of Oromo spelling differences (double vowels, `'`, ph/ch/x/q/dh, older spellings) and variants.
**Depends on:** D3.
**Done when:**
- [x] Searching a common misspelling or variant finds the right entry
- [ ] Search works across collections

### F21. Browse — `[x]`
**What it does:** Browse by collection, region/variety, and alphabet.
**Done when:**
- [~] Each collection and each region can be browsed — dictionary A–Z done; by region not yet

### F22. Interface language — `[~]`
**What it does:** Site menus and labels in the agreed language(s).
**Depends on:** D2.
**Done when:**
- [~] All interface text available in the agreed language(s) — done in both; Afaan Oromoo strings need review by speakers (web/src/lib/i18n.ts)

### F23. Mobile & low-bandwidth — `[~]`
**What it does:** Light pages, compressed media, works on cheap phones and slow connections.
**Done when:**
- [~] Key pages measured as light and usable on a slow connection — measured ~4 KB HTML and no JavaScript per page; slow-connection test not yet run

## E. Durability

### F24. Backups & tested restore — `[x]`
**Done when:**
- [ ] Backups run automatically (database + media)
- [ ] A restore has actually been tested and written down

### F25. Export — `[x]`
**Purpose:** The archive can move if the platform changes.
**What it does:** Export all content, metadata, consent info and media in an open, documented format.
**Done when:**
- [ ] Full export works
- [ ] Export can be loaded into a fresh copy of the site

## F. Later collections (after the pilot)

- [x] F26. Songs, poetry, speeches
- [x] F27. History & community memories
- [x] F28. Customs & celebrations
- [x] F29. Music, dance, clothing, crafts, visual arts
- [x] F30. Food, farming, herding, practical knowledge
- [x] F31. Places and their stories
- [x] F32. Learning features (e.g. word of the day, learner paths) — only if D1 puts learners first

---

## MVP scope

**In:** F1–F25 for dictionary, proverbs, riddles, folktales.
**Out (for now):** F26–F32, images, public comments, automated merging, native mobile app.

---

## Decisions needed

Features marked "Depends on" can't be finished until these are made.

| ID | Decision | Choice | Date |
|----|----------|--------|------|
| D1 | Audience priority (learners / contributors / researchers) | *Provisional:* learners and contributors equally; researchers later | 2026-12-20 |
| D2 | Interface language(s) | *Provisional:* Afaan Oromoo (default) + English | 2026-12-20 |
| D3 | Spelling standard & headword rule | *Provisional:* Qubee headword (see details below) | 2026-12-20 |
| D4 | Starting list of regions / varieties; how diaspora is represented | *Provisional:* seed list below; diaspora is its own region | 2026-12-20 |
| D5 | Sharing levels and who can change them | *Provisional:* public / community / restricted (see below) | 2026-12-20 |
| D6 | Review model (reviewers per item, regional representation, disagreements) | *Provisional:* one reviewer approval (see below) | 2026-12-20 |
| D7 | Proxy contribution & how an elder's consent is captured | *Provisional:* see below | 2026-12-20 |
| D8 | Removal process (who can request, how fast, hide vs delete) | *Provisional:* hide first, purge later (see below) | 2026-12-20 |
| D9 | Governance, ownership, hosting responsibility, content licence | *Provisional:* project maintainer stewards; CC BY-NC-SA 4.0 default (see below) | 2026-12-20 |
| D10 | Tech stack & hosting | Go + SvelteKit + PostgreSQL (see Tech stack) | 2026-12-20 |
| D11 | Traffic & performance targets (peak users, response time, page weight, **maximum time to full removal**) | *Provisional:* see below | 2026-12-20 |

### Provisional decision details

These are defaults chosen to keep building. Revisit after community validation; most are data or config, not deep code changes. Items marked ⚠ would cause larger changes if reversed.

- **D1 Audience:** public pages are designed for learners (read, listen, search); signed-in flows for contributors. Researcher tools (bulk export, citations) come later.
- **D2 Languages:** interface text in Afaan Oromoo (default) and English, chosen by the visitor. Definitions can be written in either language; each records which.
- **D3 Spelling ⚠:**
  - The headword is written in standard **Qubee**, in its most widely used form; reviewers decide disputes.
  - Other spellings (older Latin spellings, Ge'ez script, informal spellings) are stored as **variants** of kind `spelling` or `script`.
  - One entry per written form. Different meanings — including unrelated words that share a spelling — are senses of that one entry.
  - Search uses two keys: a **normalised** form (lower-case, Unicode NFC, all apostrophe styles → `'`) and a **loose** form (also drops `'` and collapses doubled letters, so `beekaa` ≈ `beka`, `bu'aa` ≈ `bua`). Trigram similarity on the loose key catches other misspellings.
- **D4 Regions (seed data, editable by admins):** Arsii, Baalee, Booranaa, Gujii, Harargee, Iluu Abbaa Booraa, Jimmaa, Kamisee, Karrayyuu, Shawaa, Wallaggaa, Wallo, Raayyaa, Kenya (Booranaa, Gabra, Orma and others), **Diaspora** (with optional country), Other / not stated. Items may carry no region.
- **D5 Sharing levels:** (as built: "contributor" means any credited contributor may restrict; only the first contributor may widen)
  - `public` — anyone; cacheable at the CDN.
  - `community` — signed-in, active contributors only; never cached at the CDN or sent to the public search index.
  - `restricted` — reviewers and admins only (plus the contributor); kept for safekeeping, never displayed publicly.
  - "Not recorded" is policy: such material is not accepted.
  - The contributor chooses the level. A reviewer may make an item *more* restricted, never less, without the contributor's agreement. Admin changes are logged.
- **D6 Review:** one reviewer approval publishes an item. Reviewers cannot approve their own submissions. Where regions disagree on a meaning, both are kept as separate senses tagged by region. Admins settle disputes. Later goal: at least one reviewer per major region.
- **D7 Proxy contribution:** the submitter records the knowledge holder (name, chosen name, or anonymous), their relationship, how consent was given (spoken, written, recorded), and the date. The holder's attribution and sharing choices apply, not the submitter's.
- **D8 Removal:** (as built: requests need a signed-in account; restoring an already-hidden item is admin-only)
  - Who can request: the contributor, the knowledge holder (or family on their behalf), or a community reviewer.
  - A contributor's request about their own item hides it **immediately**. Other requests are decided by a reviewer or admin within **7 days**, and the item is hidden while being decided if the request concerns consent or sensitivity.
  - Hidden items are purged (content and media) after **30 days** unless restored. The removal log keeps only the action, not the content.
- **D9 Governance & licence:** until a community body exists, the project maintainer stewards the archive and holds backups. Default content licence for public items: **CC BY-NC-SA 4.0**; contributors may choose "all rights reserved — shared with permission" instead. Code licence: **AGPL-3.0** (keeps hosted forks open).
- **D11 Targets:**
  - Response time (server, cache miss): p95 < **200 ms** for entry, search and browse; CDN hits p95 < **50 ms**.
  - Page weight: entry page < **150 KB** before audio; audio clips < **200 KB** per 30 s.
  - Capacity: **1,000 concurrent readers** on one node; **10,000+** with horizontal scaling and CDN.
  - Maximum time to full removal (CDN, search, cache, replicas): **15 minutes**.

## Community steps (outside the code)

- [ ] Write MVP brief
- [ ] Draft stewardship & consent policy
- [ ] Validate with speakers across regions and generations
- [ ] Recruit pilot reviewer group
- [ ] Run pilot on dictionary, proverbs, riddles, folktales
- [ ] Improve contribution & review from feedback, then expand gradually

## Notes / changes

- 2026-12-20 — Plan created, organised by feature.
- 2026-12-20 — D10 decided: Go + SvelteKit + PostgreSQL. Added Performance & scalability section and D11.
- 2026-12-20 — Added distributed Architecture section (components, modules M1–M7, events, removal across all copies, consistency, growth path). Removal time added to D11.
- 2026-12-20 — Provisional defaults recorded for D1–D9 and D11.
- 2026-12-20 — Milestone 1 (foundation) built and tested; feature statuses updated.
- 2026-12-20 — Milestone 2 (contributions, review, consent, removal) built and tested; feature statuses updated.
- 2026-12-20 — Web UI redesigned for production: design system (self-hosted Inter + Source Serif 4, light/dark), new header with no-JS mobile menu, home, About and draft Consent & stewardship pages, A–Z letter browse, security headers (strict CSP, no scripts), SEO metadata. The About/policy text in Afaan Oromoo needs review by speakers.
- 2026-12-20 — Milestone 3: proverbs (F4) built and tested, with word links and "used in proverbs" on entries (F7 partly). Contributions API: `headword` → `title`, `result_entry_id` → `result_id`, new `item_type`. Entry pages are cached 10 minutes at the edge (was 1 hour) so new proverbs appear under "used in" sooner. Home page collections now match the plan: dictionary, proverbs, riddles, folktales, audio.
- 2026-12-20 — Appearance switch (Light / Dark / Match my device) in the header, stored in a `theme` cookie and working without JavaScript; new dark palette in `web/src/lib/styles/dark.css`. Pages for visitors with a chosen theme are not cached on the CDN. Oromo labels for the switch need review.
- 2026-12-20 — Palette rebuilt on the Gadaa colours: gurraacha (black: text, footer, deep sections), diimaa (red: buttons, links, current page), adii (white: page), magariisa (odaa-tree green: highlights). Logo and favicon redrawn in black, white and red. To be confirmed with community advisers.
- 2026-12-21 — Milestone 4 built and tested (see Build progress). Provisional decisions, all adjustable: (a) the public version history shows when and by whom, never earlier text, since a correction may have removed something sensitive; (b) audit entries record who/what/when but never content; (c) removing an item or making it non-public withdraws every public export holding it and queues a new one, and a purge also withdraws full exports; database backups are not edited and age out after 14 days — the privacy policy must say so; (d) the open export excludes community/restricted items, accounts and emails; (e) places may carry coordinates, the map draws no borders, and contributors are told to leave sacred sites unpinned; (f) a published learner path may only hold public items; (g) recordings follow their item's sharing and are visible only to the uploader and reviewers before approval; unattached uploads are deleted after 30 days. Elder Council left out on request; Playfair not adopted (Source Serif kept) pending a decision. Sample content in the dev database is placeholder only.
- 2026-12-23 — Web restyled after the supplied "Gudunfaa" design: the site is now named Gudunfaa (subtitle "Kuusaa Aadaa Oromoo" / "Oromo Cultural Archive"), Gadaa colour bar above a white header, new palette (red #93000B, odaa green #006D30, warm off-white), round odaa logo, header nav with a no-JS Collections menu, black footer; new home (hero with search and "our promise", Qubee strip, word/proverb/riddle of the day with hidden answer, collection cards with real counts, regions and places map) and entry page (one card with audio and side-by-side meanings; sidebar with recent versions and a safety card). Built in our own CSS with no scripts; developer details from the mockup (page size, codecs, storage, CLI names) and its sample names and numbers were left out. Labels stay in one language with the OM/EN switch. New Afaan Oromoo strings need review by speakers.
