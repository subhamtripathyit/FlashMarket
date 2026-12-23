-- Products belong to the account creating them. Auctions can reference them later.
CREATE TABLE products (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 title text NOT NULL CHECK (char_length(btrim(title)) BETWEEN 1 AND 120),
 description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 5000),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX products_owner_id_idx ON products(owner_id);
