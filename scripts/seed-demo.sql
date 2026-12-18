-- Local demo data only. Run after migrations in an empty database named ssubench_demo.
BEGIN;
DO $$
BEGIN
    IF current_database() <> 'ssubench_demo' THEN
        RAISE EXCEPTION 'Demo seed requires the ssubench_demo database';
    END IF;
    IF EXISTS (SELECT 1 FROM users) OR EXISTS (SELECT 1 FROM tasks) THEN
        RAISE EXCEPTION 'Demo seed requires an empty ssubench_demo database';
    END IF;
END $$;

INSERT INTO users (id, email, display_name, password_hash, role, balance, reserved_balance) VALUES
('00000000-0000-4000-8000-000000000101', 'demo.customer@ssubench.local', 'Марина Ким', '$2a$10$lWx6d8rxOAaaO9AABN5k/ek5OHreo0ofHx1mCXuDjeqi4NlcLVgzy', 'customer', 850, 550),
('00000000-0000-4000-8000-000000000102', 'demo.executor@ssubench.local', 'Алексей Смирнов', '$2a$10$lWx6d8rxOAaaO9AABN5k/ek5OHreo0ofHx1mCXuDjeqi4NlcLVgzy', 'executor', 1150, 0),
('00000000-0000-4000-8000-000000000103', 'demo.applicant@ssubench.local', 'Дарья Волкова', '$2a$10$lWx6d8rxOAaaO9AABN5k/ek5OHreo0ofHx1mCXuDjeqi4NlcLVgzy', 'executor', 1000, 0);

INSERT INTO tasks (id, customer_id, executor_id, title, description, reward, status, submission_note, submission_url, reward_reserved, created_at, updated_at) VALUES
('00000000-0000-4000-8000-000000000201', '00000000-0000-4000-8000-000000000101', NULL, 'Подготовить афишу студенческого события', 'Нужна аккуратная афиша для студенческого события: дата, место, программа и версия для публикации в социальных сетях.', 200, 'draft', '', '', FALSE, NOW() - INTERVAL '5 days', NOW() - INTERVAL '5 days'),
('00000000-0000-4000-8000-000000000202', '00000000-0000-4000-8000-000000000101', NULL, 'Оформить презентацию проекта', 'Оформить презентацию из 12 слайдов: единый стиль, читабельные диаграммы и финальный PDF. Исходные материалы предоставлю.', 200, 'published', '', '', FALSE, NOW() - INTERVAL '4 days', NOW() - INTERVAL '4 days'),
('00000000-0000-4000-8000-000000000203', '00000000-0000-4000-8000-000000000101', '00000000-0000-4000-8000-000000000102', 'Сверстать страницу мероприятия', 'Создать адаптивную страницу мероприятия с программой, местом проведения и формой заявки. Нужен аккуратный макет для телефона.', 250, 'in_progress', '', '', TRUE, NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days'),
('00000000-0000-4000-8000-000000000204', '00000000-0000-4000-8000-000000000101', '00000000-0000-4000-8000-000000000102', 'Проверить текст сайта', 'Проверить тексты пяти страниц: исправить опечатки, заголовки и неясные формулировки. Вернуть список предложений.', 300, 'awaiting_confirmation', 'Проверил пять страниц, исправил опечатки и составил список предложений по заголовкам.', 'https://example.com/demo-result', TRUE, NOW() - INTERVAL '2 days', NOW() - INTERVAL '1 day'),
('00000000-0000-4000-8000-000000000205', '00000000-0000-4000-8000-000000000101', '00000000-0000-4000-8000-000000000102', 'Собрать таблицу участников', 'Собрать и структурировать таблицу участников по категориям, проверить дубли и подготовить итоговую выгрузку.', 150, 'paid', 'Таблица собрана, дубли удалены, итоговая выгрузка подготовлена.', '', FALSE, NOW() - INTERVAL '7 days', NOW() - INTERVAL '1 day');

INSERT INTO bids (id, task_id, executor_id, comment, status, created_at, updated_at) VALUES
('00000000-0000-4000-8000-000000000301', '00000000-0000-4000-8000-000000000202', '00000000-0000-4000-8000-000000000103', 'Соберу единый шаблон и оформлю диаграммы.', 'pending', NOW() - INTERVAL '3 days', NOW() - INTERVAL '3 days'),
('00000000-0000-4000-8000-000000000302', '00000000-0000-4000-8000-000000000203', '00000000-0000-4000-8000-000000000102', 'Сделаю адаптивную верстку и проверю на телефоне.', 'accepted', NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days'),
('00000000-0000-4000-8000-000000000303', '00000000-0000-4000-8000-000000000204', '00000000-0000-4000-8000-000000000102', 'Проверю тексты и дам конкретные правки.', 'accepted', NOW() - INTERVAL '2 days', NOW() - INTERVAL '1 day'),
('00000000-0000-4000-8000-000000000304', '00000000-0000-4000-8000-000000000205', '00000000-0000-4000-8000-000000000102', 'Проверю структуру и удалю повторы.', 'accepted', NOW() - INTERVAL '7 days', NOW() - INTERVAL '1 day');

INSERT INTO payments (id, task_id, from_user_id, to_user_id, amount, created_at) VALUES
('00000000-0000-4000-8000-000000000401', '00000000-0000-4000-8000-000000000205', '00000000-0000-4000-8000-000000000101', '00000000-0000-4000-8000-000000000102', 150, NOW() - INTERVAL '1 day');
COMMIT;
