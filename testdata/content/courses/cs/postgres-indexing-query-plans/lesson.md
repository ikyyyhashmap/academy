# PostgreSQL Indexing & Query Plan Optimization

## Overview
Slow SQL queries are rarely fixed by hardware alone. In PostgreSQL, understanding how the query planner chooses between `Seq Scan`, `Index Scan`, `Index Only Scan`, and `Bitmap Heap Scan`—and how composite B-tree column order, partial indexes, and `GIN` indexes work—is the foundation of database performance engineering.

## Learning Objectives
- Read `EXPLAIN (ANALYZE, BUFFERS)` output: actual time, rows vs. planner estimates, and shared buffer hits/reads.
- Design composite B-tree indexes using the **Equality → Sort → Range** rule.
- Use partial indexes (`WHERE ...`) and covering indexes (`INCLUDE (...)`) to enable `Index Only Scan`.
- Diagnose why an existing index is ignored (type mismatches, non-sargable predicates, stale `ANALYZE` statistics).

## Lab Scenario
A reporting query against an `audit_events` table (2M+ rows) is taking several seconds and performing a full `Seq Scan`. You have read/write access to the database instance. Your goal is to:
1. Inspect the slow query with `EXPLAIN (ANALYZE, BUFFERS)`.
2. Identify why the existing index is not used.
3. Create an optimal composite/partial index, verify `Index Only Scan` (or `Index Scan`) with a dramatic drop in `Buffers: shared read`, and retrieve the verification flag.

## Key Commands & Concepts

### 1. Reading `EXPLAIN (ANALYZE, BUFFERS)`
```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, actor_id, created_at
FROM audit_events
WHERE tenant_id = 42
  AND status = 'failed'
ORDER BY created_at DESC
LIMIT 50;
```
Key things to check:
- **Rows Removed by Filter**: High numbers indicate an index is missing or too broad.
- **actual rows vs. rows=**: Large discrepancies (>10x) mean table statistics are stale; run `ANALYZE audit_events;`.
- **Buffers: shared hit / read**: Measures actual I/O work.

### 2. Composite Index Column Order
For `WHERE tenant_id = 42 AND status = 'failed' ORDER BY created_at DESC`:
```sql
CREATE INDEX CONCURRENTLY idx_audit_tenant_status_created
ON audit_events (tenant_id, status, created_at DESC);
```
- Equality columns (`tenant_id`, `status`) come first.
- Sort/Range column (`created_at DESC`) comes last so PostgreSQL can satisfy `ORDER BY ... LIMIT 50` without an extra `Sort` node.

### 3. Avoiding Non-Sargable Predicates
```sql
-- BAD: prevents B-tree index usage
WHERE date_trunc('day', created_at) = '2026-11-01'

-- GOOD: sargable range predicate
WHERE created_at >= '2026-11-01 00:00:00+00'
  AND created_at <  '2026-11-02 00:00:00+00'
```

## Verification Checklist
- [ ] Captured baseline `EXPLAIN (ANALYZE, BUFFERS)` before indexing.
- [ ] Created a properly ordered composite/partial index without blocking writes (`CONCURRENTLY`).
- [ ] Confirmed the new plan eliminates `Seq Scan` and reduces buffer reads.
- [ ] Retrieved and submitted the lab flag.
