CREATE TABLE IF NOT EXISTS armaments (
                                         id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
                                         spaceship_id BIGINT UNSIGNED NOT NULL,
                                         title        VARCHAR(255) NOT NULL,
    qty          INT UNSIGNED NOT NULL DEFAULT 0,

    CONSTRAINT fk_armaments_spaceship
    FOREIGN KEY (spaceship_id) REFERENCES spaceships(id)
    ON DELETE CASCADE,

    INDEX idx_armaments_spaceship_id (spaceship_id)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;