-- Default admin: admin@nebesa.ru / ChangeMeInProduction!
INSERT INTO admins (email, password_hash, role, name) VALUES
(
  'admin@nebesa.ru',
  '$2a$10$eaAky1c./.74z2eUT7fA.uPsYpHFwLjbnPl/4KpPJS88s9i6ug3ge',
  'superadmin',
  'Administrator'
)
ON CONFLICT (email) DO NOTHING;

INSERT INTO calculator_rules (rule_key, rule_value) VALUES (
  'defaults',
  '{
    "basePricePerM2": 450,
    "typeCoefficients": {
      "matte": 1, "glossy": 1.15, "satin": 1.1,
      "floating": 1.35, "multilevel": 1.5, "photoprint": 1.4
    },
    "complexityCoefficients": {
      "simple": 1, "medium": 1.15, "complex": 1.3
    },
    "spotlightPrice": 350,
    "chandelierPrice": 500,
    "pipeBypassPrice": 400,
    "extraCornerPrice": 150,
    "freeCorners": 4,
    "minArea": 1,
    "roundTo": 10
  }'::jsonb
)
ON CONFLICT (rule_key) DO NOTHING;

INSERT INTO products (kind, slug, title, sku, category, payload, visible, sort_order) VALUES
(
  'ceiling',
  'matovyy-belyy',
  'Матовый белый потолок',
  NULL,
  NULL,
  '{
    "type": "matte",
    "description": "Классическое матовое полотно без бликов.",
    "material": "ПВХ-плёнка",
    "installInfo": "Монтаж за 1 день",
    "colors": ["Белый", "Молочный"],
    "pricePerM2Min": 420,
    "pricePerM2Max": 520,
    "complexity": "simple",
    "popular": true,
    "isNew": false,
    "imagePath": "/images/ceilings/matte-white.webp",
    "galleryPaths": [],
    "specs": {"Толщина": "0.18 мм"}
  }'::jsonb,
  true,
  1
),
(
  'material',
  'lenta-maskirovochnaya',
  'Лента маскирующая',
  'MSK-001',
  'Крепёж и ленты',
  '{
    "description": "Лента для маскировки зазора.",
    "price": 180,
    "inStock": true,
    "stockCount": 120,
    "packOptions": [{"label": "1 рулон","multiplier": 1}],
    "imagePath": "/images/materials/tape.webp",
    "specs": {"Длина": "25 м"}
  }'::jsonb,
  true,
  10
)
ON CONFLICT (kind, slug) DO NOTHING;

INSERT INTO blog_posts (slug, title, excerpt, content, image_path, published_at, visible) VALUES
(
  'kak-vybrat-potolok',
  'Как выбрать натяжной потолок',
  'Сравниваем типы полотен.',
  '<p>Матовый, глянец и сатин — простое сравнение.</p>',
  '/images/blog/choose.webp',
  CURRENT_DATE - 14,
  true
)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO gallery_items (title, room_type, ceiling_type, image_path, sort_order, visible) VALUES
('Гостиная глянец', 'Гостиная', 'glossy', '/images/gallery/living.webp', 1, true);
