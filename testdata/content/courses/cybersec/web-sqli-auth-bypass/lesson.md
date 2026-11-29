# SQL Injection & Parameterized Remediation

## Learning Objectives
1. Understand why string-concatenated SQL queries allow attackers to alter query logic and bypass authentication.
2. Identify vulnerable query construction patterns in Go (`database/sql`, `pgx`) and PHP (`PDO`).
3. Remediate SQL injection using parameterized queries (prepared statements) and strict input validation.

---

## Core Mechanism
SQL injection occurs when untrusted user input is concatenated directly into a SQL command string rather than being bound as a separate data parameter. The database parser cannot distinguish between developer-intended SQL syntax and user-supplied data, allowing input to alter the query's abstract syntax tree (AST).

### Vulnerable Pattern (String Concatenation)
```go
// VULNERABLE: user input is interpolated into the SQL string
query := fmt.Sprintf("SELECT id, role FROM users WHERE username = '%s' AND password_hash = '%s'", user, hash)
row := db.QueryRow(query)
```

### Remediated Pattern (Parameterized Query)
```go
// SAFE: placeholders ($1, $2) bind parameters separately from SQL structure
row := db.QueryRow(
    "SELECT id, role FROM users WHERE username = $1 AND password_hash = $2",
    user, hash,
)
```

---

## Defense-in-Depth Controls
- **Parameterized Queries / Prepared Statements:** Primary defense. Always use `$1`/`?` placeholders in `pgx`, `database/sql`, and `PDO` (with `PDO::ATTR_EMULATE_PREPARES => false`).
- **Least-Privilege DB Roles:** Application database accounts should only have `SELECT`/`INSERT`/`UPDATE` on required tables—never `SUPERUSER` or `FILE` privileges.
- **WAF Limitations:** Web Application Firewalls provide helpful virtual patching, but encoding tricks, comments, and SQL dialect quirks can bypass signature-based filters. Never rely on a WAF as a substitute for parameterized queries.

---

## Lab Workflow
1. Launch the ephemeral target instance and inspect the `/login` handler source code.
2. Identify the unsafe query construction and verify the resulting authentication flaw in the lab environment.
3. Patch the handler to use prepared statements and confirm the dynamic flag is issued upon passing the verification check.
