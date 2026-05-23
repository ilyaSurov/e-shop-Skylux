-- Назначение заявки на специалиста (professional)
ALTER TABLE leads
    ADD COLUMN IF NOT EXISTS assigned_professional_id UUID REFERENCES admins (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_leads_assigned_professional ON leads (assigned_professional_id);
