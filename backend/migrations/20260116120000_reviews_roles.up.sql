ALTER TYPE user_role ADD VALUE IF NOT EXISTS 'professional';
ALTER TYPE user_role ADD VALUE IF NOT EXISTS 'customer';

CREATE TYPE review_status AS ENUM ('pending', 'approved', 'rejected');

CREATE TABLE reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id UUID REFERENCES admins (id) ON DELETE SET NULL,
    author_name TEXT NOT NULL,
    author_email TEXT,
    city TEXT,
    text TEXT NOT NULL,
    rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
    status review_status NOT NULL DEFAULT 'pending',
    target_type TEXT,
    target_slug TEXT,
    moderator_id UUID REFERENCES admins (id) ON DELETE SET NULL,
    moderated_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_reviews_status ON reviews (status);
CREATE INDEX idx_reviews_created ON reviews (created_at DESC);
