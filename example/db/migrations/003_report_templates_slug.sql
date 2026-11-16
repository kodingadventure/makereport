ALTER TABLE report_templates ADD COLUMN slug TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_report_templates_slug
    ON report_templates (slug)
    WHERE slug != '';
