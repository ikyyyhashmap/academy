# PersistentVolume Claim Binding Simulator

The Kubernetes PV controller binds each PersistentVolumeClaim to a PersistentVolume in its own `waitForFirstConsumer` or `Immediate` mode. For dynamic provisioning the claim is bound to a placeholder `pvc-<name>` volume of exactly the requested size as soon as a StorageClass with `provisioner` matches and its `volumeBindingMode` is `Immediate`; claims whose class uses `WaitForFirstConsumer` stay `Pending` until a pod references them. For static volumes the controller must pick a volume that satisfies every constraint:

- `storageClassName` equal to the claim's (or both empty);
- capacity `>=` the request;
- the volume's access modes include all modes the claim requests;
- if the claim has `volumeMode`, it must equal the volume's (`Filesystem` when omitted);
- selector `matchLabels` are a subset of the volume's labels.

Among all feasible volumes, the controller picks the **smallest** one that fits (to waste as little as possible), and breaks ties by volume name. A claim that cannot be bound to a static volume falls through to dynamic provisioning when its class has a provisioner; otherwise it stays `Pending`. A bound volume is no longer available to later claims. Claims are processed in the order given.

## Input

Line 1: `V` — number of PVs (`0 <= V <= 200`). For each: `name class capacityGi modes labels`
  - `modes` is a `+`-joined set, e.g. `ReadWriteMany` or `ReadWriteOnce+ReadOnlyMany`; a dash `-` means no labels;
  - `labels` is `k=v` pairs joined by `,` or `-` for none.

Line next: `C` — number of StorageClasses (`0 <= C <= 20`). Each: `name provisioner bindingMode` (`bindingMode` is `Immediate` or `WaitForFirstConsumer`; `provisioner` is `-` for a static-only class).

Line next: `P` — number of PVCs (`1 <= P <= 200`). Each: `name class requestGi modes volumeMode selector`
  - `modes` is `+`-joined, `volumeMode` is `Filesystem` or `Block`, `selector` is `k=v,...` or `-`.

## Output

For each PVC in order: `BOUND <pv-or-pvc-name>` or `PENDING`. For dynamically provisioned claims in `Immediate` mode print `BOUND pvc-<claim-name>`; in `WaitForFirstConsumer` mode print `PENDING`.

## Sample
Input:
```text
3
pv-small fast 10 ReadWriteOnce+ReadOnlyMany tier=gold
pv-med fast 50 ReadWriteOnce tier=silver
pv-wide slow 20 ReadWriteMany+ReadWriteOnce -
2
fast csi.example.com Immediate
slow - Immediate
5
data1 fast 10 ReadWriteOnce Filesystem -
data2 fast 10 ReadWriteOnce Filesystem tier=gold
data3 fast 20 ReadWriteOnce Filesystem -
shared slow 20 ReadWriteMany Filesystem -
late fast 5 ReadWriteOnce Filesystem -
```

Output:
```text
BOUND pv-small
BOUND pvc-data2
BOUND pv-med
BOUND pv-wide
BOUND pvc-late
```

## Notes

- Feasibility is a conjunction of five independent checks; write each as its own predicate before worrying about ordering.
- Dynamic provisioning is the fallback, not the first choice: a claim only gets a `pvc-<name>` volume when no static PV fits and its class has a provisioner with `Immediate` binding.
- O(P x V) with small constants is expected; sort volumes once by (capacity, name) and scan for the first free feasible one.
