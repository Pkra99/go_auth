
CREATE TABLE users (
	ID UUID primary key,
    Name varchar(50) NOT NULL,
    Email varchar(50) NOT NULL unique,
    Password varchar(255) NOT NULL,
    CreatedAt timestamp,
    UpdatedAt timestamp
);

CREATE INDEX idx_email ON users(Email);

CREATE TABLE roles (
	ID UUID primary key,
    Name varchar(50) NOT NULL unique,
    Description text,
    CreatedAt timestamp,
    UpdatedAt timestamp
);

CREATE TABLE sessions (
	ID UUID primary key,
    User_ID UUID NOT NULL REFERENCES users(ID) ON DELETE CASCADE ON UPDATE CASCADE,
    Token varchar(255) NOT NULL,
    CreatedAt timestamp,
    UpdatedAt timestamp
);

CREATE TABLE tokens (
    ID UUID primary key,
    User_ID UUID NOT NULL REFERENCES users(ID) ON DELETE CASCADE ON UPDATE CASCADE,
    Token varchar(255) NOT NULL,
    CreatedAt timestamp,
    UpdatedAt timestamp
);

CREATE TABLE user_roles (
    User_ID UUID NOT NULL REFERENCES users(ID) ON DELETE CASCADE,
    Role_ID UUID NOT NULL REFERENCES roles(ID) ON DELETE CASCADE,
    PRIMARY KEY (User_ID, Role_ID)
);