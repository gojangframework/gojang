CREATE TABLE `permissions` (`id` uuid NOT NULL, `key` text NOT NULL, `is_active` bool NOT NULL DEFAULT (true), PRIMARY KEY (`id`));
CREATE UNIQUE INDEX `permissions_key_key` ON `permissions` (`key`);
CREATE TABLE `roles` (`id` uuid NOT NULL, `name` text NOT NULL, `slug` text NOT NULL, `description` text NOT NULL DEFAULT (''), `is_system` bool NOT NULL DEFAULT (false), `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, PRIMARY KEY (`id`));
CREATE UNIQUE INDEX `roles_slug_key` ON `roles` (`slug`);
CREATE TABLE `role_permissions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `permission_id` uuid NOT NULL, `role_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `role_permissions_permissions_grants` FOREIGN KEY (`permission_id`) REFERENCES `permissions` (`id`) ON DELETE NO ACTION, CONSTRAINT `role_permissions_roles_grants` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE NO ACTION);
CREATE UNIQUE INDEX `rolepermission_role_id_permission_id` ON `role_permissions` (`role_id`, `permission_id`);
CREATE TABLE `user_roles` (`id` uuid NOT NULL, `assigned_by` uuid NULL, `assigned_at` datetime NOT NULL, `expires_at` datetime NULL, `role_id` uuid NOT NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_roles_roles_assignments` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE NO ACTION, CONSTRAINT `user_roles_users_role_assignments` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE NO ACTION);
CREATE UNIQUE INDEX `userrole_user_id_role_id` ON `user_roles` (`user_id`, `role_id`);
