-- name: CreateSubmission :one
INSERT INTO submissions (id, user_id, unit_slug, language, code, status)
VALUES ($1, $2, $3, $4, $5, 'queued')
RETURNING id, user_id, unit_slug, language, status, created_at;

-- name: ListSubmissionsByUserAndUnit :many
SELECT id, user_id, unit_slug, language, status, verdict, runtime_ms, memory_mb, passed_tests, total_tests, stdout, created_at, completed_at
FROM submissions
WHERE user_id = $1 AND unit_slug = $2
ORDER BY created_at DESC
LIMIT 25;

-- name: ClaimNextGradingJob :one
UPDATE submissions
SET status = 'running'
WHERE id = (
    SELECT id FROM submissions
    WHERE status = 'queued'
    ORDER BY created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING id, user_id, unit_slug, language, code;

-- name: CompleteSubmission :exec
UPDATE submissions
SET status = 'completed',
    verdict = $2,
    runtime_ms = $3,
    memory_mb = $4,
    passed_tests = $5,
    total_tests = $6,
    stdout = $7,
    completed_at = NOW()
WHERE id = $1;

-- name: UpsertUserUnitSolve :exec
INSERT INTO user_unit_solves (user_id, unit_slug, points_earned, detail, solved_at)
VALUES ($1, $2, $3, $4, NOW())
ON CONFLICT (user_id, unit_slug) DO UPDATE SET
    points_earned = GREATEST(user_unit_solves.points_earned, EXCLUDED.points_earned),
    detail = EXCLUDED.detail,
    solved_at = NOW();

-- name: ListUserSolves :many
SELECT unit_slug, points_earned, detail, solved_at
FROM user_unit_solves
WHERE user_id = $1;

-- name: StartExamAttempt :one
INSERT INTO exam_attempts (id, exam_id, user_id, pinned_commit_sha)
VALUES ($1, $2, $3, $4)
ON CONFLICT (exam_id, user_id) DO UPDATE SET
    exam_id = EXCLUDED.exam_id
RETURNING id, exam_id, user_id, pinned_commit_sha, started_at, submitted_at, score, report_draft;

-- name: GetActiveExamAttempt :one
SELECT id, exam_id, user_id, pinned_commit_sha, started_at, submitted_at, score, report_draft
FROM exam_attempts
WHERE exam_id = $1 AND user_id = $2
LIMIT 1;

-- name: SubmitExamAttempt :exec
UPDATE exam_attempts
SET submitted_at = NOW(),
    score = $3
WHERE exam_id = $1 AND user_id = $2 AND submitted_at IS NULL;

-- name: UpdateExamAttemptReport :exec
UPDATE exam_attempts
SET report_draft = $3
WHERE exam_id = $1 AND user_id = $2 AND submitted_at IS NULL;

-- name: ListLeaderboard :many
SELECT u.id, u.handle, u.display_name,
       COUNT(s.unit_slug)::int AS solved_count,
       COALESCE(SUM(s.points_earned), 0)::int AS points,
       MAX(s.solved_at) AS last_solve
FROM users u
LEFT JOIN user_unit_solves s ON s.user_id = u.id
WHERE u.role = 'student'
GROUP BY u.id, u.handle, u.display_name
ORDER BY points DESC, solved_count DESC, u.handle ASC
LIMIT 50;
