-- +goose Up
CREATE UNIQUE INDEX posts_url_key ON posts (url);

-- +goose Down
DROP INDEX posts_url_key;
