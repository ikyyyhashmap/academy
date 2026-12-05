# RBAC Subject Attributes Authorizer

Every API request is authorised by matching `(user, verb, resource, apiGroup, namespace, name)` against RoleBindings and ClusterRoleBindings. The decision is **additive only**: there are no deny rules, so a request is allowed when at least one bound role has a rule that matches every field. A rule matches when:

- `verbs` contains the verb or `*`;
- `resources` contains the resource or `*`; `apiGroups` contains the group or `*` (the core group is written as an empty string, encoded here as `core`);
- for namespaced resources, the rule is in a Role bound in that namespace (or in a ClusterRole bound by a ClusterRoleBinding, which applies to all namespaces);
- `resourceNames` is empty or lists the requested name (when `resourceNames` is set, `verbs` must not be `*` in practice but this drill ignores that).

Subjects: a binding lists subjects `user:<name>`, `group:<name>` or `sa:<namespace>:<name>`. The request carries `user`, `groups` and optionally a service account.

## Task

For each request print `ALLOW` or `DENY`.

## Input

Line 1: `B` — number of bindings (`1 <= B <= 100`). Each binding is described by:
  - a line `scope kind name` — `scope` is `ClusterRoleBinding` or `RoleBinding`; `kind` is `Role` or `ClusterRole`;
  - if `RoleBinding`, a following line `namespace <ns>`;
  - a line `subjects ...` — space-separated subjects (at least one);
  - a line `rules ...` — one or more rules, each `verb,verb;resource,resource;group,group;name,name` where the 4th part may be empty (written as `-`). A `*` is a wildcard. Core group is `core`.

Line `B...`: `Q` — number of requests (`1 <= Q <= 500`). Each: `user groups verb resource group namespace name`
  - `groups` is `+`-joined or `-`; `namespace` and `name` may be `-` (cluster-scoped / unnamed).

## Output

`Q` lines: `ALLOW` or `DENY`.

## Sample
Input:
```text
3
ClusterRoleBinding ClusterRole view
subjects group:devs
rules get,list;pod,service;core;-
RoleBinding Role reader
namespace team-a
subjects user:alice sa:team-a:deployer
rules get;pod;core;web-1 get,list;configmap;core;-
RoleBinding ClusterRole editor
namespace team-b
subjects group:ops
rules *;*;*;-
6
alice - get pod core team-a web-1
alice - get pod core team-a web-2
bob devs get pod core team-z -
deployer - get pod core team-a web-1
carol ops delete deployment apps team-b -
carol ops delete deployment apps team-c -
```

Output:
```text
ALLOW
DENY
ALLOW
DENY
ALLOW
DENY
```

## Notes

- Resolve bindings to a set of **effective rules for the request subject** first (subject match: `user:<u>`, `group:<g>` for any of the request groups, `sa:<ns>:<name>`), then test the rules. A RoleBinding only contributes rules when its namespace equals the request namespace; a ClusterRoleBinding contributes everywhere.
- Treat `*` as a wildcard in verbs, resources and groups; the core group is the literal string `core` on both sides.
- `resourceNames` empty means "any name"; otherwise the request must carry that exact name. O(B x rules x Q) is expected.
