USE todo_db;

-- Run once, after database.sql and users.sql.
-- user_id = the user who created the item.
-- NULL is allowed: old items have no owner, and the create item API does not send user_id yet.
ALTER TABLE `todo_items`
  ADD COLUMN `user_id` int DEFAULT NULL AFTER `id`,
  ADD KEY `todo_items_user_id_idx` (`user_id`),
  ADD CONSTRAINT `fk_todo_items_user`
    FOREIGN KEY (`user_id`) REFERENCES `users` (`id`);
