CREATE DATABASE IF NOT EXISTS `order`;
CREATE DATABASE IF NOT EXISTS `payment`;
CREATE DATABASE IF NOT EXISTS `shipping`;

USE `order`;

CREATE TABLE IF NOT EXISTS `products` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` timestamp NULL DEFAULT NULL,
    `product_code` varchar(255) NOT NULL UNIQUE,
    `name` varchar(255) NOT NULL,
    `description` text,
    `price` float NOT NULL,
    `stock` int NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    KEY `idx_product_code` (`product_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `products` (`product_code`, `name`, `description`, `price`, `stock`) VALUES
('PROD-001', 'Laptop', 'High-performance laptop', 1200.00, 50),
('PROD-002', 'Mouse', 'Wireless mouse', 25.00, 200),
('PROD-003', 'Keyboard', 'Mechanical keyboard', 100.00, 150),
('PROD-004', 'Monitor', '27-inch 4K monitor', 450.00, 30),
('PROD-005', 'USB-C Cable', 'High-speed USB-C cable', 15.00, 500);
