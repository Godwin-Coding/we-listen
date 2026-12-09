-- initialise the tables
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(30) NOT NULL UNIQUE,
    password_hash VARCHAR(60) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    is_admin BOOLEAN DEFAULT NOT NULL false
);

CREATE TABLE IF NOT EXISTS topics (
    id SERIAL PRIMARY KEY,
    title VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS listens(
    id SERIAL PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    body TEXT NOT NULL,
    user_id INT NOT NULL REFERENCES users(id),
    topic_id INT NOT NULL REFERENCES topics(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT NULL
);

CREATE TABLE IF NOT EXISTS judgements(
    id SERIAL PRIMARY KEY,
    body TEXT NOT NULL,
    user_id INT NOT NULL REFERENCES users(id),
    listen_id INT NOT NULL REFERENCES listens(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

-- make certain column an index so that a look up can be fast (SQL can search columns which are indices much faster than normal entries)
-- idx_<table>_<column> is the convention
CREATE INDEX IF NOT EXISTS idx_listens_user_id ON listens(user_id);
CREATE INDEX IF NOT EXISTS idx_listens_topic_id ON listens(topic_id);
CREATE INDEX IF NOT EXISTS idx_judgements_user_id ON judgements(user_id);
CREATE INDEX IF NOT EXISTS idx_judgements_listen_id ON judgements(listen_id);


-- insert the default topics
INSERT INTO topics (title) VALUES 
    ('Tech'), ('Games'), ('Lifestyle'), ('Music'), ('Movies'), ('Transport'), ('Culture/Arts'), ('World'), ('Education') 
ON CONFLICT (title) DO NOTHING;
