# Kustomize Overlay Strategic Merge Simulator

Kustomize (and Helm values with its merge order `_values.yaml < -f files < --set`) build a final object by **strategically merging** maps: keys present in the overlay replace scalar values, nested maps are merged recursively, and lists are **replaced** wholesale unless a patch merge key is declared (e.g. `containers` merged on `name`). Rendering the merged manifest in your head is the core skill behind "why did my overlay drop the livenessProbe" mistakes: a list of containers replaced instead of merged, so the base probe vanished.

## Task

Given a base manifest and an ordered list of overlays, print the final merged manifest.

Merge rules, applied for each overlay in order:

1. **Scalars** (any non-map, non-list value): overlay wins.
2. **Maps**: recurse per key; keys only in the base are kept, keys only in the overlay are added.
3. **Lists without a merge key**: the overlay list replaces the base list.
4. **Lists with a merge key**: when the overlay key path is in the `mergeKeys` set, merge element-by-element on that key. An overlay element whose key value matches a base element is merged into that base element with these same rules (nested lists inside elements follow the same merge-key set). An overlay element with a new key value is **appended** in overlay order. Base elements with no overlay counterpart are kept, in their original positions.
5. A scalar over a map (or a map over a scalar, list over a map, etc. — type mismatch) replaces the value entirely.

## Input

Line 1: `M` — number of merge key paths (`0 <= M <= 20`), then `M` lines each a dotted path like `spec.template.spec.containers` meaning: the list at that exact path is merged on the field named after `:` (format `path:name`, e.g. `spec.containers:name`).

Line `M+2`: `B` — the base manifest, given as **JSON** on one line.

Line `M+3`: `O` — number of overlays (`1 <= O <= 20`). Each overlay is one JSON line.

## Output

The merged manifest as JSON on one line, keys **sorted**, no spaces (`json.dumps(obj, sort_keys=True, separators=(',', ':'))`).

## Sample
Input:
```text
1
spec.containers:name
{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"name":"web","labels":{"app":"web","tier":"base"}},"spec":{"replicas":2,"containers":[{"name":"web","image":"nginx:1.25","ports":[{"containerPort":80}]}]}}
2
{"spec":{"replicas":4,"containers":[{"name":"web","image":"nginx:1.27"}]}}
{"metadata":{"labels":{"tier":"prod","env":"blue"}},"spec":{"containers":[{"name":"sidecar","image":"envoy:1.30"}]}}
```

Output:
```text
{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"labels":{"app":"web","env":"blue","tier":"prod"},"name":"web"},"spec":{"containers":[{"image":"nginx:1.27","name":"web","ports":[{"containerPort":80}]},{"image":"envoy:1.30","name":"sidecar"}],"replicas":4}}
```

## Notes

- Recurse only when both sides are the same container type; any type mismatch is a wholesale replacement.
- Merge-keyed lists need the merge to be applied *inside* the matched element too, so the recursion carries the path.
- Output is canonical JSON with sorted keys; use the exact `json.dumps` call shown. O(total size) per overlay.
