-- +goose Up
CREATE TABLE zones (
  id         serial PRIMARY KEY,
  name       text NOT NULL UNIQUE CHECK (char_length(name) BETWEEN 2 AND 80),
  active     boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE zone_neighbors (
  zone_id     int NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
  neighbor_id int NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
  PRIMARY KEY (zone_id, neighbor_id),
  CHECK (zone_id <> neighbor_id)
);

CREATE TABLE users (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  email         citext NOT NULL UNIQUE,
  password_hash text NOT NULL,
  role          user_role NOT NULL,
  status        user_status NOT NULL DEFAULT 'active',
  zone_id       int REFERENCES zones(id) ON DELETE RESTRICT,
  unlock_status unlock_status NOT NULL DEFAULT 'locked',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CHECK (role = 'admin' OR zone_id IS NOT NULL)
);
CREATE INDEX users_zone_idx ON users(zone_id);

CREATE TABLE rider_profiles (
  user_id      uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  display_name text NOT NULL CHECK (char_length(display_name) BETWEEN 2 AND 80),
  label        rider_label NOT NULL,
  phone        text NOT NULL CHECK (phone ~ '^[0-9]{10}$'),
  photo_path   text,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE shop_profiles (
  user_id       uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  business_name text NOT NULL CHECK (char_length(business_name) BETWEEN 2 AND 120),
  address       text NOT NULL,
  phone         text NOT NULL CHECK (phone ~ '^[0-9]{10}$'),
  logo_path     text,
  reviewed_by   uuid REFERENCES users(id),
  reviewed_at   timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions(user_id);

CREATE TABLE password_reset_tokens (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE password_reset_tokens, sessions, shop_profiles, rider_profiles, users, zone_neighbors, zones;
