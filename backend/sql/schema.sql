CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(32) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    points INTEGER NOT NULL DEFAULT 500 CHECK (points >= 0),
    last_daily_claim DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS cards (
    id SERIAL PRIMARY KEY,
    name VARCHAR(64) UNIQUE NOT NULL,
    rarity VARCHAR(20) NOT NULL CHECK (rarity IN ('common', 'uncommon', 'rare', 'epic', 'legendary')),
    category VARCHAR(20) NOT NULL CHECK (category IN ('constellation', 'moon', 'planet', 'star')),
    weight INTEGER NOT NULL CHECK (weight > 0), -- probabilité relative DANS un pack
    image_url TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_cards (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id INTEGER NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    PRIMARY KEY (user_id, card_id)
);

-- Étoiles (légendaires)
INSERT INTO cards (name, rarity, category, weight, image_url) VALUES
    ('Le Soleil', 'legendary', 'star', 2, '/cards/placeholder.svg'),
    ('Phoenix A', 'legendary', 'star', 2, '/cards/placeholder.svg')
ON CONFLICT DO NOTHING;

-- Planètes (épiques)
INSERT INTO cards (name, rarity, category, weight, image_url)
SELECT n, 'epic', 'planet', 3, '/cards/placeholder.svg'
FROM unnest(ARRAY['Mercure','Vénus','Terre','Mars','Jupiter','Saturne','Uranus','Neptune']) AS n
ON CONFLICT DO NOTHING;

-- Lunes (rares)
INSERT INTO cards (name, rarity, category, weight, image_url)
SELECT n, 'rare', 'moon', 4, '/cards/placeholder.svg'
FROM unnest(ARRAY['La Lune','Phobos','Déimos','Ganymède','Io','Europe','Callisto','Titan',
                  'Encelade','Mimas','Japet','Phœbé','Titania','Miranda','Triton']) AS n
ON CONFLICT DO NOTHING;

-- Constellations célèbres (peu communes) : 12 du zodiaque + 8 emblématiques
INSERT INTO cards (name, rarity, category, weight, image_url)
SELECT n, 'uncommon', 'constellation', 4, '/cards/placeholder.svg'
FROM unnest(ARRAY['Bélier','Taureau','Gémeaux','Cancer','Lion','Vierge','Balance','Scorpion',
                  'Sagittaire','Capricorne','Verseau','Poissons','Orion','Grande Ourse','Petite Ourse',
                  'Cassiopée','Croix du Sud','Cygne','Pégase','Lyre']) AS n
ON CONFLICT DO NOTHING;

-- Les 68 autres constellations (communes)
INSERT INTO cards (name, rarity, category, weight, image_url)
SELECT n, 'common', 'constellation', 10, '/cards/placeholder.svg'
FROM unnest(ARRAY['Andromède','Machine pneumatique','Oiseau de paradis','Aigle','Autel','Cocher','Bouvier',
  'Burin','Girafe','Chiens de chasse','Grand Chien','Petit Chien','Carène','Centaure','Céphée','Baleine',
  'Caméléon','Compas','Colombe','Chevelure de Bérénice','Couronne australe','Couronne boréale','Corbeau',
  'Coupe','Dauphin','Dorade','Dragon','Petit Cheval','Éridan','Fourneau','Grue','Hercule','Horloge','Hydre',
  'Hydre mâle','Indien','Lézard','Petit Lion','Lièvre','Loup','Lynx','Table','Microscope','Licorne','Mouche',
  'Règle','Octant','Ophiuchus','Paon','Persée','Phénix','Peintre','Poisson austral','Poupe','Boussole',
  'Réticule','Flèche','Sculpteur','Écu de Sobieski','Serpent','Sextant','Télescope','Triangle',
  'Triangle austral','Toucan','Voiles','Poisson volant','Renard']) AS n
ON CONFLICT DO NOTHING;

-- Push Your Luck
CREATE TABLE IF NOT EXISTS pyl_games (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, -- une seule partie active par joueur
    bet INTEGER NOT NULL CHECK (bet > 0),
    step INTEGER NOT NULL DEFAULT 0 CHECK (step >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);