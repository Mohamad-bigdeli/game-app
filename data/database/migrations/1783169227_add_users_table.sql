-- +migrate Up
-- create users table and indexes

CREATE TABLE `users` (
                       `id` INT PRIMARY KEY AUTO_INCREMENT,
                       `name` VARCHAR(191) NOT NULL,
                       `phone_number` VARCHAR(11) NOT NULL UNIQUE,
                       `password` VARCHAR(191) NOT NULL,
                       `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP(),
                       `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP(),
                       `deleted_at` TIMESTAMP DEFAULT NULL
);

CREATE INDEX idx_users_created_at ON users (created_at);
CREATE INDEX idx_users_deleted_at ON users (deleted_at);

-- +migrate Down
-- delete the users table and indexes

DROP TABLE `users`;