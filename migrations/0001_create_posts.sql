-- +goose Up
CREATE TABLE IF NOT EXISTS posts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(200) NOT NULL,
    author VARCHAR NOT NULL,
    body VARCHAR(10000) NOT NULL,
    subreddit_name VARCHAR NOT NULL,
    score INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now(),
);

CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts (created_at DESC);

-- +goose Down

DROP INDEX IF EXISTS idx_posts_created_at;
DROP TABLE IF EXISTS posts;