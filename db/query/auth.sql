-- One row per login attempt: the stored identity plus the roles read from the
-- database, so a client can never claim a role it was not granted.
-- name: FindUserForLogin :one
SELECT u.id,
       u.school_id,
       u.username,
       u.password_hash,
       u.is_active,
       u.auth_version,
       COALESCE(s.nama, '') AS nama,
       COALESCE(array_agg(r.kode ORDER BY r.id) FILTER (WHERE r.kode IS NOT NULL),
                ARRAY[]::varchar[])::varchar[] AS roles
FROM users u
LEFT JOIN staff s ON s.user_id = u.id
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE u.username = sqlc.arg(username)
GROUP BY u.id, u.school_id, u.username, u.password_hash, u.is_active, u.auth_version, s.nama;

-- name: FindSessionRoles :many
SELECT r.kode
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE u.id = sqlc.arg(user_id)
  AND u.school_id = sqlc.arg(school_id)
  AND u.auth_version = sqlc.arg(auth_version)
  AND u.is_active
  AND NOT EXISTS (
      SELECT 1 FROM revoked_access_tokens t WHERE t.token_id = sqlc.arg(token_id)
  )
ORDER BY r.id;

-- name: RevokeSessionToken :exec
WITH expired AS (
    DELETE FROM revoked_access_tokens WHERE expires_at <= now()
)
INSERT INTO revoked_access_tokens (token_id, expires_at)
SELECT sqlc.arg(token_id)::uuid, sqlc.arg(expires_at)::timestamptz
WHERE sqlc.arg(expires_at)::timestamptz > now()
ON CONFLICT (token_id) DO NOTHING;

-- name: ResetUserPassword :one
UPDATE users u
SET password_hash = sqlc.arg(password_hash)
FROM schools s
WHERE u.school_id = s.id AND s.npsn = sqlc.arg(npsn)
  AND u.username = sqlc.arg(username) AND u.is_active
RETURNING u.id;

-- name: GetDashboardProfile :one
SELECT COALESCE(NULLIF(st.nama,''), u.username)::text AS display_name,
       sc.nama AS school_name,
       COALESCE(ay.nama || ' ' || ay.semester, '')::text AS academic_period,
       sc.time_zone
FROM users u JOIN schools sc ON sc.id = u.school_id
LEFT JOIN staff st ON st.user_id = u.id
LEFT JOIN academic_years ay ON ay.school_id = sc.id AND ay.is_active AND NOT ay.is_demo
WHERE u.id = sqlc.arg(user_id) AND u.school_id = sqlc.arg(school_id) AND u.is_active;
