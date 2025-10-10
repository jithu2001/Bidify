-- Add user_type column to users table
ALTER TABLE users ADD COLUMN user_type VARCHAR(10) DEFAULT 'NORMAL' CHECK (user_type IN ('VIP', 'NORMAL'));

-- Add project_type column to projects table
ALTER TABLE projects ADD COLUMN project_type VARCHAR(10) DEFAULT 'NORMAL' CHECK (project_type IN ('VIP', 'NORMAL'));

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_users_user_type ON users(user_type);
CREATE INDEX IF NOT EXISTS idx_projects_project_type ON projects(project_type);
