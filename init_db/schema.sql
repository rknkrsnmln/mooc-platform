-- Users Table
CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       name VARCHAR(255) NOT NULL,
                       occupation VARCHAR(255),
                       email VARCHAR(255) UNIQUE NOT NULL,
                       avatar_file_name VARCHAR(255),
                       password_hash VARCHAR(255) NOT NULL,
                       role VARCHAR(50) DEFAULT 'user',
                       token VARCHAR(255),
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Classes Table
CREATE TABLE classes (
                         id SERIAL PRIMARY KEY,
                         user_id INT REFERENCES users(id) ON DELETE CASCADE,
                         name VARCHAR(255) NOT NULL,
                         description TEXT,
                         price INT DEFAULT 0,
                         tag TEXT,
                         slug VARCHAR(255) UNIQUE,
                         student_count INT DEFAULT 0,
                         created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                         updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Class Images Table
CREATE TABLE class_images (
                              id SERIAL PRIMARY KEY,
                              class_id INT REFERENCES classes(id) ON DELETE CASCADE,
                              file_name VARCHAR(255) NOT NULL,
                              is_primary BOOLEAN DEFAULT FALSE,
                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                              updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Transactions Table
CREATE TABLE transactions (
                              id SERIAL PRIMARY KEY,
                              class_id INT REFERENCES classes(id),
                              user_id INT REFERENCES users(id),
                              amount INT NOT NULL,
                              status VARCHAR(50),
                              code VARCHAR(100) UNIQUE,
                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                              updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);