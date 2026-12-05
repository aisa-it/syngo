DROP TABLE admin_tasks;
DROP TABLE ratelimit_override;
DROP TABLE user_threepids;
ALTER TABLE users DROP COLUMN erased;
ALTER TABLE users DROP COLUMN user_type;
ALTER TABLE users DROP COLUMN shadow_banned;
