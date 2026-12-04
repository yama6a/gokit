-- +migrate Up
CREATE TABLE bookings (
    id integer PRIMARY KEY,
    item_id integer NOT NULL REFERENCES items (id),
    during tstzrange NOT NULL,
    EXCLUDE USING gist (during WITH &&)
);

-- +migrate Down
DROP TABLE bookings;
