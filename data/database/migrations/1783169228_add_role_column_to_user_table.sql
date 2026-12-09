-- +migrate Up
-- add role column to user table
-- MYSQL 8.0 set the role value to `user` for all old users;
-- Don't change the order for enum values
-- TODO: find the better solution instead of keeping the order!!!

ALTER TABLE `users` ADD COLUMN `role` ENUM('user', 'admin') NOT NULL;

-- +migrate Down
-- delete the role field from user table

ALTER TABLE users DROP COLUMN `role`;