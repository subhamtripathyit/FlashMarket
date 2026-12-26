-- Replace the original draft-only restriction. A draft may now have either
-- no terms or one complete set of terms; partial schedules are never saved.
ALTER TABLE auctions DROP CONSTRAINT auctions_check;
ALTER TABLE auctions ADD CONSTRAINT auctions_terms_complete CHECK (
    (currency IS NULL AND start_price_minor IS NULL AND starts_at IS NULL AND ends_at IS NULL)
    OR
    (currency IS NOT NULL AND start_price_minor IS NOT NULL
     AND currency = 'USD' AND start_price_minor > 0
     AND starts_at IS NOT NULL AND ends_at IS NOT NULL
     AND ends_at >= starts_at + interval '1 hour')
);
