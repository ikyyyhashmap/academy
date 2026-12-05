# API Contract Exit Gate: Breaking Changes and Coverage

A software engineer's exit gate for a release is the API contract diff: does the new OpenAPI document break any existing operation, and does every new operation document a success response? Doing this mechanically in CI — instead of by eye in a review — is what makes a documented API a promise rather than a hope.

## Task

You are given the operation set of the **previous** API version and the **candidate** version. An operation is identified by `(method, path)`; for each operation you get its documented success HTTP status code.

1. **Breaking**: count operations that are removed in the candidate, or whose documented success status changed (e.g. `204 → 200`). Removing an operation or changing its status code is breaking; adding is not.
2. **Undocumented**: count *new* operations (present only in the candidate) whose documented success status is not one of `200`, `201`, `204`.
3. **Added**: number of operations present only in the candidate.
4. **Verdict**: `READY` if `breaking == 0` and `undocumented == 0`, else `HOLD`.

## Input

Line 1: `N_old`, then `N_old` lines `<METHOD> <path> <status>`.
Then `N_new`, then `N_new` lines in the same form.

```text
N_old
<METHOD> <path> <status>
...
N_new
<METHOD> <path> <status>
...
```

Constraints: `1 <= N_old, N_new <= 10^5`; `METHOD` is `GET`, `POST`, `PUT`, `PATCH` or `DELETE`; path is a token without spaces, up to 64 chars, starting with `/`; status is an integer `100..599`. No duplicate `(method, path)` within one version.

## Output

Exactly 4 lines:

```text
BREAKING <int>
UNDOCUMENTED <int>
ADDED <int>
VERDICT READY|HOLD
```

## Sample

Input:
```text
3
GET /users 200
POST /users 201
DELETE /users/{id} 204
4
GET /users 200
POST /users 201
DELETE /users/{id} 200
GET /users/{id} 404
```

Output:
```text
BREAKING 1
UNDOCUMENTED 1
ADDED 1
VERDICT HOLD
```

## Notes

- Key both versions by `(method, path)` in a hash map; this is a set-difference problem, not a text diff. O(N_old + N_new).
- The sample: `DELETE /users/{id}` changed from `204` to `200` (breaking for clients that check for "no content"), and the new `GET /users/{id}` documents only `404` (not a success status) — so it is undocumented.
- A real contract linter (e.g. `oasdiff` or OpenAPI-diff) also flags removed fields and tightened parameter constraints; the exit gate here deliberately models only operation-level changes.
