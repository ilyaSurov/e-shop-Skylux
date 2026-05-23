-- professional demo (password: ChangeMeInProduction!)
INSERT INTO admins (email, password_hash, role, name) VALUES
(
  'pro@nebesa.ru',
  '$2a$10$eaAky1c./.74z2eUT7fA.uPsYpHFwLjbnPl/4KpPJS88s9i6ug3ge',
  'professional',
  'Монтажник Иван'
)
ON CONFLICT (email) DO NOTHING;

INSERT INTO reviews (author_name, city, text, rating, status, target_type, target_slug)
SELECT 'Мария К.', 'Москва', 'Отличный монтаж, всё аккуратно.', 5, 'pending', 'ceiling', 'matovyy-belyy'
WHERE NOT EXISTS (SELECT 1 FROM reviews WHERE author_name = 'Мария К.' AND text LIKE 'Отличный монтаж%');

INSERT INTO reviews (author_name, city, text, rating, status, target_type, target_slug)
SELECT 'Олег П.', 'Химки', 'Долго ждали замер, но результат хороший.', 4, 'pending', 'material', 'lenta-maskirovochnaya'
WHERE NOT EXISTS (SELECT 1 FROM reviews WHERE author_name = 'Олег П.');
