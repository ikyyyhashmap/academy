# Scheduler Filter and Score Pod Placer

The kube-scheduler runs two phases for every pod. **Filter** removes nodes that cannot host the pod: insufficient CPU or memory, a taint without a matching toleration, or a node that violates `podAntiAffinity` (another pod with the same label already sits on a node with the same `topologyKey` value). **Score** ranks the survivors with the `NodeResourcesFit` least-allocated formula:

`score = ((1 - cpuRequested / cpuAllocatable) + (1 - memRequested / memAllocatable)) / 2 * 100`

and the pod lands on the highest scorer, ties broken by node name. Writing this loop yourself is how you learn what "pending" really means.

## Task

Place each pod from a queue, in order, on a node. A pod is placed only if at least one node passes **all** filters at the time the pod is considered; placement changes the node's free resources and occupied labels for later pods. Unplaceable pods are `PENDING`.

Filters, all required:

1. **Resources**: `node.free_cpu >= pod.cpu` and `node.free_mem >= pod.mem` after the pods already placed.
2. **Taints**: every taint on the node must be tolerated by the pod. A toleration `key=value:Effect` tolerates a taint with the same key, value and effect; `key:Effect` (no value) tolerates any value of that key with that effect. The special toleration `key` alone (no effect) tolerates every effect of that key.
3. **Anti-affinity**: if the pod carries an anti-affinity label `anti=<label>`, it cannot land on a node where another pod with the same `anti` label is already placed (required, not preferred).

## Input

Line 1: `N` — number of nodes (`1 <= N <= 100`). For each: `name cpu mem taints`
  - `taints` is `key=value:Effect` joined by `,` or `-` for none.

Line next: `P` — number of pods (`1 <= P <= 2000`). Each: `name cpu mem tolerations anti`
  - `tolerations` is `key=value:Effect` or `key:Effect` or `key` joined by `,` or `-`;
  - `anti` is a label or `-`.

## Output

For each pod in order: `<pod> <node>` or `<pod> PENDING`. Scores are not printed.

## Sample
Input:
```text
3
node-a 4 8 -
node-b 8 16 key=value:NoSchedule
node-c 8 16 dedicated=team:NoSchedule
4
web 2 4 - -
api 2 4 key:NoSchedule web
batch 4 8 - web
db 1 1 - -
```

Output:
```text
web node-a
api node-b
batch PENDING
db node-a
```

## Notes

- Filter first, then score only the survivors. Scoring uses the node's **current** free CPU and memory, so the order of the pod queue matters.
- A taint is tolerated if any of the pod's tolerations matches it; an empty taint list is trivially tolerated.
- O(P x N x tolerations) is expected.
