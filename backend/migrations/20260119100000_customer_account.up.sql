-- Привязка заказов и заявок к покупателю (admins.role = customer)
ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS customer_id UUID REFERENCES admins (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON orders (customer_id);

ALTER TABLE leads
    ADD COLUMN IF NOT EXISTS customer_id UUID REFERENCES admins (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_leads_customer_id ON leads (customer_id);

-- Серверная корзина авторизованного покупателя
CREATE TABLE IF NOT EXISTS customer_cart_items (
    customer_id UUID NOT NULL REFERENCES admins (id) ON DELETE CASCADE,
    product_id UUID REFERENCES products (id) ON DELETE SET NULL,
    slug TEXT NOT NULL,
    title TEXT NOT NULL,
    sku TEXT NOT NULL DEFAULT '',
    price NUMERIC(12, 2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1 CHECK (quantity > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (customer_id, slug)
);
