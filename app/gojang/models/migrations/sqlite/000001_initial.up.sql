CREATE TABLE `admin_settings` (
    `id` uuid NOT NULL,
    `key` text NOT NULL,
    `value` text NOT NULL,
    PRIMARY KEY (`id`)
);
CREATE UNIQUE INDEX `admin_settings_key_key` ON `admin_settings` (`key`);

CREATE TABLE `users` (
    `id` uuid NOT NULL,
    `email` text NOT NULL,
    `password_hash` text NOT NULL,
    `is_active` bool NOT NULL DEFAULT (true),
    `is_staff` bool NOT NULL DEFAULT (false),
    `is_superuser` bool NOT NULL DEFAULT (false),
    `is_email_verified` bool NOT NULL DEFAULT (false),
    `email_verification_token` text NULL,
    `email_verification_expiry` datetime NULL,
    `password_reset_token` text NULL,
    `password_reset_expiry` datetime NULL,
    `created_at` datetime NOT NULL,
    `updated_at` datetime NOT NULL,
    `last_login` datetime NULL,
    PRIMARY KEY (`id`)
);
CREATE UNIQUE INDEX `users_email_key` ON `users` (`email`);
CREATE INDEX `user_email` ON `users` (`email`);
CREATE UNIQUE INDEX `user_email_verification_token` ON `users` (`email_verification_token`);
CREATE UNIQUE INDEX `user_password_reset_token` ON `users` (`password_reset_token`);

CREATE TABLE `posts` (
    `id` uuid NOT NULL,
    `subject` text NOT NULL,
    `body` text NOT NULL,
    `created_at` datetime NOT NULL,
    `updated_at` datetime NOT NULL,
    `user_posts` uuid NOT NULL,
    PRIMARY KEY (`id`),
    CONSTRAINT `posts_users_posts` FOREIGN KEY (`user_posts`) REFERENCES `users` (`id`) ON DELETE NO ACTION
);
CREATE INDEX `post_created_at` ON `posts` (`created_at`);
