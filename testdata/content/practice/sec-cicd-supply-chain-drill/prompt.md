# CI/CD Pipeline Supply-Chain Gate Evaluator

Build pipelines pull third-party code: repository actions, base images and scripts copied from READMEs. A pipeline security gate inspects every step before the pipeline runs in a protected environment and blocks the run when a step violates the pinning policy. You are implementing that gate.

## Task

Read `N` steps of the form `name|kind|detail`. Evaluate each step by kind:

1. `action`: `detail` is `owner/repo@ref`. Passes only if `ref` is a 40-character lowercase hex commit SHA. Otherwise fail with `unpinned-action`.
2. `image`: `detail` is `repository[:tag]@digest`. Passes only if the text after the last `@` is `sha256:` followed by exactly 64 lowercase hex characters. Otherwise fail with `undigested-image`.
3. `script`: `detail` is a shell snippet. It fails with `pipe-to-shell` if it contains `curl ` or `wget ` and also contains `| sh`, `|sh`, `| bash` or `|bash`. Otherwise it fails with `privileged-step` if the word `sudo` appears (surrounded by spaces, or at the start or end of the snippet).
4. `deploy`: `detail` is `environment|signature` where environment is `prod` or `dev` and signature is `signed` or `unsigned`. It fails with `unsigned-deploy` only when environment is `prod` and signature is `unsigned`.

For each step in input order print `PASS name` or `FAIL name reason`. Finally print `GATE block` if any step failed, otherwise `GATE allow`.

## Input

Line 1: `N`.
Next `N` lines: `name|kind|detail`. `detail` contains no `|` except for the `deploy` kind, which has exactly one.

```text
3
checkout|action|actions/checkout@v4
build|image|alpine:3.21@sha256:deadbeef
deploy-prod|deploy|prod|signed
```

Constraints: `1 <= N <= 500`. Each line is at most 300 characters.

## Output

Exactly `N + 1` lines as described, single spaces.

## Sample
Input:
```text
3
checkout|action|actions/checkout@v4
build|image|alpine:3.21@sha256:deadbeef
deploy-prod|deploy|prod|signed
```

Output:
```text
FAIL checkout unpinned-action
FAIL build undigested-image
PASS deploy-prod
GATE block
```
