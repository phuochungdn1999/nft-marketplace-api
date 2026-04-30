CREATE TABLE IF NOT EXISTS users (
  wallet      TEXT PRIMARY KEY,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth_nonces (
  wallet      TEXT PRIMARY KEY,
  nonce       TEXT NOT NULL,
  expires_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS listings (
  id            UUID PRIMARY KEY,
  seller        TEXT NOT NULL REFERENCES users(wallet),
  token_address TEXT NOT NULL,
  token_id      TEXT NOT NULL,
  price_wei     NUMERIC(78,0) NOT NULL,
  status        TEXT NOT NULL CHECK (status IN ('open','sold','cancelled')),
  idem_key      TEXT UNIQUE,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS listings_status_created_idx ON listings(status, created_at DESC);

CREATE TABLE IF NOT EXISTS offers (
  id          UUID PRIMARY KEY,
  listing_id  UUID NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
  buyer       TEXT NOT NULL REFERENCES users(wallet),
  amount_wei  NUMERIC(78,0) NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
