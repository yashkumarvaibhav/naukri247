-- V001__init_app_schema.sql
-- Application schema for users, auth, sessions, profiles, and resume uploads.

CREATE SCHEMA IF NOT EXISTS app;

-- 1. Users
CREATE TABLE IF NOT EXISTS app.users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    email_verified_at TIMESTAMPTZ,
    username TEXT UNIQUE,
    password_hash TEXT,
    google_sub TEXT UNIQUE,
    totp_secret_enc BYTEA,
    totp_enabled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login_at TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'active'
);

CREATE INDEX IF NOT EXISTS idx_users_email ON app.users (email);
CREATE INDEX IF NOT EXISTS idx_users_username ON app.users (username);
CREATE INDEX IF NOT EXISTS idx_users_google_sub ON app.users (google_sub);

-- 2. Sessions (AU-7: 30-day sliding expiry, Secure HttpOnly SameSite=Lax cookie)
CREATE TABLE IF NOT EXISTS app.sessions (
    id TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_active_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    step_up_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON app.sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON app.sessions (expires_at);

-- 3. Email Codes (AU-6: 6 digits, 10 min expiry, 5 tries, 1 active per purpose)
CREATE TABLE IF NOT EXISTS app.email_codes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT NOT NULL,
    code_hash TEXT NOT NULL,
    purpose TEXT NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 5,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    used_at TIMESTAMPTZ,
    ip_address TEXT
);

CREATE INDEX IF NOT EXISTS idx_email_codes_email_purpose ON app.email_codes (email, purpose);
CREATE INDEX IF NOT EXISTS idx_email_codes_created_at ON app.email_codes (created_at);

-- 4. Recovery Codes (AU-4: 10 one-time recovery codes for 2FA, stored hashed)
CREATE TABLE IF NOT EXISTS app.recovery_codes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    code_hash TEXT NOT NULL,
    used_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_recovery_codes_user_id ON app.recovery_codes (user_id);

-- 5. Security Log (Audit trail of security events, SE-4: no passwords/tokens logged)
CREATE TABLE IF NOT EXISTS app.security_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT REFERENCES app.users(id) ON DELETE SET NULL,
    event_type TEXT NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    detail TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_security_log_user_id ON app.security_log (user_id);
CREATE INDEX IF NOT EXISTS idx_security_log_created_at ON app.security_log (created_at);

-- 6. Profile Basics (PR-1)
CREATE TABLE IF NOT EXISTS app.profiles (
    user_id BIGINT PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    full_name TEXT NOT NULL,
    headline TEXT,
    current_city TEXT,
    contact_email TEXT,
    phone TEXT,
    github_url TEXT,
    linkedin_url TEXT,
    portfolio_url TEXT,
    leetcode_url TEXT,
    codeforces_url TEXT,
    other_url TEXT,
    summary TEXT,
    years_of_experience NUMERIC(4, 1),
    yoe_override BOOLEAN NOT NULL DEFAULT false,
    notice_period_days INT,
    earliest_joining_date DATE,
    graduation_date DATE,
    is_complete BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 7. Profile Education (PR-1)
CREATE TABLE IF NOT EXISTS app.profile_education (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    institute TEXT NOT NULL,
    degree TEXT NOT NULL,
    branch TEXT,
    start_date DATE,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT false,
    cgpa_or_percent TEXT,
    coursework TEXT[],
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_profile_education_user_id ON app.profile_education (user_id);

-- 8. Profile Experience (PR-1, PR-2: full-time computed vs internships)
CREATE TABLE IF NOT EXISTS app.profile_experience (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    company TEXT NOT NULL,
    role TEXT NOT NULL,
    job_type TEXT NOT NULL, -- full-time, internship, contract, freelance
    start_date DATE,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT false,
    location TEXT,
    work_mode TEXT, -- onsite, hybrid, remote
    tech_used TEXT[],
    bullet_points TEXT[],
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_profile_experience_user_id ON app.profile_experience (user_id);

-- 9. Profile Projects (PR-1)
CREATE TABLE IF NOT EXISTS app.profile_projects (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    one_liner TEXT,
    tech_stack TEXT[],
    role TEXT,
    is_solo BOOLEAN NOT NULL DEFAULT false,
    dates TEXT,
    links TEXT[],
    bullet_points TEXT[],
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_profile_projects_user_id ON app.profile_projects (user_id);

-- 10. Profile Skills (PR-1: exhaustive, grouped with level & years)
CREATE TABLE IF NOT EXISTS app.profile_skills (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    skill_name TEXT NOT NULL,
    category TEXT NOT NULL, -- language, framework, database, cloud_devops, ml_ai, tool, concept
    level TEXT, -- beginner, intermediate, advanced
    years NUMERIC(3, 1)
);

CREATE INDEX IF NOT EXISTS idx_profile_skills_user_id ON app.profile_skills (user_id);
CREATE INDEX IF NOT EXISTS idx_profile_skills_skill_name ON app.profile_skills (skill_name);

-- 11. Profile Achievements & Awards (PR-1)
CREATE TABLE IF NOT EXISTS app.profile_achievements (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT,
    date DATE,
    url TEXT,
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_profile_achievements_user_id ON app.profile_achievements (user_id);

-- 12. Profile Certifications (PR-1)
CREATE TABLE IF NOT EXISTS app.profile_certifications (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    issuer TEXT,
    issue_date DATE,
    url TEXT,
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_profile_certifications_user_id ON app.profile_certifications (user_id);

-- 13. Profile Publications (PR-1)
CREATE TABLE IF NOT EXISTS app.profile_publications (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    publisher TEXT,
    publish_date DATE,
    url TEXT,
    sort_order INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_profile_publications_user_id ON app.profile_publications (user_id);

-- 14. Profile Work Preferences (PR-1: target roles from taxonomy sub-domains, etc.)
CREATE TABLE IF NOT EXISTS app.profile_preferences (
    user_id BIGINT PRIMARY KEY REFERENCES app.users(id) ON DELETE CASCADE,
    target_roles TEXT[],
    job_types TEXT[],
    work_modes TEXT[],
    preferred_locations TEXT[],
    open_to_relocate BOOLEAN NOT NULL DEFAULT false,
    min_salary_lakhs NUMERIC(5, 2),
    min_stipend_thousands NUMERIC(5, 2),
    company_types TEXT[]
);

-- 15. Resume Uploads (PR-3)
CREATE TABLE IF NOT EXISTS app.resume_uploads (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app.users(id) ON DELETE CASCADE,
    filename TEXT NOT NULL,
    file_size INT NOT NULL,
    content_type TEXT NOT NULL,
    parse_status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_resume_uploads_user_id ON app.resume_uploads (user_id);
