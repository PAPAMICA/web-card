-- +goose Up
INSERT INTO plans (id, name, max_cards) VALUES
    ('starter', 'Starter', 5),
    ('business', 'Business', 50),
    ('enterprise', 'Entreprise', 500)
ON CONFLICT (id) DO NOTHING;

UPDATE plans SET max_cards = 25 WHERE id = 'free';

-- +goose Down
DELETE FROM plans WHERE id IN ('starter', 'business', 'enterprise');
UPDATE plans SET max_cards = 100 WHERE id = 'free';