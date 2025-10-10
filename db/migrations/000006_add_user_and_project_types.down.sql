-- Remove indexes
DROP INDEX IF EXISTS idx_projects_project_type;
DROP INDEX IF EXISTS idx_users_user_type;

-- Remove project_type column from projects table
ALTER TABLE projects DROP COLUMN project_type;

-- Remove user_type column from users table
ALTER TABLE users DROP COLUMN user_type;
