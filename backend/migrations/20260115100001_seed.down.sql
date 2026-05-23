DELETE FROM gallery_items WHERE image_path = '/images/gallery/living.webp';
DELETE FROM blog_posts WHERE slug = 'kak-vybrat-potolok';
DELETE FROM products WHERE slug IN ('matovyy-belyy', 'lenta-maskirovochnaya');
DELETE FROM calculator_rules WHERE rule_key = 'defaults';
DELETE FROM admins WHERE email = 'admin@nebesa.ru';
