 -- =============================================================================
-- FIXED SCHEMA - Reference file
-- =============================================================================

CREATE TABLE users (
    ID UUID PRIMARY KEY,
    Name VARCHAR(50) NOT NULL,
    Email VARCHAR(50) NOT NULL UNIQUE,
    Password VARCHAR(255) NOT NULL,
    CreatedAt TIMESTAMP DEFAULT NOW(),
    UpdatedAt TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(Email);

CREATE TABLE roles (
    ID UUID PRIMARY KEY,
    Name VARCHAR(50) NOT NULL UNIQUE,
    Description TEXT,
    CreatedAt TIMESTAMP DEFAULT NOW(),
    UpdatedAt TIMESTAMP DEFAULT NOW()
);

CREATE TABLE sessions (
    ID UUID PRIMARY KEY,
    User_ID UUID NOT NULL REFERENCES users(ID) ON DELETE CASCADE,
    Token VARCHAR(255) NOT NULL,
    CreatedAt TIMESTAMP DEFAULT NOW(),
    UpdatedAt TIMESTAMP DEFAULT NOW()
);

CREATE TABLE tokens (
    ID UUID PRIMARY KEY,
    User_ID UUID NOT NULL REFERENCES users(ID) ON DELETE CASCADE,
    Token VARCHAR(255) NOT NULL,
    ExpiresAt TIMESTAMP NOT NULL,
    Revoked BOOLEAN DEFAULT FALSE,
    CreatedAt TIMESTAMP DEFAULT NOW(),
    UpdatedAt TIMESTAMP DEFAULT NOW()
);

CREATE TABLE user_roles (
    User_ID UUID NOT NULL REFERENCES users(ID) ON DELETE CASCADE,
    Role_ID UUID NOT NULL REFERENCES roles(ID) ON DELETE CASCADE,
    PRIMARY KEY (User_ID, Role_ID)
);
