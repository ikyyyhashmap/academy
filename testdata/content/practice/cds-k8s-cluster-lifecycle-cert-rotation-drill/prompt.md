# Kubeadm Certificate Rotation Planner

`kubeadm` issues a set of certificates with one year validity: `admin.conf`, `apiserver`, `apiserver-etcd-client`, `apiserver-kubelet-client`, `ca` (10 years), `etcd-healthcheck-client`, `etcd-peer`, `etcd-server`, `front-proxy-ca` (10 years), `front-proxy-client`, `scheduler.conf`. Upgrading a control plane with `kubeadm upgrade` rotates the certificates on the node it runs on and **does not** rotate the CA; the CA expiry is the hard deadline for re-keying the whole cluster, and version skew rules limit how far a node version may drift from the control plane. An operator must plan rotations before the cluster silently breaks at midnight on renewal day.

## Task

Given a list of certificates with `notBefore`, `notAfter` (days from cluster start, integers), whether they are a CA, and a list of events on a timeline (days from cluster start), print the state of each certificate at each query.

- **Rotation** event `rotate <day>`: every **non-CA** certificate that has not expired by `<day>` (its `notAfter > day`) gets a new `notBefore = day` and `notAfter = day + 365`. Expired certificates cannot be rotated by `kubeadm` (the API server is already down) and stay as they are. A rotation must be run **before** expiry.
- **CA renewal** event `renewca <day>`: every CA whose `notAfter > day` gets `notAfter = day + 3650`. After a CA renewal every **non-CA** certificate must be re-issued within the next 90 days or it is reported as `STALE` (leaf notAfter > ca.notAfter is fine; a leaf is STALE when its `notBefore` is earlier than the CA's new `notBefore`... in this model: a leaf is STALE when its `notBefore` < the day the CA was renewed and it has not been rotated after that day).
- **Query** `query <day> <name>`: print the certificate state.

Certificate states, checked in this order:
- `MISSING` if it does not exist;
- `EXPIRED` if `day >= notAfter`;
- `STALE` if the leaf's issuing CA was renewed after the leaf's `notBefore` (the leaf was signed by the old CA key and must be re-issued). Issuer: `etcd-*` leaves are issued by `etcd-ca` when that CA is listed, otherwise every leaf is issued by `ca`;
- else `VALID <days_left>` where `days_left = notAfter - day`.

## Input

Line 1: `C` — number of certificates (`1 <= C <= 50`). Each: `name notBefore notAfter ca` (`ca` is `ca` or `leaf`).

Line next: `E` — number of events (`1 <= E <= 500`). Each event is one of:
  - `rotate <day>`
  - `renewca <day>`
  - `query <day> <name>`

Days are integers `0 <= day <= 10000`; `notBefore < notAfter`. Events are given in non-decreasing day order.

## Output

One line per `query` event.

## Sample
Input:
```text
4
ca 0 3650 ca
apiserver 0 365 leaf
etcd-server 0 365 leaf
scheduler 0 365 leaf
7
query 100 apiserver
rotate 200
query 250 apiserver
query 250 scheduler
renewca 300
query 400 apiserver
query 400 scheduler
```

Output:
```text
VALID 265
VALID 315
VALID 315
STALE
STALE
```

## Notes

- Only two mutations exist: `rotate` re-issues every live leaf, `renewca` extends every live CA and records the renewal day. Keep a dict of certs plus a per-CA `last_renew_day`.
- A leaf is STALE when its issuer's `last_renew_day` is later than the leaf's `notBefore` (it was issued before the CA was renewed). Leaves with no issuer in the list use `ca`.
- O(C + E x C) is expected.
