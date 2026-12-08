ALTER TABLE users ADD COLUMN auth_version BIGINT NOT NULL DEFAULT 1;

CREATE TABLE revoked_access_tokens (
    token_id UUID PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX idx_revoked_access_tokens_expiry ON revoked_access_tokens (expires_at);

CREATE FUNCTION invalidate_user_auth() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF ROW(OLD.password_hash, OLD.school_id, OLD.is_active)
       IS DISTINCT FROM ROW(NEW.password_hash, NEW.school_id, NEW.is_active) THEN
        NEW.auth_version := OLD.auth_version + 1;
    END IF;
    RETURN NEW;
END
$$;

CREATE TRIGGER invalidate_user_auth
    BEFORE UPDATE OF password_hash, school_id, is_active ON users
    FOR EACH ROW EXECUTE FUNCTION invalidate_user_auth();

CREATE FUNCTION invalidate_user_auth_on_role_removal() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        UPDATE users SET auth_version = auth_version + 1 WHERE id = OLD.user_id;
    ELSIF ROW(OLD.user_id, OLD.role_id) IS DISTINCT FROM ROW(NEW.user_id, NEW.role_id) THEN
        UPDATE users SET auth_version = auth_version + 1 WHERE id = OLD.user_id;
    END IF;
    RETURN NULL;
END
$$;

CREATE TRIGGER invalidate_user_auth_on_role_removal
    AFTER DELETE OR UPDATE OF user_id, role_id ON user_roles
    FOR EACH ROW EXECUTE FUNCTION invalidate_user_auth_on_role_removal();
