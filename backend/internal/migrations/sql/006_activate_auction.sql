-- Scheduled and active auctions both require complete terms.
ALTER TABLE auctions
    DROP CONSTRAINT auctions_status_check,
    DROP CONSTRAINT scheduled_requires_terms,
    ADD CONSTRAINT auctions_status_check CHECK (status IN ('draft', 'scheduled', 'active')),
    ADD CONSTRAINT published_requires_terms CHECK (status = 'draft' OR currency IS NOT NULL);
