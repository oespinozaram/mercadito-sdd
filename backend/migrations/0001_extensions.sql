-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION immutable_unaccent(text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS
$$ SELECT public.unaccent('public.unaccent'::regdictionary, $1) $$;
-- +goose StatementEnd

CREATE TYPE user_role AS ENUM ('rider', 'shop', 'admin');
CREATE TYPE user_status AS ENUM ('active', 'pending_review', 'rejected', 'suspended');
CREATE TYPE unlock_status AS ENUM ('locked', 'endorsements', 'admin', 'revoked');
CREATE TYPE rider_label AS ENUM ('ciclista', 'mecanico');
CREATE TYPE listing_category AS ENUM ('bicicleta', 'componente', 'accesorio', 'ropa_equipo');
CREATE TYPE listing_condition AS ENUM ('nuevo', 'usado');
CREATE TYPE listing_status AS ENUM ('active', 'reserved', 'sold', 'closed');
CREATE TYPE promotion_status AS ENUM ('pending', 'active', 'rejected');
CREATE TYPE report_target AS ENUM ('listing', 'user');
CREATE TYPE report_status AS ENUM ('open', 'resolved');
CREATE TYPE report_resolution AS ENUM ('confirmed_fraud', 'confirmed_other', 'dismissed');

-- +goose Down
DROP TYPE report_resolution, report_status, report_target, promotion_status, listing_status,
  listing_condition, listing_category, rider_label, unlock_status, user_status, user_role;
DROP FUNCTION immutable_unaccent(text);
