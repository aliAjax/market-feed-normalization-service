CREATE TABLE IF NOT EXISTS market_sources (id text PRIMARY KEY, name text NOT NULL, exchange text NOT NULL, priority integer NOT NULL, enabled boolean NOT NULL DEFAULT true);
CREATE TABLE IF NOT EXISTS instruments (symbol text PRIMARY KEY, exchange text NOT NULL, currency char(3) NOT NULL, price_scale integer NOT NULL, qty_scale integer NOT NULL);
CREATE TABLE IF NOT EXISTS session_sequences (session_id text PRIMARY KEY, in_seq bigint NOT NULL, out_seq bigint NOT NULL, updated_at timestamptz NOT NULL DEFAULT now());
