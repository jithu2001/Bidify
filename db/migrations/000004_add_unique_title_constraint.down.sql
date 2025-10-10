-- Remove unique constraint from project titles
ALTER TABLE projects DROP CONSTRAINT IF EXISTS unique_project_title;
