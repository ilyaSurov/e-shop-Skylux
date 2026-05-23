DROP INDEX IF EXISTS idx_leads_visit_scheduled;

ALTER TABLE leads DROP COLUMN IF EXISTS visit_scheduled_at;

DROP TABLE IF EXISTS lead_professional_assets;

DROP TYPE IF EXISTS professional_asset_kind;
