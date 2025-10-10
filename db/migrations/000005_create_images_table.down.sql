-- Drop project_images table
DROP TABLE IF EXISTS project_images;

-- Add images column back to projects table
ALTER TABLE projects ADD COLUMN images TEXT[];
