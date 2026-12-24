-- An auction is a sale attempt for one product. Terms stay empty while it is a draft.
-- Publishing and the price/time rules belong to a later reviewed feature.
CREATE TABLE auctions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id uuid NOT NULL REFERENCES products(id),
    seller_id uuid NOT NULL REFERENCES users(id),
    status text NOT NULL DEFAULT 'draft' CHECK (status = 'draft'),
    currency text,
    start_price_minor bigint,
    starts_at timestamptz,
    ends_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (currency IS NULL AND start_price_minor IS NULL AND starts_at IS NULL AND ends_at IS NULL)
);

CREATE INDEX auctions_seller_id_idx ON auctions(seller_id);
CREATE INDEX auctions_product_id_idx ON auctions(product_id);
