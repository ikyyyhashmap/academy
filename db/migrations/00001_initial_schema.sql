-- +goose Up
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    handle TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('student', 'instructor', 'admin')),
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_user_id ON sessions(user_id);

CREATE TABLE sync_runs (
    id BIGSERIAL PRIMARY KEY,
    commit_sha TEXT NOT NULL,
    trigger_source TEXT NOT NULL CHECK (trigger_source IN ('webhook', 'cli')),
    status TEXT NOT NULL CHECK (status IN ('ok', 'error')),
    summary TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE roadmaps (
    slug TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    track TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    spec_json JSONB NOT NULL,
    commit_sha TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE courses (
    slug TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    track TEXT NOT NULL DEFAULT '',
    difficulty TEXT NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    summary TEXT NOT NULL DEFAULT '',
    modules_json JSONB NOT NULL,
    commit_sha TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE units (
    slug TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    source TEXT NOT NULL CHECK (source IN ('course', 'practice')),
    course_name TEXT NOT NULL DEFAULT '',
    mode TEXT NOT NULL CHECK (mode IN ('code', 'ctf', 'network')),
    category TEXT NOT NULL,
    difficulty TEXT NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    points INTEGER NOT NULL DEFAULT 100,
    tags TEXT[] NOT NULL DEFAULT '{}',
    markdown TEXT NOT NULL,
    spec_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    commit_sha TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE blog_posts (
    slug TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('article', 'guide', 'writeup')),
    author TEXT NOT NULL,
    published_at TEXT NOT NULL,
    read_minutes INTEGER NOT NULL DEFAULT 4,
    tags TEXT[] NOT NULL DEFAULT '{}',
    linked_unit_slug TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    markdown TEXT NOT NULL,
    commit_sha TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE exams (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    duration_minutes INTEGER NOT NULL,
    pin_commit_sha BOOLEAN NOT NULL DEFAULT TRUE,
    instructions_markdown TEXT NOT NULL,
    tasks_json JSONB NOT NULL,
    commit_sha TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE exam_attempts (
    id TEXT PRIMARY KEY,
    exam_id TEXT NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pinned_commit_sha TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ,
    score INTEGER,
    report_draft TEXT NOT NULL DEFAULT '',
    UNIQUE (exam_id, user_id)
);

CREATE TABLE roadmap_progress (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    roadmap_slug TEXT NOT NULL REFERENCES roadmaps(slug) ON DELETE CASCADE,
    node_id TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('available', 'in_progress', 'done', 'skipped')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, roadmap_slug, node_id)
);

CREATE TABLE submissions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    unit_slug TEXT NOT NULL REFERENCES units(slug) ON DELETE CASCADE,
    language TEXT NOT NULL,
    code TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'completed')),
    verdict TEXT NOT NULL DEFAULT '',
    runtime_ms INTEGER NOT NULL DEFAULT 0,
    memory_mb DOUBLE PRECISION NOT NULL DEFAULT 0,
    passed_tests INTEGER NOT NULL DEFAULT 0,
    total_tests INTEGER NOT NULL DEFAULT 0,
    stdout TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX idx_submissions_queued ON submissions(created_at) WHERE status = 'queued';

CREATE TABLE user_unit_solves (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    unit_slug TEXT NOT NULL REFERENCES units(slug) ON DELETE CASCADE,
    points_earned INTEGER NOT NULL,
    detail TEXT NOT NULL DEFAULT '',
    solved_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, unit_slug)
);

CREATE TABLE lab_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    unit_slug TEXT NOT NULL REFERENCES units(slug) ON DELETE CASCADE,
    worker_node TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('booting', 'running', 'stopped')),
    target_ip TEXT NOT NULL DEFAULT '',
    ttl_expires_at TIMESTAMPTZ NOT NULL,
    state_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE classrooms (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    term TEXT NOT NULL,
    invite_code TEXT NOT NULL UNIQUE,
    instructor_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE classroom_members (
    classroom_id TEXT NOT NULL REFERENCES classrooms(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (classroom_id, user_id)
);

CREATE TABLE classroom_assignments (
    id TEXT PRIMARY KEY,
    classroom_id TEXT NOT NULL REFERENCES classrooms(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    target_type TEXT NOT NULL CHECK (target_type IN ('unit', 'exam')),
    target_slug TEXT NOT NULL,
    due_date TEXT NOT NULL,
    max_points INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS classroom_assignments;
DROP TABLE IF EXISTS classroom_members;
DROP TABLE IF EXISTS classrooms;
DROP TABLE IF EXISTS lab_sessions;
DROP TABLE IF EXISTS user_unit_solves;
DROP TABLE IF EXISTS submissions;
DROP TABLE IF EXISTS roadmap_progress;
DROP TABLE IF EXISTS exam_attempts;
DROP TABLE IF EXISTS exams;
DROP TABLE IF EXISTS blog_posts;
DROP TABLE IF EXISTS units;
DROP TABLE IF EXISTS courses;
DROP TABLE IF EXISTS roadmaps;
DROP TABLE IF EXISTS sync_runs;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
