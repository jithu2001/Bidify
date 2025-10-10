-- Remove images column from projects table
ALTER TABLE projects DROP COLUMN IF EXISTS images;

-- Create project_images table
CREATE TABLE IF NOT EXISTS project_images (
    image_id BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL,
    image_url TEXT NOT NULL,
    image_alt_text VARCHAR(255),
    display_order INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT fk_project_images_project FOREIGN KEY (project_id) REFERENCES projects(project_id) ON DELETE CASCADE
);

-- Create indexes for project_images table
CREATE INDEX IF NOT EXISTS idx_project_images_project_id ON project_images(project_id);
CREATE INDEX IF NOT EXISTS idx_project_images_display_order ON project_images(project_id, display_order);
CREATE INDEX IF NOT EXISTS idx_project_images_deleted_at ON project_images(deleted_at);
