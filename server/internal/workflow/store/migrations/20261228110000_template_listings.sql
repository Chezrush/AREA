-- What the team changed in the Store since the release: the templates themselves are files of the
-- binary (server/templates). A template without a row is published, and featured when its file says so.

-- +goose Up
CREATE TABLE template_listings (
    id         uuid PRIMARY KEY,
    slug       text        NOT NULL,
    published  boolean     NOT NULL DEFAULT true,
    featured   boolean     NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_template_listings_slug UNIQUE (slug),
    CONSTRAINT ck_template_listings_slug CHECK (char_length(slug) BETWEEN 1 AND 64)
);

-- +goose Down
DROP TABLE template_listings;
