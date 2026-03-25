CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE instances (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    domain VARCHAR(255) UNIQUE NOT NULL,
    software VARCHAR(50) DEFAULT 'mangafed',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) NOT NULL,
    instance_id UUID REFERENCES instances(id) ON DELETE CASCADE,
    public_key TEXT,
    private_key TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(username, instance_id)
);

CREATE TABLE mangas (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    author VARCHAR(100),
    cover_ipfs_hash VARCHAR(255),
    uploader_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE chapters (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    manga_id UUID REFERENCES mangas(id) ON DELETE CASCADE,
    chapter_number DECIMAL(6,2) NOT NULL,
    title VARCHAR(255),
    ipfs_directory_hash VARCHAR(255) NOT NULL,
    uploader_id UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE manga_follows (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    manga_id UUID REFERENCES mangas(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, manga_id)
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_chapters_manga_id ON chapters(manga_id);

-- An Homage to /a/: Genesis Series #1
-- We use a custom '4444...' UUID to permanently represent 4chan
INSERT INTO mangas (id, title, author, description) 
VALUES (
    '44444444-4444-4444-4444-444444444444', 
    'Yotsuba to!', 
    'Azuma Kiyohiko', 
    'Hello! This is Koiwai Yotsuba, Yotsuba Koiwai...um, YOTSUBA! Yotsuba moved with Daddy to a new house from our old house waaaaaaay over there! And moving''s fun ''cos people wave! (Ohhhh!!) And Yotsuba met these nice people next door and made friends to play with (one of ''em acted like one of those bad strangers Daddy told Yotsuba not to go with, but it was okay in the end). I hope we get to play a lot. And eat ice cream! And-and-and...oh yeah! You should come play with Yotsuba too! The eternal mascot of /a/.'
) ON CONFLICT (id) DO NOTHING;