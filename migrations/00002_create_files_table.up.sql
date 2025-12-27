CREATE TABLE files
(
    id           SERIAL PRIMARY KEY,
    user_id      INT    NOT NULL REFERENCES users (id),
    filename     TEXT   NOT NULL,
    url          TEXT   NOT NULL,
    size         BIGINT NOT NULL,
    content_type TEXT   NOT NULL,
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT now()
);