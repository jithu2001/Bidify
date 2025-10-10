-- Remove the added columns

-- Drop indexes first
DROP INDEX IF EXISTS idx_users_deleted_at;
DROP INDEX IF EXISTS idx_projects_deleted_at;
DROP INDEX IF EXISTS idx_bids_deleted_at;

-- Remove columns from tables
ALTER TABLE users DROP COLUMN IF EXISTS updated_at;
ALTER TABLE users DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE projects DROP COLUMN IF EXISTS updated_at;
ALTER TABLE projects DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE bids DROP COLUMN IF EXISTS updated_at;
ALTER TABLE bids DROP COLUMN IF EXISTS deleted_at;
