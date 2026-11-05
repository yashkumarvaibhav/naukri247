-- CI only: synthetic rows in app (V001-V003), applied as naukri247_api. No real person's data.
-- Values exercise COPY escaping: newlines, tabs, backslashes, quotes, non-ASCII and a ~200 KB line.
\set ON_ERROR_STOP on
BEGIN;
INSERT INTO app.users (email, email_verified_at, username, created_at, last_login_at, full_name, password_hash)
SELECT 'ci-user-' || g || '@example.invalid', now(), 'ci_user_' || g, now(), now(),
       CASE WHEN g = 1 THEN E'Line\nbreak\tTab \\ back "quote" ☃ naukri247-ci-plaintext-marker' ELSE 'CI User ' || g END,
       'fake-hash-' || g
FROM generate_series(1, 25) g;
INSERT INTO app.profiles (user_id, version, document, updated_at)
SELECT id, 1, jsonb_build_object(
         'headline', E'multi\nline "quoted" \\ text\r\nend',
         'marker', 'naukri247-ci-plaintext-marker',
         'big', repeat('x', CASE WHEN username = 'ci_user_1' THEN 200000 ELSE 10 END)),
       now()
FROM app.users WHERE username IN ('ci_user_1','ci_user_2','ci_user_3','ci_user_4','ci_user_5',
                                  'ci_user_6','ci_user_7','ci_user_8','ci_user_9','ci_user_10');
INSERT INTO app.sessions (token_hash, id, user_id, created_at, last_seen_at, expires_at)
SELECT 'ci-token-' || g, gen_random_uuid(), u.id, now(), now(), now() + interval '1 day'
FROM generate_series(1, 40) g JOIN app.users u ON u.username = 'ci_user_' || (1 + g % 25);
INSERT INTO app.security_log (user_id, event, created_at)
SELECT u.id, E'ci-event\twith tab ' || g, now()
FROM generate_series(1, 7) g JOIN app.users u ON u.username = 'ci_user_' || g;
INSERT INTO app.recovery_codes (user_id, code_hash)
SELECT u.id, 'ci-code-' || g FROM generate_series(1, 3) g JOIN app.users u ON u.username = 'ci_user_1';
COMMIT;
