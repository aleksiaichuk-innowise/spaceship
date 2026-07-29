CREATE TABLE IF NOT EXISTS spaceships (
                                          id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                                          name       VARCHAR(255) NOT NULL,
    class      VARCHAR(255) NOT NULL,
    crew       INT UNSIGNED NOT NULL DEFAULT 0,
    image      VARCHAR(2048) NULL,
    value      DECIMAL(12,2) NOT NULL DEFAULT 0,
    status     ENUM('operational', 'damaged', 'destroyed', 'under_repair') NOT NULL DEFAULT 'operational',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    INDEX idx_spaceships_name (name),
    INDEX idx_spaceships_class (class),
    INDEX idx_spaceships_status (status)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;