-- +goose Up
-- F32: learner paths are ordered lists of archive items chosen by reviewers.
CREATE TABLE learn_paths (
    id          uuid PRIMARY KEY,
    slug        text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) <= 60),
    title       text NOT NULL,
    summary     text NOT NULL DEFAULT '',
    level       text NOT NULL CHECK (level IN ('beginner', 'intermediate', 'advanced')),
    status      text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    position    int NOT NULL DEFAULT 0,
    created_by  uuid,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX learn_paths_list ON learn_paths (status, position, title);

CREATE TABLE learn_steps (
    id        uuid PRIMARY KEY,
    path_id   uuid NOT NULL REFERENCES learn_paths (id) ON DELETE CASCADE,
    position  int NOT NULL,
    item_type text NOT NULL,
    item_id   uuid NOT NULL,
    note      text NOT NULL DEFAULT '',
    UNIQUE (path_id, position),
    UNIQUE (path_id, item_type, item_id)
);
CREATE INDEX learn_steps_item ON learn_steps (item_id);

CREATE TABLE learn_progress (
    user_id uuid NOT NULL,
    step_id uuid NOT NULL REFERENCES learn_steps (id) ON DELETE CASCADE,
    done_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, step_id)
);

-- +goose Down
DROP TABLE learn_progress;
DROP TABLE learn_steps;
DROP TABLE learn_paths;
