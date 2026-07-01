CREATE TABLE policies (
      id SERIAL PRIMARY KEY,
      watch_path TEXT NOT NULL,
      extension TEXT NOT NULL,
      action TEXT NOT NULL,
      created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE events (
    id SERIAL PRIMARY KEY,
    hostname TEXT NOT NULL,
    filepath TEXT NOT NULL,
    event_type TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE agents (
    id SERIAL PRIMARY KEY,
    hostname TEXT UNIQUE NOT NULL,
    ip_address TEXT,
    last_seen TIMESTAMP DEFAULT NOW()
);