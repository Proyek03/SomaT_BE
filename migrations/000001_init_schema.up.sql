CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(100) COLLATE utf8mb4_unicode_ci NOT NULL,
  `email` VARCHAR(150) COLLATE utf8mb4_unicode_ci NOT NULL,
  `password` VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `prediction_history` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `image_path` VARCHAR(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `branch` VARCHAR(20) COLLATE utf8mb4_unicode_ci NOT NULL,
  `overall_status` VARCHAR(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `final_diagnosis` VARCHAR(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `num_regions` INT UNSIGNED DEFAULT 0,
  `accepted_count` INT UNSIGNED DEFAULT 0,
  `review_count` INT UNSIGNED DEFAULT 0,
  `inference_time` DECIMAL(6,3) DEFAULT 0.000,
  `full_result` JSON NOT NULL,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_created` (`user_id`, `created_at` DESC),
  CONSTRAINT `fk_prediction_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
