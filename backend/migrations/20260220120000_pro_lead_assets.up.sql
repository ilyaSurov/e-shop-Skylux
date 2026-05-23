CREATE TYPE professional_asset_kind AS ENUM (
    'drawing',
    'estimate',
    'document',
    'photo'
);

CREATE TABLE lead_professional_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    lead_id UUID NOT NULL REFERENCES leads (id) ON DELETE CASCADE,
    professional_id UUID NOT NULL REFERENCES admins (id) ON DELETE CASCADE,
    kind professional_asset_kind NOT NULL DEFAULT 'document',
    title TEXT NOT NULL DEFAULT '',
    file_path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_lpa_lead ON lead_professional_assets (lead_id);

CREATE INDEX idx_lpa_professional ON lead_professional_assets (professional_id);

CREATE INDEX idx_lpa_kind ON lead_professional_assets (kind);

ALTER TABLE leads
ADD COLUMN IF NOT EXISTS visit_scheduled_at TIMESTAMPTZ;

CREATE INDEX idx_leads_visit_scheduled ON leads (visit_scheduled_at)
WHERE
    visit_scheduled_at IS NOT NULL;
