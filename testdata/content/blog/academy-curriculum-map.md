---
slug: academy-curriculum-map
title: "Academy Curriculum Map: CS, Cyber, Network, Cloud & DevOps"
kind: guide
author: Academy Faculty
published_at: 2026-11-29
read_minutes: 8
tags: [curriculum, roadmaps, career]
summary: How the four major Academy paths fit together, which one to start with, and role-based sequences that avoid redundant study.
---

# Academy Curriculum Map

The Academy consolidates its curriculum into four comprehensive paths. They share foundations but lead to different jobs. Use this map to choose a primary path, borrow the foundations you need from the others, and avoid studying the same topic three times.

## The four major paths

| Path | Best for | Signature outcomes |
|---|---|---|
| [Computer Science](/roadmaps/computer-science) | Software engineering, systems, AI/ML, CS fundamentals | Programs, data structures, OS and compiler projects, distributed service, applied ML capstone |
| [Cybersecurity](/roadmaps/cybersecurity) | SOC, GRC, AppSec, cloud security, authorized offensive work | Detection and IR capstone, GRC ISMS, full-scope lab engagement, cloud landing-zone defense |
| [Network Engineering](/roadmaps/network-engineering) | Enterprise, service provider, data center networking | Campus/branch design, MPLS and SR core, EVPN-VXLAN fabric, secure automated network |
| [Cloud, DevOps & SRE](/roadmaps/cloud-devops-sre) | Platform engineering, cloud engineering, SRE | Production internal platform, incident/DR exercise, multi-region cloud architecture |

### Computer Science
Start here if you want to build software or understand how computers work below the framework level. The early spine is Python, discrete math, data structures, architecture, and operating systems. Later branches cover databases, software engineering, compilers, distributed systems, security foundations, and applied AI. The three capstones let you specialize in product software, distributed systems, or ML.

### Cybersecurity
Start here if your goal is defending, testing, or governing systems. The path deliberately teaches ethics, law, and lab isolation before offensive work. It covers cryptography, identity, network and endpoint security, application security, cloud security, GRC, SOC detection, incident response, forensics, and authorized offensive testing. The capstones produce evidence for GRC, SOC/IR, offensive, and cloud-security roles.

### Network Engineering
Start here if you want to design, operate, or troubleshoot the path packets take. It runs from cabling and subnetting through switching, routing, MPLS, segment routing, EVPN, data center fabrics, cloud connectivity, security, automation, and network design. Role-exit nodes let you finish as an enterprise, service-provider, data-center/cloud, or network-security engineer without completing every specialization.

### Cloud, DevOps & SRE
Start here if you want to run production platforms. It covers Linux, containers, Kubernetes, cloud networking, IAM, Terraform/OpenTofu, CI/CD, observability, SLOs, incident command, disaster recovery, platform engineering, and FinOps. The capstones are a production-grade internal platform, an SRE incident/DR exercise, and a multi-region architecture.

## Shared foundations: what to borrow

Do not repeat an entire path to fill one gap.

- **Linux and shell:** Computer Science `cs-syscalls-linux`, Cybersecurity `sec-os-linux`, Cloud `cds-linux-fundamentals`. Pick the one that matches your path; they converge on the same host skills.
- **TCP/IP and subnetting:** Network `ne-ipv4` and `ne-tcp-udp` are the deepest. CS `cs-osi-tcpip` and Cloud `cds-networking-basics` are enough for application and platform work.
- **Programming:** CS `cs-python-basics` through `cs-testing-debugging` is the strongest foundation. Cyber and Cloud paths include shorter scripting strands for operators.
- **Cryptography and TLS:** Cyber `sec-crypto-symmetric` through `sec-pki-tls` is the security depth. CS `cs-crypto-primitives` and Cloud `cds-tls-pki` are the applied versions.
- **Containers and Kubernetes:** Cloud `cds-container-fundamentals` through `cds-k8s-troubleshooting` is the operational path. CS `cs-containers-os` explains the OS primitives.
- **Security:** Cyber is the full path. Network `ne-sec-fundamentals` through `ne-segmentation` is network-specific, and Cloud `cds-supply-chain-security` through `cds-audit-compliance` covers platform controls.

## Role-based sequences

### Enterprise network engineer
1. Network foundations: `ne-orientation` → `ne-ethernet` → `ne-vlan` → `ne-ipv4` → `ne-routing-fundamentals`.
2. Routing and services: `ne-ospf-basics` → `ne-bgp-basics` → `ne-route-policy` → `ne-redistribution` → `ne-qos`.
3. Design and operations: `ne-design-enterprise` → `ne-ipv6-migration` → `ne-sec-capstone` → `ne-capstone-enterprise` → `ne-exit-enterprise`.

### Service provider engineer
1. Network and IGP: `ne-routing-fundamentals` → `ne-ospf-basics` → `ne-isis` → `ne-bfd`.
2. BGP and MPLS: `ne-bgp-basics` → `ne-bgp-policy` → `ne-mpls-basics` → `ne-mpls-l3vpn` → `ne-mpls-l2vpn`.
3. Advanced services: `ne-segment-routing` → `ne-sr-policy` → `ne-srv6` → `ne-sp-services` → `ne-sp-capstone` → `ne-capstone-sp` → `ne-exit-sp`.

### Data center and cloud network engineer
1. Switching and routing: `ne-vlan` → `ne-lag` → `ne-ipv4` → `ne-bgp-basics`.
2. Fabric: `ne-dc-fabric` → `ne-vxlan` → `ne-evpn` → `ne-dc-evpn`.
3. Hybrid and capstone: `ne-cloud-vpc` → `ne-hybrid-cloud` → `ne-design-dc` → `ne-capstone-dc-cloud` → `ne-exit-dc-cloud`.

### Network security engineer
1. Network and security foundations: `ne-sec-fundamentals` → `ne-acl-firewall` → `ne-l2-security` → `ne-infra-protect`.
2. Identity and segmentation: `ne-aaa-nac` → `ne-pki-tls` → `ne-segmentation` → `ne-macsec`.
3. Defense: `ne-ids-ips` → `ne-forensics` → `ne-ddos` → `ne-sec-capstone` → `ne-capstone-enterprise` → `ne-capstone-secure-auto` → `ne-exit-security`.

### SOC analyst or incident responder
1. Foundations: Cybersecurity `sec-orientation` → `sec-networking` → `sec-os-linux` → `sec-os-windows` → `sec-logging-telemetry`.
2. Detection: `sec-siem` → `sec-mitre-attack` → `sec-detection-engineering` → `sec-threat-hunting`.
3. Response: `sec-ir-preparation` → `sec-ir-triage-containment` → `sec-ir-eradication-recovery` → `sec-disk-forensics` → `sec-memory-forensics` → `sec-soc-ir-capstone`.

### Application security engineer
1. Software foundations: CS `cs-python-basics` → `cs-http-web` → `cs-sql` or Cyber `sec-programming` → `sec-web-http` → `sec-databases`.
2. AppSec: `sec-owasp-top10` → `sec-secure-sdlc` → `sec-sast-dast-sca` → `sec-api-security` → `sec-auth-session-security`.
3. Cloud-native: `sec-container-security` → `sec-kubernetes-security` → `sec-cloud-native-appsec` → `sec-cloud-security-capstone`.

### Cloud engineer, platform engineer, or SRE
1. Foundations: Cloud `cds-linux-fundamentals` → `cds-networking-basics` → `cds-shell-scripting` → `cds-git-collaboration`.
2. Containers and Kubernetes: `cds-container-fundamentals` → `cds-docker-podman` → `cds-k8s-architecture` → `cds-k8s-services-ingress` → `cds-k8s-troubleshooting`.
3. Cloud and IaC: `cds-vpc-subnets` → `cds-cloud-identity` → `cds-iac-concepts` → `cds-terraform-fundamentals` → `cds-gitops`.
4. Reliability: `cds-observability-fundamentals` → `cds-slo-sli` → `cds-incident-command` → `cds-capstone-sre`.

### Software engineer or AI engineer
1. CS core: `cs-python-basics` → `cs-discrete-math` → `cs-complexity-analysis` → `cs-graphs` → `cs-dynamic-programming`.
2. Systems: `cs-processes-threads` → `cs-virtual-memory` → `cs-http-web` → `cs-sql` → `cs-cap-pacelc`.
3. AI branch: `cs-ml-math-refresher` → `cs-classical-ml` → `cs-deep-learning` → `cs-nlp-llms` → `cs-mlops` → `cs-capstone-ai`.

## Merged specialist tracks

The former standalone specialist tracks are merged directly into the four main paths so you do not have to switch roadmaps for labs:

- **MikroTik OJM 2026** labs and RouterOS/OSPF resources are integrated into [Network Engineering](/roadmaps/network-engineering) (`ne-static-routing`, `ne-ospf-basics`, `ne-ospf-areas`, `ne-sp-services`).
- **Debian System Administrator (TKJ/PKL)** labs and server-hardening resources are integrated into [Cloud, DevOps & SRE](/roadmaps/cloud-devops-sre) (`cds-linux-permissions`, `cds-linux-networking-tools`, `cds-compose`, `cds-backup-restore`) and [Cybersecurity](/roadmaps/cybersecurity) (`sec-endpoint-hardening`, `sec-linux-internals`).
- **Network & Cyber Defense** starter labs are integrated into [Network Engineering](/roadmaps/network-engineering) and [Cybersecurity](/roadmaps/cybersecurity).

## How to study without drowning

1. Pick one primary path and one supporting path. For example: Network Engineering primary, Cybersecurity supporting.
2. Finish a node only when you can explain it, demonstrate it in a lab, and write down one failure mode.
3. Use the linked units as checkpoints. A node without a unit still needs a lab, a packet capture, or a written design decision.
4. Keep a single lab journal across paths. Reuse the same Linux host, containerlab topology, and cloud sandbox.
5. At every capstone, produce an artifact you can show: a repository, a design document, a packet capture, a runbook, or a postmortem.
6. Skip elective branches deliberately. A role-exit node is a valid finish line; the final defense is for mastery, not for permission to work.

## Where the paths meet

- Network + Cyber: secure routing, segmentation, firewalls, IDS/IPS, and incident response.
- Network + Cloud: VPC/VNet design, hybrid connectivity, load balancing, and EVPN-VXLAN.
- CS + Cyber: secure coding, application security, cryptography, and systems internals.
- CS + Cloud: distributed systems, observability, databases, and platform engineering.
- Cyber + Cloud: cloud IAM, Kubernetes security, CSPM/CNAPP, and supply-chain security.

Choose the intersection that matches your next job, not the union of everything.
