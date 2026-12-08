DROP TRIGGER IF EXISTS invalidate_user_auth_on_role_removal ON user_roles;
DROP FUNCTION IF EXISTS invalidate_user_auth_on_role_removal();
DROP TRIGGER IF EXISTS invalidate_user_auth ON users;
DROP FUNCTION IF EXISTS invalidate_user_auth();
DROP TABLE IF EXISTS revoked_access_tokens;
ALTER TABLE users DROP COLUMN IF EXISTS auth_version;
