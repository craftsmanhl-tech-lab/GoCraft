USE todo_db;

-- Table: users
CREATE TABLE IF NOT EXISTS `users` (
  `id` int NOT NULL AUTO_INCREMENT,
  `email` varchar(255) NOT NULL,
  `password` varchar(100) NOT NULL,
  `salt` varchar(50) NOT NULL,
  `last_name` varchar(100) NOT NULL DEFAULT '',
  `first_name` varchar(100) NOT NULL DEFAULT '',
  -- NOT NULL: the register API never sends phone, and Go cannot scan NULL into a string
  `phone` varchar(20) NOT NULL DEFAULT '',
  `role` enum('user','admin','shipper','mod') NOT NULL DEFAULT 'user',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `users_email_uk` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Seed: users (dev only, every password is 123456)
-- `salt` is listed before `password` so MD5 can read it; same hash as common.NewMd5Hash
INSERT IGNORE INTO `users` (`email`, `salt`, `password`, `last_name`, `first_name`, `phone`, `role`) VALUES
('admin@example.com',   'saltAdmin',   MD5(CONCAT('123456', `salt`)), 'Nguyen', 'An',    '0900000001', 'admin'),
('mod@example.com',     'saltMod',     MD5(CONCAT('123456', `salt`)), 'Tran',   'Binh',  '0900000002', 'mod'),
('shipper@example.com', 'saltShipper', MD5(CONCAT('123456', `salt`)), 'Le',     'Chi',   '0900000003', 'shipper'),
('user1@example.com',   'saltUserOne',   MD5(CONCAT('123456', `salt`)), 'Pham',  'Dung',  '0900000004', 'user'),
('user2@example.com',   'saltUserTwo',   MD5(CONCAT('123456', `salt`)), 'Hoang', 'Giang', '0900000005', 'user'),
('user3@example.com',   'saltUserThree', MD5(CONCAT('123456', `salt`)), 'Vo',    'Hanh',  '0900000006', 'user'),
('user4@example.com',   'saltUserFour',  MD5(CONCAT('123456', `salt`)), 'Dang',  'Khoa',  '0900000007', 'user'),
('user5@example.com',   'saltUserFive',  MD5(CONCAT('123456', `salt`)), 'Bui',   'Linh',  '0900000008', 'user'),
('user6@example.com',   'saltUserSix',   MD5(CONCAT('123456', `salt`)), 'Do',    'Minh',  '0900000009', 'user'),
('user7@example.com',   'saltUserSeven', MD5(CONCAT('123456', `salt`)), 'Ngo',   'Nam',   '0900000010', 'user');
