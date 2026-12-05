# ConfigMap and Secret Env Binder

A Pod spec assembles each container's environment from four sources: plain `env` entries, `envFrom` ConfigMaps/Secrets, `valueFrom` references that pull a single key, and an optional `prefix`. Kubernetes applies deterministic rules: an `envFrom` key that collides with a key already defined by `env` is **dropped** (explicit `env` wins); a later `envFrom` source cannot overwrite a key set by an earlier one; an unknown key reference makes the container fail to start. The order of `envFrom` entries therefore matters, and so does the prefix. This drill binds a container's final environment exactly the way the kubelet would.

## Task

Build the final environment for one container. Sources, in the order the kubelet resolves them:

1. **Plain env**: `KEY=VALUE` lines. These are set first and cannot be overridden later.
2. **envFrom list**: ordered. For each source, each key is added (with `PREFIX` prepended, if any) only if the resulting name is not already present.
3. **valueFrom refs**: `KEY<-SOURCE/field`. If `SOURCE` or `field` does not exist the container is `Invalid`; otherwise the key is set to that value, overriding any existing value (explicit env entries and refs are applied in the pod spec; refs override envFrom).

Then print the result sorted by key.

## Input

Line 1: `E` — number of plain env lines (`0 <= E <= 50`). Next `E` lines: `KEY=VALUE` (`VALUE` may be empty, no spaces).

Line `E+2`: `F` — number of envFrom sources (`0 <= F <= 10`). For each source:
  a line `NAME [PREFIX]` (optional second token is the prefix), then a line with `M` keys, then `M` lines `key=value` (keys contain no spaces; the source may be empty, `M = 0`).

Line next: `R` — number of valueFrom refs (`0 <= R <= 50`). Next `R` lines: `KEY<-SOURCE/field` (refs are processed in order; a ref's source is the ConfigMap or Secret with that name; all sources are merged into one namespace for refs).

## Output

If any ref cannot be resolved, print exactly `INVALID <KEY>` for the **first** failing ref and nothing else.

Otherwise print `N` lines `KEY=VALUE` sorted by key (byte order), one final line `COUNT <N>`.

## Sample
Input:
```text
2
LOG_LEVEL=info
APP=web
2
app-config APP_
2
LOG_LEVEL=debug
feature_x=on
db-secret
1
password=s3cret
2
DB_PASS<-db-secret/password
MISSING<-nope/key
```

Output:
```text
INVALID MISSING
```

## Notes

- Process the sources in exactly the stated order: plain `env`, then each `envFrom` in list order, then `valueFrom` refs. Only refs may overwrite an existing key.
- The prefix applies only to keys coming from that `envFrom` source, not to refs.
- Split `KEY=VALUE` on the first `=` so empty values survive; O(total keys log keys) for the final sort.
