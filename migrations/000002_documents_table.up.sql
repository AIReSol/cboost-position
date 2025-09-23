CREATE TABLE documents (
    id VARCHAR(255) PRIMARY KEY,
    position_id VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    path VARCHAR(255) NOT NULL,
    url VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (position_id) REFERENCES positions(id)
);
