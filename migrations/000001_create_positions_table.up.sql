-- create position table
CREATE TABLE positions (
    id VARCHAR(255) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    location VARCHAR(255),
    company VARCHAR(255),
    url VARCHAR(255),
    status VARCHAR(20) DEFAULT 'open',
    contact_name VARCHAR(255),
    contact_phone VARCHAR(255),
    contact_email VARCHAR(255),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
