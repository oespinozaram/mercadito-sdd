-- +goose Up
-- NULL = sin verificar. Toda cuenta nueva nace así (spec 003, FR-005).
ALTER TABLE users ADD COLUMN email_verified_at timestamptz;
-- Las cuentas anteriores a este cambio se dan por verificadas, sin importar rol ni estado (FR-020).
UPDATE users SET email_verified_at = now();

-- Una fila por usuario: un enlace nuevo reemplaza al anterior (FR-007).
CREATE TABLE email_verifications (
  user_id    uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE email_verifications;
ALTER TABLE users DROP COLUMN email_verified_at;
