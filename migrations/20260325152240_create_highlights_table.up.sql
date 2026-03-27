CREATE TABLE IF NOT EXISTS highlights (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  source_type VARCHAR(50) NOT NULL,
  source_id BIGINT UNSIGNED NULL,
  source_key VARCHAR(500) NOT NULL DEFAULT '',
  admin_id BIGINT UNSIGNED NOT NULL,
  color VARCHAR(20) NOT NULL,
  text TEXT NOT NULL,
  note TEXT,
  serialized_range TEXT NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL,
  updated_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  INDEX idx_source (source_type, source_id, source_key(191)),
  INDEX idx_admin (admin_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
