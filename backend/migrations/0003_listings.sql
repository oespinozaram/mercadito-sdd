-- +goose Up
CREATE TABLE listings (
  id                uuid PRIMARY KEY DEFAULT uuidv7(),
  seller_id         uuid NOT NULL REFERENCES users(id),
  zone_id           int NOT NULL REFERENCES zones(id),
  title             text NOT NULL CHECK (char_length(title) BETWEEN 3 AND 100),
  description       text NOT NULL CHECK (char_length(description) BETWEEN 10 AND 2000),
  category          listing_category NOT NULL,
  condition         listing_condition NOT NULL,
  price_cents       bigint NOT NULL CHECK (price_cents > 0 AND price_cents <= 10000000),
  status            listing_status NOT NULL DEFAULT 'active',
  moderation_hidden boolean NOT NULL DEFAULT false,
  buyer_id          uuid REFERENCES users(id),
  published_at      timestamptz NOT NULL DEFAULT now(),
  closed_at         timestamptz,
  search_text       text GENERATED ALWAYS AS (immutable_unaccent(lower(title || ' ' || description))) STORED,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CHECK (status <> 'sold' OR buyer_id IS NOT NULL)
);
CREATE INDEX listings_search_trgm_idx ON listings USING GIN (search_text gin_trgm_ops);
CREATE INDEX listings_feed_idx ON listings(status, zone_id, published_at DESC);
CREATE INDEX listings_seller_idx ON listings(seller_id, status);

CREATE TABLE listing_photos (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  listing_id uuid NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
  position   smallint NOT NULL CHECK (position BETWEEN 0 AND 9),
  path       text NOT NULL,
  thumb_path text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (listing_id, position) DEFERRABLE INITIALLY DEFERRED
);

-- +goose Down
DROP TABLE listing_photos, listings;
