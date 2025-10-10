-- Add unique constraint to project titles
ALTER TABLE projects ADD CONSTRAINT unique_project_title UNIQUE (title);
