# Kubernetes Service & NetworkPolicy Resolver

A pod reaching a Service name gets DNAT'd to one of its ready endpoints; whether that connection is allowed
then depends on NetworkPolicies selected on the destination pod, evaluated ingress-then-egress. Support
tickets ("pod X cannot reach service Y") are resolved exactly by walking these two tables. This exercise
resolves a batch of connections the way kube-proxy + a CNI policy engine (e.g. Cilium) would.

## Task
There are pods, each with a name, namespace and labels. There are Services with a selector and a list of
endpoint pod names (already computed). There are NetworkPolicies with a podSelector, policyTypes
(includes `Ingress` and/or `Egress`) and, for each direction, a list of rules; a rule is allowed if ANY of
its `from`/`to` peers matches. Peers: `podSelector` with label terms (all must match) and optional
`namespaceSelector`; `ipBlock` with `cidr` and `except` list.
1. For each connection `src dst port proto`: if dst is a Service name, resolve it to the first endpoint
   (in the order given). If the Service has no endpoints print `no-endpoint`.
2. Ingress decision on the destination pod: collect policies selecting the pod whose types include Ingress.
   If none: allowed. Else allowed iff at least one policy has a rule whose `from` matches the source pod.
3. Egress decision on the source pod: policies selecting the source pod with type Egress; if none: allowed.
   Else allowed iff some policy has a rule whose `to` peers match the destination pod's IP.
4. A peer matches a pod if every label term matches AND (no namespaceSelector or every term matches the
   pod's namespace labels). An `ipBlock` peer matches a pod if the pod's IP is in cidr and not in any
   except range. `ports` in a rule: if present, the rule only applies when `(port, proto)` is in the list;
   if absent the rule covers all ports.
5. Print `allow` if ingress and egress both allow, else `deny (ingress)` or `deny (egress)` (both deny -> `deny (ingress)`).

## Input
Five blocks, each introduced by a header line `<KIND> <count>` followed by that many lines:
- `PODS P`: `name namespace ip k key=val...` (pod labels).
- `NS N`: `namespace k key=val...` (namespace labels; namespaces not listed have no labels).
- `SVC S`: `name ns sel:<k> <k key=val...> end:<e> <e pod names...>` (`sel:0` = no selector, `end:0` = no endpoints).
- `POL T`: a policy line `pod:<k> <k key=val...> types:<t> <Type>... rules:<r>` followed by r rule lines:
  `<from|to> <peer count> <peers...> ports:<n> <port/proto>...`
  Each peer is `pod:<k> <k key=val...>` optionally followed by `ns:<m> <m key=val...>` (`ns:0` = all
  namespaces), or `ip:1 <CIDR>` optionally followed by `except:<m> <m CIDR>`. `ports:0` = all ports.
- `CONN C`: `src dst port proto` where dst is a pod name or a Service name in the source pod's namespace.
Limits: P, N, S, T <= 50; r <= 5; C <= 200. All IPs are IPv4.

## Output
One line per connection: the resolved destination pod name and the decision, e.g. `api-7f9 allow`.
For `no-endpoint`: `svc-name no-endpoint`.

## Sample
Input:
```text
PODS 3
web default 10.0.0.1 app=web tier=front
api default 10.0.0.2 app=api
db prod 10.0.1.3 app=db
NS 2
default env=dev
prod env=prod
SVC 2
api default sel:1 app=api end:1 api
db-svc prod sel:1 app=db end:0
POL 1
pod:1 app=api types:1 Ingress rules:1
from 1 pod:1 app=web ports:0
CONN 3
web api 8080 tcp
db api 8080 tcp
web db-svc 5432 tcp
```
Output:
```text
api allow
api deny (ingress)
db-svc no-endpoint
```

## Notes
Split parsing from evaluation: build dicts for pods, namespaces, services and policies first, then answer each
connection with small loops. Use `ipaddress` module for ipBlock matching (`ipaddress.ip_network`, `in`).
O(C * T * r * peers). Careful: a policy with type Ingress but zero rules isolates the pod (deny all ingress).
