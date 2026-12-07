-- Create database
CREATE DATABASE IF NOT EXISTS todo_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_0900_ai_ci;

USE todo_db;

-- Drop old tables (child first)
DROP TABLE IF EXISTS `user_like_items`;
DROP TABLE IF EXISTS `todo_items`;

-- Table: todo_items
CREATE TABLE `todo_items` (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` varchar(150) DEFAULT NULL,
  `description` text,
  `image` json DEFAULT NULL,
  `status` enum('Doing','Done','Deleted') DEFAULT 'Doing',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `todo_items_status_idx` (`status`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Table: user_like_items
CREATE TABLE `user_like_items` (
  `user_id` int NOT NULL,
  `item_id` int NOT NULL,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`, `item_id`),
  KEY `user_like_items_item_idx` (`item_id`),
  CONSTRAINT `fk_user_like_items_item`
    FOREIGN KEY (`item_id`) REFERENCES `todo_items` (`id`)
    ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Seed: todo_items
INSERT INTO `todo_items` (`id`, `title`, `description`, `image`, `status`, `created_at`, `updated_at`) VALUES
(1, 'Learn Golang',        'Finish the basic Golang course',          JSON_OBJECT('url', 'https://example.com/img/golang.png', 'width', 800, 'height', 600),  'Doing',   '2023-01-05 09:00:00', '2023-01-05 09:00:00'),
(2, 'Setup MySQL Docker',  'Run MySQL 8.0.31 container on port 3309', JSON_OBJECT('url', 'https://example.com/img/mysql.png', 'width', 800, 'height', 600),   'Done',    '2023-01-05 10:30:00', '2023-01-06 08:15:00'),
(3, 'Design database',     'Design tables for todo app',              JSON_OBJECT('url', 'https://example.com/img/db.png', 'width', 1024, 'height', 768),     'Doing',   '2023-01-05 14:20:00', '2023-01-05 14:20:00'),
(4, 'Build REST API',      'Create CRUD endpoints for todo items',    NULL,                                                                                   'Doing',   '2023-01-06 08:00:00', '2023-01-06 08:00:00'),
(5, 'Write unit tests',    'Cover service and repository layers',     NULL,                                                                                   'Done',    '2023-01-06 09:45:00', '2023-01-06 11:00:00'),
(6, 'Old task',            'This task was removed',                   NULL,                                                                                   'Deleted', '2023-01-04 16:00:00', '2023-01-06 12:00:00');

-- Seed: user_like_items
INSERT INTO `user_like_items` (`user_id`, `item_id`, `created_at`) VALUES
(1, 1, '2023-01-06 13:43:08'),
(1, 2, '2023-01-06 13:43:11'),
(1, 3, '2023-01-06 13:43:34'),
(1, 4, '2023-01-06 13:44:11'),
(2, 1, '2023-01-06 13:43:47'),
(2, 2, '2023-01-06 13:44:28'),
(2, 3, '2023-01-06 13:43:47');

-- Make sure next id continues after seed data
ALTER TABLE `todo_items` AUTO_INCREMENT = 10;