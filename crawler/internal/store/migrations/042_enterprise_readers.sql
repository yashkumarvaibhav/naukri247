-- Extend the installed constraint so an independently released 041 stays valid.
DO $$
DECLARE previous text;
BEGIN
  SELECT pg_get_expr(conbin, conrelid) INTO STRICT previous
    FROM pg_constraint WHERE conrelid = 'jobs.boards'::regclass
    AND conname = 'boards_platform_check';
  ALTER TABLE jobs.boards DROP CONSTRAINT boards_platform_check;
  EXECUTE format('ALTER TABLE jobs.boards ADD CONSTRAINT boards_platform_check
    CHECK ((%s) OR platform IN (''oracle'', ''successfactors''))', previous);
  ALTER TABLE jobs.boards ADD COLUMN IF NOT EXISTS detail_waiting text[] NOT NULL DEFAULT '{}';
END $$;
