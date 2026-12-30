ALTER TABLE distributions ADD COLUMN stage TEXT NOT NULL DEFAULT 'plan' CHECK (stage IN ('plan', 'cart', 'posted', 'skipped'));

UPDATE distributions
SET stage = CASE status
    WHEN 'published' THEN 'posted'
    WHEN 'cancelled' THEN 'skipped'
    ELSE 'plan'
END;
