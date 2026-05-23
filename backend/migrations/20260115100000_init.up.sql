-- Roles for admins (spec: admin, manager, superadmin)
CREATE TYPE user_role AS ENUM ('admin', 'manager', 'superadmin');

CREATE TABLE admins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role user_role NOT NULL DEFAULT 'manager',
    name TEXT DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_admins_email ON admins (email);

CREATE TABLE calculator_rules (
    id SERIAL PRIMARY KEY,
    rule_key TEXT NOT NULL UNIQUE,
    rule_value JSONB NOT NULL
);

CREATE TYPE lead_status AS ENUM ('new', 'contacted', 'scheduled', 'done', 'cancelled');

CREATE TABLE leads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status lead_status NOT NULL DEFAULT 'new',
    lead_type TEXT NOT NULL,
    name TEXT,
    phone TEXT NOT NULL,
    email TEXT,
    city TEXT,
    address TEXT,
    comment TEXT,
    preferred_time TEXT,
    urgent BOOLEAN DEFAULT false,
    consent BOOLEAN NOT NULL DEFAULT false,
    utm JSONB,
    ceiling_slug TEXT,
    calc_snapshot JSONB,
    calculator_result_id UUID,
    attachment_paths TEXT[],
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_leads_status ON leads (status);
CREATE INDEX idx_leads_created ON leads (created_at DESC);

CREATE TABLE lead_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lead_id UUID NOT NULL REFERENCES leads (id) ON DELETE CASCADE,
    author_admin_id UUID REFERENCES admins (id) ON DELETE SET NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE calculator_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    input_json JSONB NOT NULL,
    result_json JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TYPE product_kind AS ENUM ('ceiling', 'material');

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kind product_kind NOT NULL,
    slug TEXT NOT NULL,
    sku TEXT,
    category TEXT,
    title TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}',
    visible BOOLEAN NOT NULL DEFAULT true,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (kind, slug)
);

CREATE INDEX idx_products_kind_visible ON products (kind, visible);
CREATE INDEX idx_products_category ON products (category) WHERE kind = 'material';

CREATE TABLE blog_posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    excerpt TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    image_path TEXT NOT NULL DEFAULT '',
    meta_title TEXT,
    meta_description TEXT,
    published_at DATE,
    visible BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE gallery_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    room_type TEXT NOT NULL DEFAULT '',
    ceiling_type TEXT NOT NULL DEFAULT 'matte',
    image_path TEXT NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    visible BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TYPE order_status AS ENUM ('new', 'confirmed', 'shipped', 'completed', 'cancelled');

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number TEXT NOT NULL UNIQUE,
    status order_status NOT NULL DEFAULT 'new',
    customer_name TEXT NOT NULL,
    customer_phone TEXT NOT NULL,
    customer_email TEXT NOT NULL,
    delivery TEXT NOT NULL,
    address TEXT,
    payment TEXT NOT NULL,
    comment TEXT,
    consent BOOLEAN NOT NULL DEFAULT false,
    total_amount NUMERIC(12, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_status ON orders (status);

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id UUID REFERENCES products (id) ON DELETE SET NULL,
    slug TEXT NOT NULL,
    title TEXT NOT NULL,
    sku TEXT NOT NULL DEFAULT '',
    price NUMERIC(12, 2) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    UNIQUE (order_id, slug)
);

CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value JSONB NOT NULL
);

CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    admin_id UUID REFERENCES admins (id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id TEXT NOT NULL DEFAULT '',
    meta JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
