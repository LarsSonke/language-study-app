-- =============================================================
-- German Learning Platform — MariaDB Schema
-- =============================================================
-- Executed automatically by the MariaDB Docker image on first
-- startup when placed in /docker-entrypoint-initdb.d/
-- =============================================================

SET NAMES utf8mb4;
SET time_zone = '+00:00';

-- ---------------------------------------------------------------
-- Users
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    email         VARCHAR(255)     NOT NULL,
    password_hash VARCHAR(255)     NOT NULL,
    created_at    DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- Vocabulary words
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS words (
    id               BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    user_id          BIGINT UNSIGNED  NOT NULL,
    german_word      VARCHAR(200)     NOT NULL,
    translation      VARCHAR(200)     NOT NULL,
    example_sentence VARCHAR(500)     NOT NULL DEFAULT '',
    difficulty       TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '1=easy 2=medium 3=hard',
    learned          TINYINT(1)       NOT NULL DEFAULT 0,
    created_at       DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_words_user_id (user_id),
    CONSTRAINT chk_difficulty CHECK (difficulty BETWEEN 1 AND 3),
    CONSTRAINT fk_words_user  FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- Spaced repetition reviews
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS reviews (
    word_id         BIGINT UNSIGNED NOT NULL,
    user_id         BIGINT UNSIGNED NOT NULL,
    last_review     DATETIME        NULL,
    next_review     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    correct_streak  INT             NOT NULL DEFAULT 0,
    total_reviews   INT             NOT NULL DEFAULT 0,
    correct_reviews INT             NOT NULL DEFAULT 0,
    PRIMARY KEY (word_id, user_id),
    CONSTRAINT fk_reviews_word FOREIGN KEY (word_id) REFERENCES words (id) ON DELETE CASCADE,
    CONSTRAINT fk_reviews_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- Generated quizzes log (optional history)
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS quizzes (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id    BIGINT UNSIGNED NOT NULL,
    word_id    BIGINT UNSIGNED NOT NULL,
    question   VARCHAR(500)    NOT NULL,
    option_a   VARCHAR(200)    NOT NULL,
    option_b   VARCHAR(200)    NOT NULL,
    option_c   VARCHAR(200)    NOT NULL,
    answer     CHAR(1)         NOT NULL,
    created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_quizzes_user (user_id),
    CONSTRAINT fk_quizzes_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_quizzes_word FOREIGN KEY (word_id) REFERENCES words (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- AI analysis results cache
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS ai_results (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    word_id     BIGINT UNSIGNED NULL,
    input_text  VARCHAR(500)    NOT NULL,
    result_json LONGTEXT        NOT NULL,
    result_type VARCHAR(50)     NOT NULL DEFAULT 'sentence' COMMENT 'sentence|grammar',
    created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_ai_word (word_id),
    CONSTRAINT fk_ai_word FOREIGN KEY (word_id) REFERENCES words (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- Audit Logs — Enterprise compliance & activity tracking
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit_logs (
    id            BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT,
    user_id       BIGINT UNSIGNED  NOT NULL,
    action        VARCHAR(50)      NOT NULL COMMENT 'login|logout|create_word|update_word|delete_word|review_word|generate_quiz|analyze_text',
    resource_type VARCHAR(50)      NOT NULL COMMENT 'user|word|review|quiz|ai_result',
    resource_id   BIGINT UNSIGNED  NULL,
    changes       LONGTEXT         NULL COMMENT 'JSON diff of changes',
    ip_address    VARCHAR(45)      NOT NULL,
    user_agent    VARCHAR(500)     NULL,
    status_code   INT              NOT NULL DEFAULT 200,
    created_at    DATETIME         NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_audit_user (user_id),
    KEY idx_audit_action (action),
    KEY idx_audit_created (created_at),
    CONSTRAINT fk_audit_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- Analytics Snapshots — Daily aggregates for performance
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS analytics_snapshots (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    date                DATE            NOT NULL,
    total_users         INT             NOT NULL DEFAULT 0,
    active_users        INT             NOT NULL DEFAULT 0,
    total_words_added   INT             NOT NULL DEFAULT 0,
    total_reviews       INT             NOT NULL DEFAULT 0,
    avg_success_rate    DECIMAL(5,2)    NOT NULL DEFAULT 0.00,
    total_quizzes       INT             NOT NULL DEFAULT 0,
    total_ai_requests   INT             NOT NULL DEFAULT 0,
    created_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_snapshot_date (date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------------------------------------------------------------
-- Seed: demo user (password: "demo1234" — bcrypt)
-- Replace hash in production!
-- ---------------------------------------------------------------
INSERT IGNORE INTO users (id, email, password_hash) VALUES
(1, 'demo@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy');

-- Seed: a few example words for the demo user
INSERT IGNORE INTO words (id, user_id, german_word, translation, example_sentence, difficulty) VALUES
(1, 1, 'laufen',    'to run',    'Ich laufe jeden Morgen im Park.',       1),
(2, 1, 'lernen',    'to learn',  'Ich lerne jeden Tag neue Wörter.',      1),
(3, 1, 'sprechen',  'to speak',  'Kannst du Deutsch sprechen?',           2),
(4, 1, 'verstehen', 'to understand', 'Ich verstehe diese Regel nicht.',   2),
(5, 1, 'die Schule','school',    'Ich gehe zur Schule.',                  1);

-- Seed: initial review rows
INSERT IGNORE INTO reviews (word_id, user_id) VALUES
(1, 1), (2, 1), (3, 1), (4, 1), (5, 1);
