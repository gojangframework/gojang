CREATE TABLE "admin_settings" (
    "id" uuid NOT NULL,
    "key" character varying NOT NULL,
    "value" text NOT NULL,
    PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "admin_settings_key_key" ON "admin_settings" ("key");

CREATE TABLE "users" (
    "id" uuid NOT NULL,
    "email" character varying NOT NULL,
    "password_hash" character varying NOT NULL,
    "is_active" boolean NOT NULL DEFAULT true,
    "is_staff" boolean NOT NULL DEFAULT false,
    "is_superuser" boolean NOT NULL DEFAULT false,
    "is_email_verified" boolean NOT NULL DEFAULT false,
    "email_verification_token" character varying NULL,
    "email_verification_expiry" timestamptz NULL,
    "password_reset_token" character varying NULL,
    "password_reset_expiry" timestamptz NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "last_login" timestamptz NULL,
    PRIMARY KEY ("id")
);
CREATE UNIQUE INDEX "users_email_key" ON "users" ("email");
CREATE INDEX "user_email" ON "users" ("email");
CREATE UNIQUE INDEX "user_email_verification_token" ON "users" ("email_verification_token");
CREATE UNIQUE INDEX "user_password_reset_token" ON "users" ("password_reset_token");

CREATE TABLE "posts" (
    "id" uuid NOT NULL,
    "subject" character varying NOT NULL,
    "body" text NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "user_posts" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "posts_users_posts" FOREIGN KEY ("user_posts") REFERENCES "users" ("id") ON DELETE NO ACTION
);
CREATE INDEX "post_created_at" ON "posts" ("created_at");
