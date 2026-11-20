BEGIN;

-- Reopening checkout resumes the same payment rather than replacing its
-- reference and making an earlier successful charge unrecognizable.
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS payment_authorization_url TEXT NOT NULL DEFAULT '';

COMMIT;
