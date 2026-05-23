CREATE TABLE faq_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    visible BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_faq_items_sort ON faq_items (sort_order, created_at);

INSERT INTO faq_items (question, answer, sort_order, visible) VALUES
(
  'Можно ли купить потолок онлайн?',
  'Натяжные потолки оформляются через заявку на замер. После визита специалиста согласовывается финальная смета и договор.',
  1,
  true
),
(
  'Сколько длится монтаж?',
  'Стандартная комната — 3–6 часов. Сложные многоуровневые проекты — 1–2 дня.',
  2,
  true
),
(
  'Какая гарантия?',
  'На полотно и монтаж — до 10 лет при соблюдении условий эксплуатации.',
  3,
  true
),
(
  'Можно ли заказать только материалы?',
  'Да, расходные материалы доступны в каталоге с доставкой и самовывозом.',
  4,
  true
);
