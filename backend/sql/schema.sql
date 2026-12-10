CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(32) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    points INTEGER NOT NULL DEFAULT 500 CHECK (points >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS cards (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    rarity VARCHAR(20) NOT NULL CHECK (rarity IN ('common', 'rare', 'epic', 'legendary')),
    weight INTEGER NOT NULL CHECK (weight > 0), -- Probabilité relative de tirage
    image_url TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_cards (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    PRIMARY KEY (user_id, card_id)
);

-- Quelques cartes de départ pour tester
INSERT INTO cards (name, rarity, weight, image_url) VALUES
    ('Pièce Rouillée', 'common', 60, '/cards/coin.png'),
    ('Dé Pipé', 'rare', 25, '/cards/dice.png'),
    ('Jeton Doré', 'epic', 12, '/cards/token.png'),
    ('Couronne du Hasard', 'legendary', 3, '/cards/crown.png')
ON CONFLICT DO NOTHING;
