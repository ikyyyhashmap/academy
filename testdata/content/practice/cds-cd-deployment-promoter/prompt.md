# Promotion Pipeline: Environments, Approvals and Rollback

A CD pipeline promotes one immutable artifact through a chain of environments. Each environment
declares the test gates it requires and which human approvals it needs. An artifact may only be
deployed to an environment after it has been deployed to the previous one, passed every required test
in that environment and collected every required approval. Deploying an artifact to an environment is
what makes it a candidate for the next one — this is what makes rollback to the previous artifact
safe.

## Task

Line 1: integer E (1 <= E <= 10). Then E environment lines `name tests=t1,t2 approval=a1,a2`
(both keys optional, chain order = input order). Then 1..500 chronological events:
`<sha> <env> pass <test>`, `<sha> <env> approved <person>`, `<sha> <env> deploy`.
For each `deploy` event print:
- `<sha> <env> OK` if the artifact is already deployed to the previous environment (if any), every
  required test of `env` has a `pass` event, and every required approver has an `approved` event.
  In that case mark the artifact deployed to `env`.
- otherwise `<sha> <env> REJECTED <reasons>` where reasons, joined by `; `, are in this order:
  `not deployed to <previous-env>` (if applicable), `tests <missing,comma-separated in declared
  order>`, `approvals <missing,...>`. Only non-empty reasons appear.

## Input

Text as described. Names and shas are [a-z0-9-], at most 32 chars. Events are given in time order.

## Output

One line per `deploy` event, in input order. Single final newline.

## Sample

Input:
```text
3
dev tests=unit
staging tests=integration approval=qa-lead
prod tests=smoke approval=oncall,security
sha-a dev pass unit
sha-a dev deploy
sha-a staging pass integration
sha-a staging approved qa-lead
sha-a staging deploy
sha-a prod deploy
sha-a prod pass smoke
sha-a prod approved oncall
sha-a prod approved security
sha-a prod deploy
sha-b staging deploy
sha-b dev pass unit
sha-b dev deploy
sha-b dev deploy
```

Output:
```text
sha-a dev OK
sha-a staging OK
sha-a prod REJECTED tests smoke; approvals oncall,security
sha-a prod OK
sha-b staging REJECTED not deployed to dev; tests integration; approvals qa-lead
sha-b dev OK
sha-b dev OK
```

## Notes

A rejected deploy does not mark the environment, so a later deploy of the same artifact can succeed
once the missing gates arrive.
