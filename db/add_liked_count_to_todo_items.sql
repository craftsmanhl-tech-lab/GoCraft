USE todo_db;

-- Run once, after database.sql.
-- liked_count = number of likes of the item (stored copy of user_like_items).
ALTER TABLE `todo_items`
  ADD COLUMN `liked_count` int DEFAULT 0 AFTER `image`;

-- Fill the column for existing likes. updated_at = updated_at keeps the old timestamp.
UPDATE `todo_items` AS t
JOIN (
  SELECT `item_id`, COUNT(*) AS `total`
  FROM `user_like_items`
  GROUP BY `item_id`
) AS l ON l.`item_id` = t.`id`
SET t.`liked_count` = l.`total`,
    t.`updated_at` = t.`updated_at`;
