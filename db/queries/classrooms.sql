-- name: CreateClassroom :one
INSERT INTO classrooms (id, name, term, invite_code, instructor_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, term, invite_code, instructor_id, created_at;

-- name: GetClassroomByInviteCode :one
SELECT id, name, term, invite_code, instructor_id, created_at
FROM classrooms
WHERE UPPER(invite_code) = UPPER($1)
LIMIT 1;

-- name: GetClassroomByID :one
SELECT id, name, term, invite_code, instructor_id, created_at
FROM classrooms
WHERE id = $1
LIMIT 1;

-- name: ListClassroomsForStudent :many
SELECT c.id, c.name, c.term, c.invite_code, c.instructor_id, c.created_at
FROM classrooms c
JOIN classroom_members cm ON cm.classroom_id = c.id
WHERE cm.user_id = $1
ORDER BY c.created_at DESC;

-- name: ListClassroomsForInstructor :many
SELECT id, name, term, invite_code, instructor_id, created_at
FROM classrooms
WHERE instructor_id = $1
ORDER BY created_at DESC;

-- name: ListAllClassrooms :many
SELECT id, name, term, invite_code, instructor_id, created_at
FROM classrooms
ORDER BY created_at DESC;

-- name: AddClassroomMember :exec
INSERT INTO classroom_members (classroom_id, user_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: ListClassroomMembers :many
SELECT u.id, u.handle, u.display_name, cm.joined_at
FROM classroom_members cm
JOIN users u ON u.id = cm.user_id
WHERE cm.classroom_id = $1
ORDER BY u.display_name ASC;

-- name: CreateAssignment :one
INSERT INTO classroom_assignments (id, classroom_id, title, target_type, target_slug, due_date, max_points)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, classroom_id, title, target_type, target_slug, due_date, max_points;

-- name: ListClassroomAssignments :many
SELECT id, classroom_id, title, target_type, target_slug, due_date, max_points
FROM classroom_assignments
WHERE classroom_id = $1
ORDER BY due_date ASC;

-- name: ListClassroomGradebook :many
SELECT
    cm.user_id AS student_id,
    ca.id AS assignment_id,
    COALESCE(s.points_earned, 0) AS score,
    s.detail,
    s.solved_at
FROM classroom_members cm
CROSS JOIN classroom_assignments ca
LEFT JOIN user_unit_solves s
    ON s.user_id = cm.user_id AND ca.target_type = 'unit' AND s.unit_slug = ca.target_slug
WHERE cm.classroom_id = $1 AND ca.classroom_id = $1;
