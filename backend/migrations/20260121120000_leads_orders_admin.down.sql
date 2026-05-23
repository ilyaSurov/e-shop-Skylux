DROP INDEX IF EXISTS idx_leads_assigned_professional;
ALTER TABLE leads DROP COLUMN IF EXISTS assigned_professional_id;
