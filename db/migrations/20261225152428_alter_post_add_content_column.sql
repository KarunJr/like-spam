-- +goose Up
ALTER TABLE posts
ADD COLUMN content VARCHAR(200) NOT NULL;

-- +goose Down
ALTER TABLE 
DROP COLUMN content;
