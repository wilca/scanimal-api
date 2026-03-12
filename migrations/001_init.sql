-- Scanimal Database Migration — Run once on fresh database
-- mysql -u root -p scanimal < migrations/001_init.sql

CREATE DATABASE IF NOT EXISTS scanimal CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE scanimal;

CREATE TABLE IF NOT EXISTS categories (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name        VARCHAR(100) NOT NULL UNIQUE,
  is_active   TINYINT(1)  NOT NULL DEFAULT 1,
  created_at  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  DATETIME    NULL
);

CREATE TABLE IF NOT EXISTS animals (
  id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name            VARCHAR(150) NOT NULL,
  category_id     BIGINT UNSIGNED NOT NULL,
  breed           VARCHAR(100) NOT NULL,
  age             TINYINT UNSIGNED NULL,
  weight          DECIMAL(5,2) NULL,
  height          DECIMAL(5,2) NULL,
  width           DECIMAL(5,2) NULL,
  length          DECIMAL(5,2) NULL,
  description     TEXT NULL,
  photo_url       VARCHAR(500) NULL,
  phone           VARCHAR(20) NULL,
  email           VARCHAR(150) NULL,
  address         VARCHAR(250) NULL,
  address_extra   VARCHAR(250) NULL,
  is_active       TINYINT(1)  NOT NULL DEFAULT 1,
  created_at      DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at      DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at      DATETIME    NULL,
  CONSTRAINT fk_animal_category FOREIGN KEY (category_id) REFERENCES categories(id)
);

CREATE TABLE IF NOT EXISTS animal_vaccines (
  id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  animal_id  BIGINT UNSIGNED NOT NULL,
  name       VARCHAR(150) NOT NULL,
  date       DATE NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_vaccine_animal FOREIGN KEY (animal_id) REFERENCES animals(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS controls (
  id               BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  animal_id        BIGINT UNSIGNED NOT NULL,
  reason           VARCHAR(250) NOT NULL,
  medication       VARCHAR(250) NOT NULL,
  description      TEXT NOT NULL,
  is_active        TINYINT(1)  NOT NULL DEFAULT 1,
  created_at       DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at       DATETIME    NULL,
  CONSTRAINT fk_control_animal FOREIGN KEY (animal_id) REFERENCES animals(id)
);

CREATE TABLE IF NOT EXISTS roles (
  id         TINYINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  name       ENUM('usuario','animalista','administrador') NOT NULL UNIQUE,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT IGNORE INTO roles (name) VALUES ('usuario'), ('animalista'), ('administrador');

CREATE TABLE IF NOT EXISTS users (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  names          VARCHAR(150) NOT NULL,
  sex            ENUM('M','F','otro') NULL,
  phone          VARCHAR(20) NOT NULL,
  email          VARCHAR(150) NOT NULL UNIQUE,
  age            TINYINT UNSIGNED NULL,
  identification VARCHAR(50) NULL,
  photo_url      VARCHAR(500) NULL,
  role_id        TINYINT UNSIGNED NOT NULL,
  password_hash  VARCHAR(255) NOT NULL,
  birthdate      DATE NULL,
  is_active      TINYINT(1)  NOT NULL DEFAULT 1,
  created_at     DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at     DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at     DATETIME    NULL,
  CONSTRAINT fk_user_role FOREIGN KEY (role_id) REFERENCES roles(id)
);

CREATE TABLE IF NOT EXISTS adoption_requests (
  id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  request_number    VARCHAR(20) NOT NULL UNIQUE,
  requester_name    VARCHAR(150) NOT NULL,
  animal_id         BIGINT UNSIGNED NOT NULL,
  phone             VARCHAR(20) NOT NULL,
  email             VARCHAR(150) NOT NULL,
  description       TEXT NULL,
  address           VARCHAR(250) NOT NULL,
  status            ENUM('pendiente','aprobada','rechazada') NOT NULL DEFAULT 'pendiente',
  is_active         TINYINT(1)  NOT NULL DEFAULT 1,
  created_at        DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at        DATETIME    NULL,
  CONSTRAINT fk_adoption_animal FOREIGN KEY (animal_id) REFERENCES animals(id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_animals_category  ON animals(category_id);
CREATE INDEX IF NOT EXISTS idx_animals_name      ON animals(name);
CREATE INDEX IF NOT EXISTS idx_animals_deleted   ON animals(deleted_at);
CREATE INDEX IF NOT EXISTS idx_animals_created   ON animals(created_at);
CREATE INDEX IF NOT EXISTS idx_controls_animal   ON controls(animal_id);
CREATE INDEX IF NOT EXISTS idx_controls_created  ON controls(created_at);
CREATE INDEX IF NOT EXISTS idx_users_email       ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_role        ON users(role_id);
CREATE INDEX IF NOT EXISTS idx_adoptions_animal  ON adoption_requests(animal_id);
CREATE INDEX IF NOT EXISTS idx_adoptions_number  ON adoption_requests(request_number);
CREATE INDEX IF NOT EXISTS idx_adoptions_created ON adoption_requests(created_at);

-- Seed: default categories
INSERT IGNORE INTO categories (name) VALUES ('Perro'), ('Gato'), ('Ave'), ('Reptil'), ('Roedor'), ('Otro');

-- Seed: demo admin user (password: admin1234)
INSERT IGNORE INTO users (names, phone, email, role_id, password_hash, is_active)
VALUES ('Administrador Scanimal', '0000000000', 'admin@scanimal.org', 3,
        '$2a$10$.rxIBgaiwgfDWIqVQpOGG.jCQNaNnPjo4GjyJgNO.v6Wz/mIoY5LG', 1);

-- Demo user (password: demo1234)
INSERT IGNORE INTO users (names, phone, email, role_id, password_hash, is_active)
VALUES ('Usuario Demo', '0000000001', 'demo@scanimal.org', 1,
        '$2a$10$L.IWzyTe03HTZFhOvg5Jv.TIbMQM.0luPR9Vg7hLDVmnT6Bdt5Jcu', 1);
