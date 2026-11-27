-- name: UpsertRoadmap :exec
INSERT INTO roadmaps (slug, title, track, description, spec_json, commit_sha, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, NOW())
ON CONFLICT (slug) DO UPDATE SET
    title = EXCLUDED.title,
    track = EXCLUDED.track,
    description = EXCLUDED.description,
    spec_json = EXCLUDED.spec_json,
    commit_sha = EXCLUDED.commit_sha,
    updated_at = NOW();

-- name: ListRoadmaps :many
SELECT slug, title, track, description, spec_json, commit_sha, updated_at
FROM roadmaps
ORDER BY title ASC;

-- name: GetRoadmap :one
SELECT slug, title, track, description, spec_json, commit_sha, updated_at
FROM roadmaps
WHERE slug = $1
LIMIT 1;

-- name: UpsertUnit :exec
INSERT INTO units (slug, title, source, course_name, mode, category, difficulty, points, tags, markdown, spec_json, commit_sha, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW())
ON CONFLICT (slug) DO UPDATE SET
    title = EXCLUDED.title,
    source = EXCLUDED.source,
    course_name = EXCLUDED.course_name,
    mode = EXCLUDED.mode,
    category = EXCLUDED.category,
    difficulty = EXCLUDED.difficulty,
    points = EXCLUDED.points,
    tags = EXCLUDED.tags,
    markdown = EXCLUDED.markdown,
    spec_json = EXCLUDED.spec_json,
    commit_sha = EXCLUDED.commit_sha,
    updated_at = NOW();

-- name: ListUnits :many
SELECT slug, title, source, course_name, mode, category, difficulty, points, tags, markdown, spec_json, commit_sha, updated_at
FROM units
ORDER BY title ASC;

-- name: GetUnit :one
SELECT slug, title, source, course_name, mode, category, difficulty, points, tags, markdown, spec_json, commit_sha, updated_at
FROM units
WHERE slug = $1
LIMIT 1;

-- name: UpsertExam :exec
INSERT INTO exams (id, title, description, duration_minutes, pin_commit_sha, instructions_markdown, tasks_json, commit_sha, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    duration_minutes = EXCLUDED.duration_minutes,
    pin_commit_sha = EXCLUDED.pin_commit_sha,
    instructions_markdown = EXCLUDED.instructions_markdown,
    tasks_json = EXCLUDED.tasks_json,
    commit_sha = EXCLUDED.commit_sha,
    updated_at = NOW();

-- name: ListExams :many
SELECT id, title, description, duration_minutes, pin_commit_sha, instructions_markdown, tasks_json, commit_sha, updated_at
FROM exams
ORDER BY title ASC;

-- name: GetExam :one
SELECT id, title, description, duration_minutes, pin_commit_sha, instructions_markdown, tasks_json, commit_sha, updated_at
FROM exams
WHERE id = $1
LIMIT 1;

-- name: UpsertBlogPost :exec
INSERT INTO blog_posts (slug, title, kind, author, published_at, read_minutes, tags, linked_unit_slug, summary, markdown, commit_sha, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
ON CONFLICT (slug) DO UPDATE SET
    title = EXCLUDED.title,
    kind = EXCLUDED.kind,
    author = EXCLUDED.author,
    published_at = EXCLUDED.published_at,
    read_minutes = EXCLUDED.read_minutes,
    tags = EXCLUDED.tags,
    linked_unit_slug = EXCLUDED.linked_unit_slug,
    summary = EXCLUDED.summary,
    markdown = EXCLUDED.markdown,
    commit_sha = EXCLUDED.commit_sha,
    updated_at = NOW();

-- name: ListBlogPosts :many
SELECT slug, title, kind, author, published_at, read_minutes, tags, linked_unit_slug, summary, markdown, commit_sha, updated_at
FROM blog_posts
ORDER BY published_at DESC;

-- name: GetBlogPost :one
SELECT slug, title, kind, author, published_at, read_minutes, tags, linked_unit_slug, summary, markdown, commit_sha, updated_at
FROM blog_posts
WHERE slug = $1
LIMIT 1;

-- name: InsertSyncRun :exec
INSERT INTO sync_runs (commit_sha, trigger_source, status, summary)
VALUES ($1, $2, $3, $4);

-- name: ListSyncRuns :many
SELECT id, commit_sha, trigger_source, status, summary, created_at
FROM sync_runs
ORDER BY created_at DESC
LIMIT 20;
