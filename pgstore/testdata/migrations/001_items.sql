-- +migrate Up
CREATE TABLE items (
    id integer PRIMARY KEY,
    name text NOT NULL UNIQUE
);

-- +migrate Down
DROP TABLE items;
