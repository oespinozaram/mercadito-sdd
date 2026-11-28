-- +goose Up
CREATE TABLE listing_promotions (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  listing_id   uuid NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
  price_cents  bigint NOT NULL CHECK (price_cents >= 0),
  status       promotion_status NOT NULL DEFAULT 'pending',
  activated_at timestamptz,
  ends_at      timestamptz,
  reviewed_by  uuid REFERENCES users(id),
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX listing_promotions_listing_idx ON listing_promotions(listing_id, status, ends_at);

CREATE TABLE shop_promotions (
  id               uuid PRIMARY KEY DEFAULT uuidv7(),
  shop_id          uuid NOT NULL REFERENCES users(id),
  title            text NOT NULL CHECK (char_length(title) BETWEEN 3 AND 100),
  description      text NOT NULL CHECK (char_length(description) BETWEEN 10 AND 1000),
  image_path       text NOT NULL,
  keywords         text[] NOT NULL CHECK (cardinality(keywords) BETWEEN 1 AND 10),
  months           smallint NOT NULL CHECK (months BETWEEN 1 AND 12),
  unit_price_cents bigint NOT NULL CHECK (unit_price_cents >= 0),
  total_cents      bigint NOT NULL CHECK (total_cents >= 0),
  status           promotion_status NOT NULL DEFAULT 'pending',
  activated_at     timestamptz,
  ends_at          timestamptz,
  reviewed_by      uuid REFERENCES users(id),
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX shop_promotions_keywords_idx ON shop_promotions USING GIN (keywords);
CREATE INDEX shop_promotions_shop_idx ON shop_promotions(shop_id, status, ends_at);

CREATE TABLE reports (
  id                uuid PRIMARY KEY DEFAULT uuidv7(),
  reporter_id       uuid NOT NULL REFERENCES users(id),
  target_type       report_target NOT NULL,
  target_listing_id uuid REFERENCES listings(id),
  target_user_id    uuid REFERENCES users(id),
  reason            text NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 1000),
  status            report_status NOT NULL DEFAULT 'open',
  resolution        report_resolution,
  resolved_by       uuid REFERENCES users(id),
  resolved_at       timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CHECK ((target_type = 'listing' AND target_listing_id IS NOT NULL)
      OR (target_type = 'user' AND target_user_id IS NOT NULL)),
  CHECK (status = 'open' OR resolution IS NOT NULL)
);

CREATE TABLE settings (
  id                             smallint PRIMARY KEY CHECK (id = 1),
  min_endorsements               smallint NOT NULL DEFAULT 3 CHECK (min_endorsements BETWEEN 1 AND 20),
  listing_promo_price_cents      bigint NOT NULL DEFAULT 9900 CHECK (listing_promo_price_cents >= 0),
  shop_promo_monthly_price_cents bigint NOT NULL DEFAULT 29900 CHECK (shop_promo_monthly_price_cents >= 0),
  payment_instructions           text NOT NULL DEFAULT 'Realiza tu pago por transferencia y envía tu comprobante al administrador. Activaremos tu promoción al confirmar el pago.',
  created_at                     timestamptz NOT NULL DEFAULT now(),
  updated_at                     timestamptz NOT NULL DEFAULT now()
);
INSERT INTO settings (id) VALUES (1);

-- +goose Down
DROP TABLE settings, reports, shop_promotions, listing_promotions;
