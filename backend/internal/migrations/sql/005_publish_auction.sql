-- Migration 004 already enforces complete, valid terms whenever currency is set.
ALTER TABLE auctions
    DROP CONSTRAINT auctions_status_check,
    ADD CONSTRAINT auctions_status_check CHECK (status IN ('draft', 'scheduled')),
    ADD CONSTRAINT scheduled_requires_terms CHECK (status <> 'scheduled' OR currency IS NOT NULL);
