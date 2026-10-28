-- +goose Up
-- UpsertTags arbitrates on (project_id, lower(name)). The older UNIQUE
-- (project_id, name) is implied by that index and, being a second unique
-- index, let two concurrent inserts of the same new tag fail with a 23505 the
-- ON CONFLICT clause does not cover (ingest with a run tag, Mailpit tag edits).
ALTER TABLE tags DROP CONSTRAINT tags_project_id_name_key;

-- +goose Down
ALTER TABLE tags ADD CONSTRAINT tags_project_id_name_key UNIQUE (project_id, name);
