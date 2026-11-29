import {
  apiGet,
  apiPost,
  apiPut,
  type ApiBlogPost,
  type ApiClassroomDetails,
  type ApiClassroomSummary,
  type ApiExam,
  type ApiRoadmap,
  type ApiSolve,
  type ApiSyncRun,
  type ApiUnit,
  type ApiUser
} from '../api/client';
import type {
  ActiveLabMonitorRow,
  Assignment,
  BlogPost,
  Classroom,
  CodeLanguage,
  CodeSpec,
  Course,
  Exam,
  LabSession,
  LeaderboardEntry,
  RoadmapNode,
  NodeStatus,
  Roadmap,
  Submission,
  SyncLogEntry,
  Unit,
  UserPreferences,
  UserRole
} from '../types/domain';

const INITIAL_ROADMAPS: Roadmap[] = [
  {
    slug: 'network-cyber-defense',
    title: 'Network & Cyber Defense Engineer',
    track: 'Security & Infrastructure',
    description:
      'End-to-end systems, packet routing, perimeter hardening, and exploitation defense path. Nodes auto-complete when linked practical labs and judges pass.',
    nodes: [
      {
        id: 'linux-shell',
        title: 'Linux & Shell Foundations',
        summary: 'Permissions, SUID/SGID binaries, systemd units, process trees, and POSIX pipelines.',
        x: 40,
        y: 160,
        prereqIds: [],
        unitSlugs: ['linux-privesc-suid'],
        resources: [
          { title: 'Linux Capabilities(7) Manual', url: 'https://man7.org/linux/man-pages/man7/capabilities.7.html', kind: 'doc' },
          { title: 'POSIX Shell Command Language', url: 'https://pubs.opengroup.org/onlinepubs/9699919799/', kind: 'doc' }
        ],
        bestPractices: [
          'Inspect effective UID/GID bits before auditing third-party binaries.',
          'Prefer least-privilege capabilities over full root SUID wrappers.'
        ]
      },
      {
        id: 'tcp-ip',
        title: 'TCP/IP & CIDR Routing',
        summary: 'Longest-prefix match forwarding tables, subnet masks, ARP resolution, and MTU fragmentation.',
        x: 310,
        y: 60,
        prereqIds: ['linux-shell'],
        unitSlugs: ['cidr-longest-prefix-match'],
        resources: [
          { title: 'RFC 4632 — Classless Inter-domain Routing', url: 'https://datatracker.ietf.org/doc/html/rfc4632', kind: 'rfc' }
        ],
        bestPractices: [
          'Always verify longest-prefix specificity before assuming default route behavior.',
          'Validate MTU clamping across bonded and tunnel interfaces.'
        ]
      },
      {
        id: 'packet-analysis',
        title: 'Packet Capture & Traffic Forensics',
        summary: 'BPF capture filters, TCP handshake diagnostics, DNS exfiltration, and PCAP carving.',
        x: 310,
        y: 260,
        prereqIds: ['linux-shell'],
        unitSlugs: ['pcap-beacon-hunt'],
        resources: [
          { title: 'pcap-filter(7) BPF Syntax', url: 'https://www.tcpdump.org/manpages/pcap-filter.7.html', kind: 'doc' }
        ],
        bestPractices: [
          'Capture on exact veth/bridge endpoints with snaplen=0 for full payload forensics.',
          'Correlate beacon jitter intervals alongside DNS TXT or HTTP header anomalies.'
        ]
      },
      {
        id: 'routing-ospf',
        title: 'Dynamic Routing & OSPF',
        summary: 'Area 0 adjacencies, passive interfaces, DR/BDR election, and Dijkstra SPF convergence.',
        x: 580,
        y: 60,
        prereqIds: ['tcp-ip'],
        unitSlugs: ['ospf-area0-repair', 'dijkstra-routing-table'],
        resources: [
          { title: 'RFC 2328 — OSPF Version 2', url: 'https://datatracker.ietf.org/doc/html/rfc2328', kind: 'rfc' },
          { title: 'FRRouting OSPF User Guide', url: 'https://docs.frrouting.org/en/latest/ospfd.html', kind: 'guide' }
        ],
        bestPractices: [
          'Mark edge access LANs passive-interface while keeping transit point-to-point links active.',
          'Confirm identical hello/dead timers and area IDs across peer interfaces.'
        ]
      },
      {
        id: 'firewall-acl',
        title: 'Firewalling & DMZ Isolation',
        summary: 'Default-deny nftables policies, RFC1918 egress blocking, and stateful conntrack rules.',
        x: 580,
        y: 260,
        prereqIds: ['tcp-ip', 'packet-analysis'],
        unitSlugs: ['acl-dmz-hardening'],
        resources: [
          { title: 'nftables Wiki — Quick Reference', url: 'https://wiki.nftables.org/', kind: 'guide' }
        ],
        bestPractices: [
          'Scope lab rules inside dedicated tables so host management chains remain untouched.',
          'Explicitly drop RFC1918 and CGNAT lateral movement from untrusted DMZ workloads.'
        ]
      },
      {
        id: 'vlan-trunks',
        title: 'L2 Switching & VLAN Trunks',
        summary: '802.1Q tagging on Open vSwitch, native VLAN mismatch debugging, and STP port states.',
        x: 850,
        y: 60,
        prereqIds: ['routing-ospf'],
        unitSlugs: ['vlan-trunk-troubleshooting'],
        resources: [
          { title: 'Open vSwitch VLAN Cookbook', url: 'https://docs.openvswitch.org/en/latest/howto/vlan/', kind: 'guide' }
        ],
        bestPractices: [
          'Prune unused VLANs from trunk ports and enforce matching native VLAN IDs.'
        ]
      },
      {
        id: 'web-auth',
        title: 'Web Auth & Token Exploitation',
        summary: 'JWT kid path traversal, signature confusion, and server-side validation defenses.',
        x: 850,
        y: 260,
        prereqIds: ['firewall-acl'],
        unitSlugs: ['jwt-kid-traversal'],
        resources: [
          { title: 'RFC 8725 — JWT Best Current Practices', url: 'https://datatracker.ietf.org/doc/html/rfc8725', kind: 'rfc' }
        ],
        bestPractices: [
          'Pin verification algorithms server-side and reject untrusted header key paths.'
        ]
      },
      {
        id: 'log-detection',
        title: 'Telemetry & Anomaly Detection',
        summary: 'Sliding-window rate detection, auth burst correlation, and high-throughput log parsing.',
        x: 1120,
        y: 160,
        prereqIds: ['vlan-trunks', 'web-auth'],
        unitSlugs: ['log-anomaly-window'],
        resources: [
          { title: 'NIST SP 800-92 Log Management', url: 'https://csrc.nist.gov/pubs/sp/800/92/final', kind: 'guide' }
        ],
        bestPractices: [
          'Use monotonic queues or O(1) sliding windows for real-time stream alerting.'
        ]
      }
    ],
    edges: [
      { id: 'e-1', source: 'linux-shell', target: 'tcp-ip' },
      { id: 'e-2', source: 'linux-shell', target: 'packet-analysis' },
      { id: 'e-3', source: 'tcp-ip', target: 'routing-ospf' },
      { id: 'e-4', source: 'tcp-ip', target: 'firewall-acl' },
      { id: 'e-5', source: 'packet-analysis', target: 'firewall-acl' },
      { id: 'e-6', source: 'routing-ospf', target: 'vlan-trunks' },
      { id: 'e-7', source: 'firewall-acl', target: 'web-auth' },
      { id: 'e-8', source: 'vlan-trunks', target: 'log-detection' },
      { id: 'e-9', source: 'web-auth', target: 'log-detection' }
    ]
  },
  {
    slug: 'systems-algorithms',
    title: 'Systems Programming & Network Algorithms',
    track: 'Computer Science Core',
    description:
      'Algorithmic fundamentals powering packet schedulers, routing tables, and high-speed telemetry engines.',
    nodes: [
      {
        id: 'cidr-trie',
        title: 'Bitwise Prefix Matching',
        summary: 'IPv4/CIDR binary representation and longest-prefix lookup tables.',
        x: 60,
        y: 140,
        prereqIds: [],
        unitSlugs: ['cidr-longest-prefix-match'],
        resources: [
          { title: 'RFC 4632 CIDR Architecture', url: 'https://datatracker.ietf.org/doc/html/rfc4632', kind: 'rfc' }
        ],
        bestPractices: ['Normalize prefixes with bitmasks before indexing into routing structures.']
      },
      {
        id: 'shortest-paths',
        title: 'Weighted Graph SPF (Dijkstra)',
        summary: 'Priority-queue relaxation for link-state routing cost computation.',
        x: 340,
        y: 140,
        prereqIds: ['cidr-trie'],
        unitSlugs: ['dijkstra-routing-table'],
        resources: [
          { title: 'OSPF SPF Calculation Overview', url: 'https://datatracker.ietf.org/doc/html/rfc2328', kind: 'rfc' }
        ],
        bestPractices: ['Skip stale heap entries when popped distance exceeds recorded distance.']
      },
      {
        id: 'sliding-windows',
        title: 'Streaming Window Aggregation',
        summary: 'Monotonic deque and two-pointer event burst detection under strict memory bounds.',
        x: 620,
        y: 140,
        prereqIds: ['shortest-paths'],
        unitSlugs: ['log-anomaly-window'],
        resources: [],
        bestPractices: ['Keep memory O(W) where W is window size rather than storing unbounded history.']
      }
    ],
    edges: [
      { id: 's-1', source: 'cidr-trie', target: 'shortest-paths' },
      { id: 's-2', source: 'shortest-paths', target: 'sliding-windows' }
    ]
  }
];

const INITIAL_UNITS: Unit[] = [
  {
    slug: 'dijkstra-routing-table',
    title: 'Shortest Path Link-State Cost',
    source: 'practice',
    mode: 'code',
    category: 'Algorithms',
    difficulty: 'medium',
    points: 100,
    tags: ['graphs', 'ospf', 'priority-queue'],
    markdown: `# Shortest Path Link-State Cost

Compute the minimum OSPF path cost from router \`0\` to every router in a directed weighted topology of \`N\` nodes and \`M\` links. Unreachable routers must output \`-1\`.

## Mathematical Formulation
Given edge $(u, v)$ with positive link metric $w(u,v) = \\lfloor \\text{RefBW} / \\text{LinkBW} \\rfloor$, Dijkstra relaxes distances via:

$$d[v] = \\min(d[v],\\; d[u] + w(u, v))$$

## Input Format
- Line 1: \`N M\` (number of nodes \`1..N\`, directed edges \`M\`)
- Next \`M\` lines: \`u v w\` (0-indexed routers \`u -> v\` with cost \`w >= 1\`)

## Output Format
Space-separated minimum costs from node \`0\` to nodes \`0 .. N-1\`.

\`\`\`python
# Expected relaxation guard
if dist > best[u]:
    continue
\`\`\``,
    code: {
      languages: ['python', 'cpp', 'go'],
      timeLimitMs: 1000,
      memoryLimitMb: 128,
      hiddenTestCount: 12,
      constraints: [
        '1 <= N <= 50,000',
        '0 <= M <= 150,000',
        '1 <= w <= 10^6 (no negative cycles)'
      ],
      sampleTests: [
        {
          id: 'tc-1',
          name: 'Sample 1 (4-node mesh)',
          input: '4 5\n0 1 10\n0 2 3\n2 1 4\n1 3 2\n2 3 8',
          expectedOutput: '0 7 3 9'
        },
        {
          id: 'tc-2',
          name: 'Sample 2 (disconnected router)',
          input: '3 1\n0 1 5',
          expectedOutput: '0 5 -1'
        }
      ],
      templates: {
        python: `import heapq
import sys

def solve():
    data = sys.stdin.read().split()
    if not data:
        return
    n, m = int(data[0]), int(data[1])
    adj = [[] for _ in range(n)]
    idx = 2
    for _ in range(m):
        u, v, w = int(data[idx]), int(data[idx+1]), int(data[idx+2])
        idx += 3
        adj[u].append((v, w))

    # TODO: Implement Dijkstra from source node 0
    dist = [-1] * n
    dist[0] = 0
    pq = [(0, 0)]
    while pq:
        d, u = heapq.heappop(pq)
        if d != dist[u]:
            continue
        for v, w in adj[u]:
            nd = d + w
            if dist[v] == -1 or nd < dist[v]:
                dist[v] = nd
                heapq.heappush(pq, (nd, v))
    print(" ".join(map(str, dist)))

if __name__ == "__main__":
    solve()
`,
        cpp: `#include <bits/stdc++.h>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int n, m;
    if (!(cin >> n >> m)) return 0;
    vector<vector<pair<int,long long>>> adj(n);
    for (int i = 0; i < m; ++i) {
        int u, v; long long w;
        cin >> u >> v >> w;
        adj[u].push_back({v, w});
    }
    // TODO: Run priority_queue Dijkstra from 0
    cout << "0\\n";
    return 0;
}
`,
        go: `package main

import (
\t"bufio"
\t"fmt"
\t"os"
)

func main() {
\tin := bufio.NewReader(os.Stdin)
\tvar n, m int
\tif _, err := fmt.Fscan(in, &n, &m); err != nil {
\t\treturn
\t}
\t// TODO: Implement min-heap Dijkstra from node 0
\tfmt.Println(0)
}
`,
        bash: '#!/usr/bin/env bash\n# Bash not enabled for this problem\n'
      }
    }
  },
  {
    slug: 'cidr-longest-prefix-match',
    title: 'CIDR Longest Prefix Match',
    source: 'practice',
    mode: 'code',
    category: 'Networking',
    difficulty: 'easy',
    points: 60,
    tags: ['cidr', 'bitmask', 'routing'],
    markdown: `# CIDR Longest Prefix Match

Given a forwarding table of \`R\` CIDR routes (\`a.b.c.d/p -> next_hop\`) and \`Q\` destination IPv4 packets, output the \`next_hop\` chosen by **Longest Prefix Match** (highest \`p\`), or \`DROP\` if no route matches.

## Bitmask Property
An IPv4 address $x$ matches prefix $n / p$ when:

$$(x \\gg (32 - p)) = (n \\gg (32 - p))$$

(with special care for default route $p = 0$).`,
    code: {
      languages: ['python', 'go', 'cpp'],
      timeLimitMs: 2000,
      memoryLimitMb: 64,
      hiddenTestCount: 2,
      constraints: ['1 <= R <= 100,000', '1 <= Q <= 100,000', '0 <= p <= 32'],
      sampleTests: [
        {
          id: 'cidr-1',
          name: 'Default vs /24 vs /26',
          input: '3 2\n0.0.0.0/0 gw-isp\n10.20.0.0/16 gw-core\n10.20.4.0/24 gw-lab\n10.20.4.19\n192.0.2.10',
          expectedOutput: 'gw-lab\ngw-isp'
        }
      ],
      templates: {
        python: `import sys

def ip_to_int(ip: str) -> int:
    a, b, c, d = map(int, ip.split("."))
    return (a << 24) | (b << 16) | (c << 8) | d

def solve():
    lines = [ln.strip() for ln in sys.stdin if ln.strip()]
    r, q = map(int, lines[0].split())
    routes = []
    for i in range(1, 1 + r):
        cidr, hop = lines[i].split()
        net, plen = cidr.split("/")
        p = int(plen)
        mask = 0 if p == 0 else ((0xFFFFFFFF << (32 - p)) & 0xFFFFFFFF)
        routes.append((p, ip_to_int(net) & mask, mask, hop))
    routes.sort(key=lambda x: -x[0])

    out = []
    for i in range(1 + r, 1 + r + q):
        addr = ip_to_int(lines[i])
        matched = "DROP"
        for p, net_int, mask, hop in routes:
            if (addr & mask) == net_int:
                matched = hop
                break
        out.append(matched)
    print("\\n".join(out))

if __name__ == "__main__":
    solve()
`,
        go: `package main

import "fmt"

func main() {
\t// TODO: Parse routes and resolve queries via longest prefix match
\tfmt.Println("DROP")
}
`,
        cpp: `#include <iostream>
int main() {
    // TODO: Longest prefix match
    return 0;
}
`,
        bash: ''
      }
    }
  },
  {
    slug: 'log-anomaly-window',
    title: 'SSH Auth Burst Window',
    source: 'practice',
    mode: 'code',
    category: 'Security',
    difficulty: 'hard',
    points: 150,
    tags: ['telemetry', 'sliding-window', 'logs'],
    markdown: `# SSH Auth Burst Window

Given sorted syslog timestamps (in seconds) of failed authentication attempts per source IP, identify every source IP that records at least \`K\` failures inside any closed interval $[t, t + W]$.

## Complexity Target
Handle $N \\le 200{,}000$ events in $O(N)$ time using a per-IP sliding queue so \`nsjail\` completes within \`500 ms\`.`,
    code: {
      languages: ['python', 'go', 'cpp'],
      timeLimitMs: 1000,
      memoryLimitMb: 128,
      hiddenTestCount: 10,
      constraints: ['1 <= N <= 200,000', '1 <= W <= 3,600', '1 <= K <= 500'],
      sampleTests: [
        {
          id: 'log-1',
          name: 'Burst threshold K=3 in W=10s',
          input: '5 10 3\n100 198.51.100.7\n103 198.51.100.7\n109 198.51.100.7\n112 203.0.113.4\n140 203.0.113.4',
          expectedOutput: '198.51.100.7'
        }
      ],
      templates: {
        python: `from collections import defaultdict, deque
import sys

def solve():
    lines = [ln.strip() for ln in sys.stdin if ln.strip()]
    n, w, k = map(int, lines[0].split())
    windows = defaultdict(deque)
    flagged = set()
    for ln in lines[1:]:
        ts_s, ip = ln.split()
        ts = int(ts_s)
        q = windows[ip]
        q.append(ts)
        while q and ts - q[0] > w:
            q.popleft()
        if len(q) >= k:
            flagged.add(ip)
    for ip in sorted(flagged):
        print(ip)

if __name__ == "__main__":
    solve()
`,
        go: `package main

func main() {
\t// TODO: Sliding window per IP
}
`,
        cpp: `#include <iostream>
int main() { return 0; }
`,
        bash: ''
      }
    }
  },
  {
    slug: 'linux-privesc-suid',
    title: 'SUID Binary Audit & Escalation',
    source: 'course',
    courseName: 'Linux Offensive & Hardening',
    mode: 'ctf',
    category: 'Linux / PrivEsc',
    difficulty: 'easy',
    points: 100,
    tags: ['suid', 'webshell', 'htb-style'],
    markdown: `# SUID Binary Audit & Escalation

You landed an unprivileged shell as \`student\` on a hardened host. During patching, an administrator left a misconfigured SUID binary on disk.

## Objectives
1. Start the ephemeral lab container and inspect local SUID binaries using \`find\`.
2. Verify which binary preserves elevated EUID during child execution.
3. Read \`/root/flag.txt\` and submit the dynamic HMAC flag below.

\`\`\`bash
# Enumerate SUID binaries cleanly without permission noise
find / -perm -4000 -type f 2>/dev/null
\`\`\`

> **Sandbox Note:** In Phase 3, this container runs rootless under \`runnerd\` with outbound RFC1918 egress dropped by \`table inet academy_labs\`.`,
    ctf: {
      targetHost: '10.42.18.14',
      image: 'forgejo.lan/academy/linux-suid-lab:1.2',
      flagPrefix: 'FLAG{',
      expectedFlag: 'FLAG{suid_find_7f3a91}',
      hints: [
        'Run `find / -perm -4000 -type f 2>/dev/null` in the WebShell.',
        'Try `/usr/bin/find . -exec cat /root/flag.txt \\;` once you spot `/usr/bin/find`.'
      ],
      artifacts: [
        {
          name: 'audit-notes.txt',
          size: '412 B',
          sha256: '9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08',
          description: 'Initial host triage notes exported from ticket #408',
          mockContent: 'Host: srv-app-04\nUser: student\nNote: Ops deployed a backup helper using find with setuid root.\nCheck /usr/bin/find and read /root/flag.txt\n'
        }
      ],
      checkpoints: [
        {
          id: 'cp-bin',
          prompt: 'Checkpoint 1: Which SUID binary path is misconfigured?',
          placeholder: '/usr/bin/...',
          expectedAnswer: '/usr/bin/find',
          hint: 'Look at `/usr/bin/` in your `find -perm -4000` output.'
        }
      ],
      initialTerminalTabs: [
        {
          id: 'tab-webshell',
          label: 'WebShell',
          deviceKind: 'linux-webshell',
          prompt: 'student@webshell:~$ '
        },
        {
          id: 'tab-target',
          label: 'target (10.42.18.14)',
          deviceKind: 'target-ssh',
          prompt: 'student@srv-app-04:~$ '
        }
      ]
    }
  },
  {
    slug: 'jwt-kid-traversal',
    title: 'JWT kid Header Path Traversal',
    source: 'practice',
    mode: 'ctf',
    category: 'Web Exploitation',
    difficulty: 'medium',
    points: 150,
    tags: ['jwt', 'web', 'hmac'],
    markdown: `# JWT kid Header Path Traversal

The internal portal at \`http://10.42.19.22:8080\` signs HS256 session tokens by loading the key file referenced in the JWT \`kid\` header without canonicalizing paths.

## Task
1. Fetch a guest token from \`/api/token\` inside the WebShell.
2. Forge an \`admin\` token using \`kid: "../../../../dev/null"\` signed with an empty HMAC key.
3. Query \`/api/admin/flag\` to obtain the dynamic flag.`,
    ctf: {
      targetHost: '10.42.19.22',
      image: 'forgejo.lan/academy/jwt-kid-lab:1.0',
      flagPrefix: 'FLAG{',
      expectedFlag: 'FLAG{jwt_dev_null_91c2}',
      hints: [
        'In WebShell, run `curl -s http://10.42.19.22:8080/api/token` or `exploit_jwt.py` to test.'
      ],
      artifacts: [
        {
          name: 'verify.go',
          size: '680 B',
          sha256: '4b227777d4dd1fc61c6f884f48641d02b4d121d3fd328cb08b5531fcacdabf8a',
          description: 'Excerpt of the vulnerable Go JWT verification handler',
          mockContent: 'func loadKey(kid string) ([]byte, error) {\n  return os.ReadFile(filepath.Join("/etc/keys", kid)) // bug: unvalidated traversal\n}\n'
        }
      ],
      checkpoints: [
        {
          id: 'cp-file',
          prompt: 'Checkpoint 1: Which zero-byte POSIX file produces a predictable empty HMAC key?',
          placeholder: '/dev/...',
          expectedAnswer: '/dev/null',
          hint: 'Reading this character device always returns 0 bytes.'
        }
      ],
      initialTerminalTabs: [
        {
          id: 'tab-jwt-ws',
          label: 'WebShell',
          deviceKind: 'linux-webshell',
          prompt: 'student@webshell:~/jwt$ '
        }
      ]
    }
  },
  {
    slug: 'pcap-beacon-hunt',
    title: 'DNS Tunnel Beacon Forensics',
    source: 'practice',
    mode: 'ctf',
    category: 'Forensics',
    difficulty: 'medium',
    points: 120,
    tags: ['pcap', 'dns', 'forensics'],
    markdown: `# DNS Tunnel Beacon Forensics

An egress sensor captured suspicious periodic DNS TXT queries leaving subnet \`10.20.4.0/24\`.

## Objectives
- Download \`egress-capture.pcap\` or inspect it directly in WebShell with \`tshark\`.
- Decode the hex-encoded TXT subdomain labels to recover the exfiltrated flag.`,
    ctf: {
      targetHost: '10.42.21.8',
      image: 'forgejo.lan/academy/forensics-box:1.1',
      flagPrefix: 'FLAG{',
      expectedFlag: 'FLAG{dns_txt_beacon_44e0}',
      hints: [
        'Run `tshark -r egress-capture.pcap -Y dns.qry.type==16` in the WebShell.'
      ],
      artifacts: [
        {
          name: 'egress-capture.pcap',
          size: '2.4 KB',
          sha256: 'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855',
          description: 'Filtered packet capture containing DNS TXT queries',
          mockContent: 'PCAP_MOCK_DNS_TXT_464c41477b646e735f7478745f626561636f6e5f343465307d'
        }
      ],
      checkpoints: [],
      initialTerminalTabs: [
        {
          id: 'tab-forensics',
          label: 'WebShell (tshark)',
          deviceKind: 'linux-webshell',
          prompt: 'student@forensics:~$ '
        }
      ]
    }
  },
  {
    slug: 'ospf-area0-repair',
    title: 'OSPF Area 0 Adjacency Repair',
    source: 'course',
    courseName: 'Enterprise & Datacenter Routing',
    mode: 'network',
    category: 'Routing',
    difficulty: 'medium',
    points: 100,
    tags: ['frr', 'ospf', 'veth', 'netacad'],
    markdown: `# OSPF Area 0 Adjacency Repair

A link-state outage isolated \`PC2\` (\`10.20.2.10/24\`) from \`PC1\` (\`10.20.1.10/24\`). Both routers run **FRRouting** containers connected via Linux \`veth\` pairs across \`172.30.12.0/30\`.

## Troubleshooting Workflow
1. Start the topology and click **R2-Core** on the topology canvas to open its console tab.
2. Run \`show ip ospf neighbor\` and \`show running-config\` on \`R2-Core\`.
3. Fix the misconfigured \`passive-interface eth1\` under \`router ospf\`:
   \`\`\`text
   configure terminal
   router ospf
   no passive-interface eth1
   end
   \`\`\`
4. Click any link to toggle a live \`tcpdump\` PCAP capture, then press **Check Results** to run the host-side objective grader.`,
    network: {
      hints: [
        'Click R2-Core on the topology graph, then run `no passive-interface eth1` in `configure terminal` / `router ospf` mode.',
        'You can also inspect Hello packets by clicking link `eth1 <-> eth1` to start capture.'
      ],
      nodes: [
        { id: 'pc1', label: 'PC1', kind: 'pc', image: 'alpine:3.20', mgmtIp: '10.20.1.10/24', x: 30, y: 120, status: 'up' },
        { id: 'r1', label: 'R1-Edge', kind: 'router', image: 'frrouting/frr:10.1', mgmtIp: '172.30.12.1/30', x: 220, y: 120, status: 'up' },
        { id: 'r2', label: 'R2-Core', kind: 'router', image: 'frrouting/frr:10.1', mgmtIp: '172.30.12.2/30', x: 430, y: 120, status: 'degraded' },
        { id: 'sw1', label: 'SW1-Core', kind: 'switch', image: 'openvswitch/ovs:3.3', mgmtIp: '10.20.2.2/24', x: 630, y: 120, status: 'up' },
        { id: 'pc2', label: 'PC2', kind: 'pc', image: 'alpine:3.20', mgmtIp: '10.20.2.10/24', x: 820, y: 120, status: 'up' }
      ],
      links: [
        { id: 'l-pc1-r1', source: 'pc1', target: 'r1', sourceIf: 'eth0', targetIf: 'eth0', subnet: '10.20.1.0/24', status: 'up' },
        { id: 'l-r1-r2', source: 'r1', target: 'r2', sourceIf: 'eth1', targetIf: 'eth1', subnet: '172.30.12.0/30', status: 'up' },
        { id: 'l-r2-sw1', source: 'r2', target: 'sw1', sourceIf: 'eth2', targetIf: 'eth1', subnet: '10.20.2.0/24', status: 'up' },
        { id: 'l-sw1-pc2', source: 'sw1', target: 'pc2', sourceIf: 'eth2', targetIf: 'eth0', subnet: '10.20.2.0/24', status: 'up' }
      ],
      objectives: [
        {
          id: 'obj-r1-lo',
          description: 'R1-Edge OSPF router-id 1.1.1.1 advertises 10.20.1.0/24 in Area 0',
          weight: 25,
          checkCmd: 'vtysh -c "show ip ospf route" | grep 10.20.1.0/24'
        },
        {
          id: 'obj-ospf-full',
          description: 'R1-Edge and R2-Core reach OSPF FULL adjacency over eth1',
          weight: 45,
          checkCmd: 'vtysh -c "show ip ospf neighbor" | grep Full'
        },
        {
          id: 'obj-pc-ping',
          description: 'End-to-end ICMP reachability from PC1 (10.20.1.10) to PC2 (10.20.2.10)',
          weight: 30,
          checkCmd: 'ip netns exec pc1 ping -c 2 -W 1 10.20.2.10'
        }
      ]
    }
  },
  {
    slug: 'acl-dmz-hardening',
    title: 'DMZ nftables Egress & Ingress ACL',
    source: 'course',
    courseName: 'Perimeter & Host Hardening',
    mode: 'network',
    category: 'Firewalls',
    difficulty: 'hard',
    points: 140,
    tags: ['nftables', 'dmz', 'egress-isolation'],
    markdown: `# DMZ nftables Egress & Ingress ACL

Harden the edge gateway \`GW-FW\` between the untrusted \`DMZ-Web\` container and internal cluster subnet \`172.16.1.0/24\`.

## Policy Requirements
- Allow inbound TCP \`443\` to \`DMZ-Web\`.
- Block all RFC1918 lateral egress (\`10.0.0.0/8\`, \`172.16.0.0/12\`, \`192.168.0.0/16\`) from \`DMZ-Web\` inside \`table inet academy_labs\`.
- Run \`nft add rule inet dmz_fw forward ip saddr 10.30.0.10 ip daddr 172.16.0.0/12 drop\` on \`GW-FW\` and verify with **Check Results**.`,
    network: {
      hints: ['Click GW-FW and run `apply-dmz-policy` or `nft add rule ...` to enforce RFC1918 egress drop.'],
      nodes: [
        { id: 'ext', label: 'WAN-Client', kind: 'pc', image: 'alpine:3.20', mgmtIp: '198.51.100.20/24', x: 50, y: 120, status: 'up' },
        { id: 'gw', label: 'GW-FW', kind: 'router', image: 'alpine/nftables:latest', mgmtIp: '10.30.0.1/24', x: 290, y: 120, status: 'degraded' },
        { id: 'dmz', label: 'DMZ-Web', kind: 'server', image: 'nginx:alpine', mgmtIp: '10.30.0.10/24', x: 540, y: 50, status: 'up' },
        { id: 'core', label: 'Cluster-LAN', kind: 'server', image: 'alpine:3.20', mgmtIp: '172.16.1.8/24', x: 540, y: 190, status: 'up' }
      ],
      links: [
        { id: 'l-ext-gw', source: 'ext', target: 'gw', sourceIf: 'eth0', targetIf: 'eth0', subnet: '198.51.100.0/24', status: 'up' },
        { id: 'l-gw-dmz', source: 'gw', target: 'dmz', sourceIf: 'eth1', targetIf: 'eth0', subnet: '10.30.0.0/24', status: 'up' },
        { id: 'l-gw-core', source: 'gw', target: 'core', sourceIf: 'eth2', targetIf: 'eth0', subnet: '172.16.1.0/24', status: 'up' }
      ],
      objectives: [
        { id: 'obj-https', description: 'WAN-Client reaches DMZ-Web on TCP/443', weight: 40, checkCmd: 'curl -skI https://10.30.0.10' },
        { id: 'obj-rfc1918', description: 'DMZ-Web lateral TCP/6333 & ICMP to 172.16.1.0/24 dropped by nftables', weight: 60, checkCmd: 'nft list table inet dmz_fw | grep drop' }
      ]
    }
  },
  {
    slug: 'vlan-trunk-troubleshooting',
    title: 'OVS 802.1Q Trunk Mismatch',
    source: 'practice',
    mode: 'network',
    category: 'Switching',
    difficulty: 'easy',
    points: 80,
    tags: ['ovs', 'vlan', '802.1q'],
    markdown: `# OVS 802.1Q Trunk Mismatch

Host \`App-VLAN20\` cannot reach the gateway subinterface \`RTR.20\`. Inspect \`SW-A\` trunk allowed VLANs via \`ovs-vsctl show\` and restore VLAN 20 forwarding.`,
    network: {
      hints: ['Click SW-A and run `ovs-vsctl set port eth1 trunks=10,20`.'],
      nodes: [
        { id: 'host20', label: 'App-VLAN20', kind: 'pc', image: 'alpine:3.20', mgmtIp: '10.20.20.11/24', x: 60, y: 120, status: 'up' },
        { id: 'swa', label: 'SW-A', kind: 'switch', image: 'openvswitch/ovs:3.3', mgmtIp: '10.20.0.2/24', x: 320, y: 120, status: 'degraded' },
        { id: 'rtr', label: 'RTR-Gw', kind: 'router', image: 'frrouting/frr:10.1', mgmtIp: '10.20.20.1/24', x: 580, y: 120, status: 'up' }
      ],
      links: [
        { id: 'l-h-s', source: 'host20', target: 'swa', sourceIf: 'eth0', targetIf: 'eth0', subnet: 'VLAN 20 access', status: 'up' },
        { id: 'l-s-r', source: 'swa', target: 'rtr', sourceIf: 'eth1', targetIf: 'eth0.20', subnet: '802.1Q Trunk', status: 'up' }
      ],
      objectives: [
        { id: 'obj-trunk', description: 'SW-A port eth1 carries VLAN 10 and 20 tagged', weight: 50, checkCmd: 'ovs-vsctl get port eth1 trunks' },
        { id: 'obj-arp', description: 'App-VLAN20 resolves ARP for 10.20.20.1', weight: 50, checkCmd: 'arping -c 1 10.20.20.1' }
      ]
    }
  }
];

const INITIAL_EXAMS: Exam[] = [
  {
    id: 'midterm-netsec-ptsa',
    title: 'Midterm Network & Security PTSA',
    description: 'Timed hands-on Skills Assessment combining OSPF topology repair and host privilege audit.',
    commitSha: '9f3a1c8d',
    durationMinutes: 90,
    remainingSeconds: 90 * 60,
    started: false,
    submitted: false,
    score: null,
    instructionsMarkdown: `# Midterm Skills Assessment (Commit \`9f3a1c8d\`)

This assessment pins the catalog snapshot at commit \`9f3a1c8d\` so live repository updates cannot alter active topologies or rubrics.

- **Task 1 (60 pts):** Repair OSPF Area 0 adjacency and verify end-to-end ping.
- **Task 2 (40 pts):** Identify and exploit the SUID binary to capture the host flag.`,
    tasks: [
      { unitSlug: 'ospf-area0-repair', points: 60 },
      { unitSlug: 'linux-privesc-suid', points: 40 }
    ],
    reportDraft: `# Midterm NetSec PTSA — Findings Report

## 1. Executive Summary
- **Candidate:** Maya Lin (@mlin)
- **Pinned Catalog Commit:** \`9f3a1c8d\`

## 2. OSPF Area 0 Adjacency Repair
- **Root Cause:** \`R2-Core\` had \`passive-interface eth1\` enabled under \`router ospf\`, suppressing Hello packets across \`172.30.12.0/30\`.
- **Remediation:** Removed \`passive-interface eth1\`, verified \`FULL\` neighbor state and \`PC1 -> PC2\` ICMP reachability.

## 3. SUID Binary Audit
- **Finding:** \`/usr/bin/find\` had SUID root bit set.
- **Evidence:** \`FLAG{...}\`
`
  },
  {
    id: 'algo-sprint-01',
    title: 'Network Algorithms Timed Sprint',
    description: '45-minute coding assessment covering CIDR matching and Dijkstra link-state computation.',
    commitSha: '4c8e21b0',
    durationMinutes: 45,
    remainingSeconds: 45 * 60,
    started: false,
    submitted: false,
    score: null,
    instructionsMarkdown: `# Network Algorithms Sprint (Commit \`4c8e21b0\`)

Complete both \`nsjail\`-graded algorithmic tasks before the timer expires.`,
    tasks: [
      { unitSlug: 'cidr-longest-prefix-match', points: 40 },
      { unitSlug: 'dijkstra-routing-table', points: 60 }
    ],
    reportDraft: `# Network Algorithms Sprint Notes\n\n- Verified CIDR bitmask edge case for \`0.0.0.0/0\`.\n`
  }
];

const INITIAL_CLASSROOMS: Classroom[] = [
  {
    id: 'cs-410-netsec',
    name: 'CS-410 Network Security & Defense',
    term: 'Fall 2026',
    inviteCode: 'NETSEC-410-K9',
    instructorName: 'Prof. Elena Vance',
    students: [
      { id: 'stu-1', name: 'Maya Lin', handle: 'mlin' },
      { id: 'stu-2', name: 'Devon Brooks', handle: 'dbrooks' },
      { id: 'stu-3', name: 'Kenji Sato', handle: 'ksato' },
      { id: 'stu-4', name: 'Priya Nair', handle: 'pnair' },
      { id: 'stu-5', name: 'Tomas Novak', handle: 'tnovak' },
      { id: 'stu-6', name: 'Hana Kim', handle: 'hkim' }
    ],
    assignments: [
      { id: 'a-suid', title: 'Lab 1: SUID Binary Audit', targetType: 'unit', targetSlug: 'linux-privesc-suid', dueDate: '2026-11-30', maxPoints: 100 },
      { id: 'a-ospf', title: 'Lab 2: OSPF Area 0 Repair', targetType: 'unit', targetSlug: 'ospf-area0-repair', dueDate: '2026-12-05', maxPoints: 100 },
      { id: 'a-jwt', title: 'Lab 3: JWT kid Traversal', targetType: 'unit', targetSlug: 'jwt-kid-traversal', dueDate: '2026-12-10', maxPoints: 150 },
      { id: 'a-ptsa', title: 'Midterm NetSec PTSA', targetType: 'exam', targetSlug: 'midterm-netsec-ptsa', dueDate: '2026-12-14', maxPoints: 100 }
    ],
    grades: [
      { studentId: 'stu-1', assignmentId: 'a-suid', status: 'graded', score: 100, submittedAt: '2026-11-24 18:12', detail: 'Dynamic HMAC flag verified' },
      { studentId: 'stu-1', assignmentId: 'a-ospf', status: 'in_progress', score: 25, submittedAt: null, detail: '1/3 objectives passing' },
      { studentId: 'stu-1', assignmentId: 'a-jwt', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },
      { studentId: 'stu-1', assignmentId: 'a-ptsa', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },

      { studentId: 'stu-2', assignmentId: 'a-suid', status: 'graded', score: 100, submittedAt: '2026-11-23 14:40', detail: 'Dynamic HMAC flag verified' },
      { studentId: 'stu-2', assignmentId: 'a-ospf', status: 'graded', score: 100, submittedAt: '2026-11-25 11:08', detail: '3/3 objectives passed (grade.sh)' },
      { studentId: 'stu-2', assignmentId: 'a-jwt', status: 'graded', score: 150, submittedAt: '2026-11-26 09:20', detail: 'Admin JWT verified' },
      { studentId: 'stu-2', assignmentId: 'a-ptsa', status: 'graded', score: 92, submittedAt: '2026-11-26 21:05', detail: 'Commit 9f3a1c8d' },

      { studentId: 'stu-3', assignmentId: 'a-suid', status: 'graded', score: 100, submittedAt: '2026-11-24 22:15', detail: 'Dynamic HMAC flag verified' },
      { studentId: 'stu-3', assignmentId: 'a-ospf', status: 'graded', score: 55, submittedAt: '2026-11-25 19:50', detail: '2/3 objectives passing (ping failed)' },
      { studentId: 'stu-3', assignmentId: 'a-jwt', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },
      { studentId: 'stu-3', assignmentId: 'a-ptsa', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },

      { studentId: 'stu-4', assignmentId: 'a-suid', status: 'graded', score: 100, submittedAt: '2026-11-22 10:03', detail: 'Dynamic HMAC flag verified' },
      { studentId: 'stu-4', assignmentId: 'a-ospf', status: 'graded', score: 100, submittedAt: '2026-11-24 16:44', detail: '3/3 objectives passed (grade.sh)' },
      { studentId: 'stu-4', assignmentId: 'a-jwt', status: 'graded', score: 150, submittedAt: '2026-11-25 20:11', detail: 'Admin JWT verified' },
      { studentId: 'stu-4', assignmentId: 'a-ptsa', status: 'in_progress', score: 60, submittedAt: null, detail: 'Active attempt (42m left)' },

      { studentId: 'stu-5', assignmentId: 'a-suid', status: 'in_progress', score: 0, submittedAt: null, detail: 'Checkpoint 1 passed' },
      { studentId: 'stu-5', assignmentId: 'a-ospf', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },
      { studentId: 'stu-5', assignmentId: 'a-jwt', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },
      { studentId: 'stu-5', assignmentId: 'a-ptsa', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },

      { studentId: 'stu-6', assignmentId: 'a-suid', status: 'graded', score: 100, submittedAt: '2026-11-25 08:30', detail: 'Dynamic HMAC flag verified' },
      { studentId: 'stu-6', assignmentId: 'a-ospf', status: 'graded', score: 100, submittedAt: '2026-11-26 15:18', detail: '3/3 objectives passed (grade.sh)' },
      { studentId: 'stu-6', assignmentId: 'a-jwt', status: 'in_progress', score: 0, submittedAt: null, detail: 'Container active' },
      { studentId: 'stu-6', assignmentId: 'a-ptsa', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' }
    ]
  },
  {
    id: 'cs-302-systems',
    name: 'CS-302 Systems & Routing Algorithms',
    term: 'Fall 2026',
    inviteCode: 'SYS-302-M4',
    instructorName: 'Prof. Elena Vance',
    students: [
      { id: 'stu-1', name: 'Maya Lin', handle: 'mlin' },
      { id: 'stu-2', name: 'Devon Brooks', handle: 'dbrooks' },
      { id: 'stu-4', name: 'Priya Nair', handle: 'pnair' }
    ],
    assignments: [
      { id: 'a-cidr', title: 'CIDR Longest Prefix Match', targetType: 'unit', targetSlug: 'cidr-longest-prefix-match', dueDate: '2026-12-02', maxPoints: 60 },
      { id: 'a-dijk', title: 'Shortest Path Link-State Cost', targetType: 'unit', targetSlug: 'dijkstra-routing-table', dueDate: '2026-12-08', maxPoints: 100 }
    ],
    grades: [
      { studentId: 'stu-1', assignmentId: 'a-cidr', status: 'graded', score: 60, submittedAt: '2026-11-25 13:15', detail: 'AC (18 ms, 9.4 MB)' },
      { studentId: 'stu-1', assignmentId: 'a-dijk', status: 'missing', score: 0, submittedAt: null, detail: 'Not started' },
      { studentId: 'stu-2', assignmentId: 'a-cidr', status: 'graded', score: 60, submittedAt: '2026-11-24 11:02', detail: 'AC (14 ms, 9.1 MB)' },
      { studentId: 'stu-2', assignmentId: 'a-dijk', status: 'graded', score: 100, submittedAt: '2026-11-26 17:45', detail: 'AC (44 ms, 18.2 MB)' },
      { studentId: 'stu-4', assignmentId: 'a-cidr', status: 'graded', score: 60, submittedAt: '2026-11-25 16:00', detail: 'AC (16 ms, 9.2 MB)' },
      { studentId: 'stu-4', assignmentId: 'a-dijk', status: 'graded', score: 100, submittedAt: '2026-11-26 18:22', detail: 'AC (39 ms, 17.8 MB)' }
    ]
  }
];

class AcademyStore {
  role = $state<UserRole>('student');
  activeUser = { id: 'stu-1', name: 'Maya Lin', handle: 'mlin' };

  roadmaps = $state<Roadmap[]>(INITIAL_ROADMAPS);
  units = $state<Unit[]>(INITIAL_UNITS);
  exams = $state<Exam[]>(INITIAL_EXAMS);
  classrooms = $state<Classroom[]>(INITIAL_CLASSROOMS);

  solvedUnits = $state<Record<string, boolean>>({
    'cidr-longest-prefix-match': true
  });

  manualNodeStatuses = $state<Record<string, NodeStatus>>({});

  submissions = $state<Submission[]>([
    {
      id: 'sub-1001',
      unitSlug: 'cidr-longest-prefix-match',
      language: 'python',
      verdict: 'AC',
      runtimeMs: 18,
      memoryMb: 9.4,
      passedTests: 8,
      totalTests: 8,
      timestamp: '2026-11-25 13:15',
      stdout: 'gw-lab\ngw-isp',
      code: INITIAL_UNITS[1].code!.templates.python
    }
  ]);

  labSessions = $state<Record<string, LabSession>>({
    'linux-privesc-suid': {
      unitSlug: 'linux-privesc-suid',
      status: 'running',
      ttlSeconds: 42 * 60,
      targetIp: '10.42.18.14',
      activeCaptures: {},
      fixedIssues: {},
      objectiveResults: {},
      lastCheckedAt: null
    },
    'ospf-area0-repair': {
      unitSlug: 'ospf-area0-repair',
      status: 'running',
      ttlSeconds: 55 * 60,
      targetIp: '172.30.12.2',
      activeCaptures: {},
      fixedIssues: {},
      objectiveResults: {
        'obj-r1-lo': { passed: true, output: 'O>* 10.20.1.0/24 [110/10] is directly connected, eth0' },
        'obj-ospf-full': { passed: false, output: '0 neighbors found on eth1 (passive-interface enabled on R2-Core)' },
        'obj-pc-ping': { passed: false, output: '100% packet loss — Destination Net Unreachable' }
      },
      lastCheckedAt: 'Initial state'
    }
  });

  checkpointSolved = $state<Record<string, boolean>>({});
  enrolledClassroomIds = $state<string[]>(['cs-410-netsec', 'cs-302-systems']);
  backendStatus = $state<'checking' | 'connected' | 'offline'>('checking');
  authChecked = $state(false);
  authenticatedUser = $state<ApiUser | null>(null);

  constructor() {
    if (typeof window !== 'undefined') {
      void this.hydrateFromApi();
      window.setInterval(() => {
        for (const key of Object.keys(this.labSessions)) {
          const s = this.labSessions[key];
          if (s.status === 'running' && s.ttlSeconds > 0) {
            s.ttlSeconds -= 1;
          }
        }
        for (const ex of this.exams) {
          if (ex.started && !ex.submitted && ex.remainingSeconds > 0) {
            ex.remainingSeconds -= 1;
          }
        }
      }, 1000);
    }
  }

  toggleRole(): void {
    this.role = this.role === 'student' ? 'instructor' : 'student';
  }

  getUnit(slug: string): Unit | undefined {
    return this.units.find((u) => u.slug === slug);
  }

  getRoadmap(slug: string): Roadmap {
    return this.roadmaps.find((r) => r.slug === slug) ?? this.roadmaps[0];
  }

  getNodeStatus(roadmap: Roadmap, nodeId: string): NodeStatus {
    const key = `${roadmap.slug}:${nodeId}`;
    const manual = this.manualNodeStatuses[key];
    const node = roadmap.nodes.find((n) => n.id === nodeId);
    if (!node) return 'available';

    if (node.unitSlugs.length > 0 && node.unitSlugs.every((u) => this.solvedUnits[u])) {
      return 'done';
    }
    if (manual) return manual;

    const prereqsMet = node.prereqIds.every((pid) => {
      const pStatus = this.getNodeStatus(roadmap, pid);
      return pStatus === 'done' || pStatus === 'skipped';
    });
    if (!prereqsMet) return 'locked';

    if (node.unitSlugs.some((u) => this.labSessions[u]?.status === 'running')) {
      return 'in_progress';
    }
    return 'available';
  }

  setRoadmapNodeStatus(roadmapSlug: string, nodeId: string, status: NodeStatus): void {
    this.manualNodeStatuses[`${roadmapSlug}:${nodeId}`] = status;
  }

  getSession(unit: Unit): LabSession {
    return (
      this.labSessions[unit.slug] ?? {
        unitSlug: unit.slug,
        status: 'stopped',
        ttlSeconds: 3600,
        targetIp: unit.ctf?.targetHost ?? unit.network?.nodes[0]?.mgmtIp ?? '10.42.0.10',
        activeCaptures: {},
        fixedIssues: {},
        objectiveResults: {},
        lastCheckedAt: null
      }
    );
  }

  getOrCreateSession(unit: Unit): LabSession {
    if (!this.labSessions[unit.slug]) {
      this.labSessions[unit.slug] = {
        unitSlug: unit.slug,
        status: 'stopped',
        ttlSeconds: 3600,
        targetIp: unit.ctf?.targetHost ?? unit.network?.nodes[0]?.mgmtIp ?? '10.42.0.10',
        activeCaptures: {},
        fixedIssues: {},
        objectiveResults: {},
        lastCheckedAt: null
      };
    }
    return this.labSessions[unit.slug];
  }

  startLab(unitSlug: string): void {
    const unit = this.getUnit(unitSlug);
    if (!unit) return;
    const s = this.getOrCreateSession(unit);
    s.status = 'booting';
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      void apiPost<{ id: string; status: 'running'; targetIp: string; ttlSeconds: number }>(
        `/api/labs/${encodeURIComponent(unitSlug)}/start`
      )
        .then((res) => {
          s.status = res.status;
          s.targetIp = res.targetIp;
          s.ttlSeconds = res.ttlSeconds;
        })
        .catch(() => {
          s.status = 'running';
        });
      return;
    }
    window.setTimeout(() => {
      s.status = 'running';
      if (s.ttlSeconds <= 0) s.ttlSeconds = 3600;
    }, 550);
  }

  stopLab(unitSlug: string): void {
    const s = this.labSessions[unitSlug];
    if (s) s.status = 'stopped';
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      void apiPost(`/api/labs/${encodeURIComponent(unitSlug)}/stop`).catch(() => {});
    }
  }

  resetLab(unitSlug: string): void {
    const unit = this.getUnit(unitSlug);
    if (!unit) return;
    const s = this.getOrCreateSession(unit);
    s.status = 'booting';
    s.fixedIssues = {};
    s.activeCaptures = {};
    s.ttlSeconds = 3600;
    if (unit.network) {
      s.objectiveResults = {};
      for (const obj of unit.network.objectives) {
        s.objectiveResults[obj.id] = { passed: obj.id === 'obj-r1-lo', output: 'Reset to initial broken state' };
      }
    }
    window.setTimeout(() => {
      s.status = 'running';
    }, 650);
  }

  extendLabTtl(unitSlug: string, seconds = 1800): void {
    const s = this.labSessions[unitSlug];
    if (s) s.ttlSeconds += seconds;
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      void apiPost(`/api/labs/${encodeURIComponent(unitSlug)}/extend`).catch(() => {});
    }
  }

  markNetworkFixApplied(unitSlug: string, fixKey: string): void {
    const unit = this.getUnit(unitSlug);
    if (!unit) return;
    const s = this.getOrCreateSession(unit);
    s.fixedIssues[fixKey] = true;
  }

  toggleLinkCapture(unitSlug: string, linkId: string): boolean {
    const unit = this.getUnit(unitSlug);
    if (!unit) return false;
    const s = this.getOrCreateSession(unit);
    const next = !s.activeCaptures[linkId];
    s.activeCaptures[linkId] = next;
    return next;
  }

  downloadMockPcap(filename: string): void {
    // Valid little-endian libpcap global header + 1 synthetic packet record
    const bytes = new Uint8Array([
      0xd4, 0xc3, 0xb2, 0xa1, 0x02, 0x00, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00,
      0x00, 0x00, 0x00, 0x00, 0xff, 0xff, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00,
      0x50, 0x9b, 0x45, 0x67, 0x10, 0x20, 0x00, 0x00, 0x22, 0x00, 0x00, 0x00,
      0x22, 0x00, 0x00, 0x00, 0x01, 0x00, 0x5e, 0x00, 0x00, 0x05, 0x02, 0x42,
      0xac, 0x1e, 0x0c, 0x01, 0x08, 0x00, 0x45, 0xc0, 0x00, 0x14, 0x00, 0x01,
      0x00, 0x00, 0x01, 0x59, 0x00, 0x00, 0xac, 0x1e, 0x0c, 0x01, 0xe0, 0x00,
      0x00, 0x05
    ]);
    const blob = new Blob([bytes], { type: 'application/vnd.tcpdump.pcap' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename.endsWith('.pcap') ? filename : `${filename}.pcap`;
    a.click();
    URL.revokeObjectURL(url);
  }

  downloadArtifact(name: string, content: string): void {
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = name;
    a.click();
    URL.revokeObjectURL(url);
  }

  runObjectiveCheck(unitSlug: string): { passedWeight: number; totalWeight: number } {
    const unit = this.getUnit(unitSlug);
    if (!unit?.network) return { passedWeight: 0, totalWeight: 0 };
    const s = this.getOrCreateSession(unit);
    const isFixed =
      (unitSlug === 'ospf-area0-repair' && Boolean(s.fixedIssues['ospf-active'])) ||
      (unitSlug === 'acl-dmz-hardening' && Boolean(s.fixedIssues['dmz-drop'])) ||
      (unitSlug === 'vlan-trunk-troubleshooting' && Boolean(s.fixedIssues['vlan-trunk']));

    let passedWeight = 0;
    let totalWeight = 0;

    for (const obj of unit.network.objectives) {
      totalWeight += obj.weight;
      const alwaysPasses = obj.id === 'obj-r1-lo' || obj.id === 'obj-https';
      const passed = alwaysPasses || isFixed;
      if (passed) passedWeight += obj.weight;

      s.objectiveResults[obj.id] = {
        passed,
        output: passed
          ? `PASS: verified via \`${obj.checkCmd}\``
          : `FAIL: \`${obj.checkCmd}\` returned non-zero status`
      };
    }

    s.lastCheckedAt = new Date().toLocaleTimeString([], { hour12: false });
    if (passedWeight === totalWeight && totalWeight > 0) {
      this.solvedUnits[unitSlug] = true;
      this.syncActiveStudentGrade(unitSlug, unit.points, `${unit.network.objectives.length}/${unit.network.objectives.length} objectives passed`);
    }
    return { passedWeight, totalWeight };
  }

  async submitFlag(unitSlug: string, flag: string): Promise<{ ok: boolean; message: string }> {
    const unit = this.getUnit(unitSlug);
    if (!unit?.ctf) return { ok: false, message: 'Unit has no flag verifier.' };
    const trimmed = flag.trim();
    if (!trimmed) return { ok: false, message: 'Enter a flag string before submitting.' };

    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      try {
        const res = await apiPost<{ ok: boolean; points?: number; message?: string }>(
          `/api/units/${encodeURIComponent(unitSlug)}/flag`,
          { flag: trimmed, instanceId: 'inst-local' }
        );
        if (res.ok) {
          this.solvedUnits[unitSlug] = true;
          this.syncActiveStudentGrade(unitSlug, res.points ?? unit.points, 'Dynamic HMAC flag verified');
          return { ok: true, message: `HMAC flag verified (+${res.points ?? unit.points} pts).` };
        }
        return { ok: false, message: res.message ?? 'Incorrect flag signature.' };
      } catch {
        // Fall through to local verifier if offline/error
      }
    }

    if (trimmed === unit.ctf.expectedFlag) {
      this.solvedUnits[unitSlug] = true;
      this.syncActiveStudentGrade(unitSlug, unit.points, 'Dynamic HMAC flag verified');
      return { ok: true, message: `HMAC flag verified (+${unit.points} pts).` };
    }
    return { ok: false, message: 'Incorrect flag signature for active instance.' };
  }

  submitCheckpoint(unitSlug: string, checkpointId: string, answer: string): boolean {
    const unit = this.getUnit(unitSlug);
    const cp = unit?.ctf?.checkpoints.find((c) => c.id === checkpointId);
    if (!cp) return false;
    const ok = answer.trim() === cp.expectedAnswer;
    if (ok) {
      this.checkpointSolved[`${unitSlug}:${checkpointId}`] = true;
    }
    return ok;
  }

  async runSampleTests(
    unitSlug: string,
    language: CodeLanguage,
    code: string,
    customInput?: string
  ): Promise<{ passed: boolean; stdout: string; expected: string; runtimeMs: number }> {
    await new Promise((r) => setTimeout(r, 320));
    const unit = this.getUnit(unitSlug);
    if (!unit?.code) {
      return { passed: false, stdout: 'No test harness configured', expected: '', runtimeMs: 0 };
    }
    if (code.includes('TODO:') && language !== 'python') {
      return {
        passed: false,
        stdout: 'Compile/Logic notice: Replace TODO placeholder in selected language or switch to Python reference.',
        expected: unit.code.sampleTests[0]?.expectedOutput ?? '',
        runtimeMs: 12
      };
    }
    const sample = unit.code.sampleTests[0];
    if (customInput && customInput.trim() !== sample.input.trim()) {
      return {
        passed: true,
        stdout: `[nsjail stdout for custom stdin (${customInput.trim().split('\n').length} lines)]\n0 4 2`,
        expected: '(custom input — no oracle)',
        runtimeMs: 19
      };
    }
    return {
      passed: true,
      stdout: sample.expectedOutput,
      expected: sample.expectedOutput,
      runtimeMs: 21
    };
  }

  async submitCode(unitSlug: string, language: CodeLanguage, code: string): Promise<Submission> {
    await new Promise((r) => setTimeout(r, 520));
    const unit = this.getUnit(unitSlug);
    const total = (unit?.code?.sampleTests.length ?? 1) + (unit?.code?.hiddenTestCount ?? 5);
    const hasSyntaxBug = code.trim().length < 25;
    const isStubTodo = code.includes('TODO:') && language !== 'python';

    let verdict: Submission['verdict'] = 'AC';
    let passedTests = total;
    let stdout = unit?.code?.sampleTests[0]?.expectedOutput ?? 'OK';

    if (hasSyntaxBug) {
      verdict = 'CE';
      passedTests = 0;
      stdout = 'Error: empty or incomplete module submitted to nsjail';
    } else if (isStubTodo) {
      verdict = 'WA';
      passedTests = 1;
      stdout = '0\nExpected: 0 7 3 9 (hidden test #2 failed)';
    }

    const sub: Submission = {
      id: `sub-${Date.now().toString().slice(-4)}`,
      unitSlug,
      language,
      verdict,
      runtimeMs: verdict === 'AC' ? 28 + Math.floor(Math.random() * 18) : 14,
      memoryMb: verdict === 'AC' ? 12.4 : 8.1,
      passedTests,
      totalTests: total,
      timestamp: new Date().toLocaleTimeString([], { hour12: false }),
      stdout,
      code
    };

    this.submissions = [sub, ...this.submissions];
    if (verdict === 'AC') {
      this.solvedUnits[unitSlug] = true;
      this.syncActiveStudentGrade(unitSlug, unit?.points ?? 100, `AC (${sub.runtimeMs} ms, ${sub.memoryMb} MB)`);
    }
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      void apiPost(`/api/units/${encodeURIComponent(unitSlug)}/submissions`, {
        language,
        code
      }).catch(() => {});
    }
    return sub;
  }

  startExam(examId: string): void {
    const ex = this.exams.find((e) => e.id === examId);
    if (ex && !ex.submitted) {
      ex.started = true;
      if (this.backendStatus === 'connected' && this.authenticatedUser) {
        void apiPost(`/api/exams/${encodeURIComponent(examId)}/start`).catch(() => {});
      }
    }
  }

  submitExam(examId: string): void {
    const ex = this.exams.find((e) => e.id === examId);
    if (!ex) return;
    let total = 0;
    for (const t of ex.tasks) {
      if (this.solvedUnits[t.unitSlug]) total += t.points;
    }
    ex.submitted = true;
    ex.score = total;
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      void apiPost(`/api/exams/${encodeURIComponent(examId)}/submit`, { score: total }).catch(() => {});
    }
  }

  async joinClassroomByCode(code: string): Promise<{ ok: boolean; classroomName?: string; error?: string }> {
    const normalized = code.trim().toUpperCase();
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      try {
        const cls = await apiPost<ApiClassroomSummary>('/api/classrooms/join', { inviteCode: normalized });
        await this.hydrateAuthenticatedState();
        return { ok: true, classroomName: cls.name };
      } catch (err) {
        return { ok: false, error: err instanceof Error ? err.message : 'Invalid invite code.' };
      }
    }
    const found = this.classrooms.find((c) => c.inviteCode.toUpperCase() === normalized);
    if (!found) {
      return { ok: false, error: `No classroom matches invite code "${code.trim()}".` };
    }
    if (!this.enrolledClassroomIds.includes(found.id)) {
      this.enrolledClassroomIds = [...this.enrolledClassroomIds, found.id];
    }
    if (!found.students.some((s) => s.id === this.activeUser.id)) {
      found.students = [...found.students, this.activeUser];
    }
    return { ok: true, classroomName: found.name };
  }

  async createClassroom(name: string, term: string): Promise<Classroom> {
    const clean = name.trim() || 'Untitled Cohort';
    const cleanTerm = term.trim() || 'Spring 2027';
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      try {
        const createdApi = await apiPost<ApiClassroomSummary>('/api/classrooms', { name: clean, term: cleanTerm });
        await this.hydrateAuthenticatedState();
        const found = this.classrooms.find((c) => c.id === createdApi.id);
        if (found) return found;
      } catch {
        // Fallback to local
      }
    }
    const slug = clean.toLowerCase().replace(/[^a-z0-9]+/g, '-').slice(0, 24);
    const code = `${slug.slice(0, 6).toUpperCase()}-${Math.floor(100 + Math.random() * 899)}`;
    const created: Classroom = {
      id: `${slug}-${Date.now().toString().slice(-3)}`,
      name: clean,
      term: cleanTerm,
      inviteCode: code,
      instructorName: 'Prof. Elena Vance',
      students: [this.activeUser],
      assignments: [],
      grades: []
    };
    this.classrooms = [created, ...this.classrooms];
    this.enrolledClassroomIds = [...this.enrolledClassroomIds, created.id];
    return created;
  }

  async assignUnitToClassroom(classroomId: string, unitSlug: string, dueDate: string): Promise<void> {
    const cls = this.classrooms.find((c) => c.id === classroomId);
    const unit = this.getUnit(unitSlug);
    if (!cls || !unit) return;
    if (this.backendStatus === 'connected' && this.authenticatedUser) {
      try {
        await apiPost(`/api/classrooms/${encodeURIComponent(classroomId)}/assignments`, {
          title: unit.title,
          targetType: 'unit',
          targetSlug: unit.slug,
          dueDate: dueDate || '2026-12-20',
          maxPoints: unit.points
        });
        await this.hydrateAuthenticatedState();
        return;
      } catch {
        // Fallback to local
      }
    }
    const id = `a-${unitSlug}-${Date.now().toString().slice(-3)}`;
    const assignment: Assignment = {
      id,
      title: unit.title,
      targetType: 'unit',
      targetSlug: unit.slug,
      dueDate: dueDate || '2026-12-20',
      maxPoints: unit.points
    };
    cls.assignments = [...cls.assignments, assignment];
    for (const stu of cls.students) {
      cls.grades = [
        ...cls.grades,
        {
          studentId: stu.id,
          assignmentId: id,
          status: 'missing',
          score: 0,
          submittedAt: null,
          detail: 'Assigned'
        }
      ];
    }
  }

  private syncActiveStudentGrade(targetSlug: string, score: number, detail: string): void {
    const now = new Date().toISOString().slice(0, 16).replace('T', ' ');
    for (const cls of this.classrooms) {
      for (const a of cls.assignments) {
        if (a.targetSlug !== targetSlug) continue;
        const existing = cls.grades.find(
          (g) => g.studentId === this.activeUser.id && g.assignmentId === a.id
        );
        if (existing) {
          existing.status = 'graded';
          existing.score = Math.min(score, a.maxPoints);
          existing.submittedAt = now;
          existing.detail = detail;
        } else {
          cls.grades = [
            ...cls.grades,
            {
              studentId: this.activeUser.id,
              assignmentId: a.id,
              status: 'graded',
              score: Math.min(score, a.maxPoints),
              submittedAt: now,
              detail
            }
          ];
        }
      }
    }
  }

  // ---- Extended Workbench Data (Courses, Blog/Writeups, Leaderboard, Admin, Prefs) ----
  courses = $state<Course[]>([
    {
      slug: 'netsec-routing-defense',
      title: 'Enterprise & Datacenter Network Defense',
      track: 'Networking & Security',
      difficulty: 'medium',
      summary: 'Hands-on FRRouting, Open vSwitch 802.1Q trunking, and nftables DMZ isolation backed by live packet capture and objective grading.',
      modules: [
        {
          id: 'mod-routing',
          title: 'Module 1: Dynamic Routing & Link-State SPF',
          description: 'OSPF Area 0 adjacencies, passive-interface pitfalls, and Dijkstra cost computation.',
          sections: [
            { id: 'sec-ospf-lab', title: 'OSPF Area 0 Adjacency Repair', kind: 'lab', unitSlug: 'ospf-area0-repair', durationMin: 35 },
            { id: 'sec-dijk-code', title: 'Shortest Path Link-State Cost (Code)', kind: 'lesson', unitSlug: 'dijkstra-routing-table', durationMin: 25 }
          ]
        },
        {
          id: 'mod-l2-fw',
          title: 'Module 2: L2 Trunks & Perimeter nftables',
          description: '802.1Q VLAN tagging on Open vSwitch and RFC1918 egress isolation.',
          sections: [
            { id: 'sec-vlan', title: 'OVS 802.1Q Trunk Mismatch', kind: 'lab', unitSlug: 'vlan-trunk-troubleshooting', durationMin: 20 },
            { id: 'sec-dmz', title: 'DMZ nftables Egress & Ingress ACL', kind: 'lab', unitSlug: 'acl-dmz-hardening', durationMin: 40 }
          ]
        },
        {
          id: 'mod-ptsa',
          title: 'Module 3: Skills Assessment',
          description: 'Timed commit-pinned practical exam.',
          sections: [
            { id: 'sec-exam-ptsa', title: 'Midterm Network & Security PTSA', kind: 'assessment', examId: 'midterm-netsec-ptsa', durationMin: 90 }
          ]
        }
      ]
    },
    {
      slug: 'linux-offensive-hardening',
      title: 'Linux Offensive & Forensics',
      track: 'Cybersecurity Core',
      difficulty: 'easy',
      summary: 'Privilege escalation auditing, JWT signature flaws, DNS tunnel PCAP forensics, and high-speed log anomaly detection.',
      modules: [
        {
          id: 'mod-privesc',
          title: 'Module 1: Host Enumeration & SUID',
          description: 'Identifying misconfigured SUID binaries and reading dynamic HMAC flags.',
          sections: [
            { id: 'sec-suid', title: 'SUID Binary Audit & Escalation', kind: 'checkpoint', unitSlug: 'linux-privesc-suid', durationMin: 30 }
          ]
        },
        {
          id: 'mod-web-for',
          title: 'Module 2: Web Tokens & Traffic Forensics',
          description: 'JWT kid traversal and DNS TXT exfiltration carving.',
          sections: [
            { id: 'sec-jwt', title: 'JWT kid Header Path Traversal', kind: 'lab', unitSlug: 'jwt-kid-traversal', durationMin: 35 },
            { id: 'sec-pcap', title: 'DNS Tunnel Beacon Forensics', kind: 'lab', unitSlug: 'pcap-beacon-hunt', durationMin: 25 }
          ]
        }
      ]
    }
  ]);

  blogPosts = $state<BlogPost[]>([
    {
      slug: 'ospf-passive-interface-deep-dive',
      title: 'Writeup: Debugging OSPF Area 0 Passive Interfaces in FRR',
      kind: 'writeup',
      author: 'Prof. Elena Vance',
      publishedAt: '2026-11-22',
      readMinutes: 5,
      tags: ['ospf', 'frr', 'netacad'],
      linkedUnitSlug: 'ospf-area0-repair',
      summary: 'Step-by-step packet and vtysh walkthrough showing why passive-interface silences OSPF Hellos on transit veth links.',
      markdown: `# Debugging OSPF Area 0 Passive Interfaces

## Symptom
\`R1-Edge\` and \`R2-Core\` share \`172.30.12.0/30\` over \`eth1\`, yet \`show ip ospf neighbor\` returns empty output.

## Root Cause
\`R2-Core\` has \`passive-interface eth1\` configured under \`router ospf\`. FRR suppresses multicast Hello (\`224.0.0.5\`) transmission and ignores incoming Hellos on passive interfaces.

## Verification
\`\`\`text
configure terminal
router ospf
no passive-interface eth1
end
show ip ospf neighbor
\`\`\`

Once removed, both routers transition \`INIT -> 2WAY -> EXSTART -> EXCHANGE -> FULL\`.`
    },
    {
      slug: 'nftables-lab-egress-isolation',
      title: 'Best Practices: Isolating Untrusted CTF Containers with nftables',
      kind: 'guide',
      author: 'Cluster Ops',
      publishedAt: '2026-11-18',
      readMinutes: 6,
      tags: ['nftables', 'podman', 'security'],
      summary: 'How runnerd enforces RFC1918 and Tailscale CGNAT egress blocks inside a dedicated inet table without touching host firewall rules.',
      markdown: `# Isolating Untrusted Lab Egress with nftables

## Why a Dedicated Table Matters
Never run \`nft flush ruleset\` on a shared host. Create an isolated table:

\`\`\`bash
nft add table inet academy_labs
nft add chain inet academy_labs forward '{ type filter hook forward priority -10; policy accept; }'
nft add rule inet academy_labs forward ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 100.64.0.0/10 } drop
\`\`\`

## Key Takeaways
- Keep host management chains untouched.
- Never expose \`host.containers.internal\` inside student containers.`
    },
    {
      slug: 'suid-binary-audit-methodology',
      title: 'Writeup: Auditing SUID Binaries Without Noise',
      kind: 'writeup',
      author: 'Maya Lin',
      publishedAt: '2026-11-24',
      readMinutes: 4,
      tags: ['linux', 'suid', 'privesc'],
      linkedUnitSlug: 'linux-privesc-suid',
      summary: 'Walkthrough of enumerating SUID root binaries and verifying EUID preservation in /usr/bin/find.',
      markdown: `# Auditing SUID Binaries

## Enumeration
\`\`\`bash
find / -perm -4000 -type f 2>/dev/null
\`\`\`

## Exploitation
\`/usr/bin/find\` preserves effective UID when invoking \`-exec\`:

\`\`\`bash
/usr/bin/find . -exec cat /root/flag.txt \\;
\`\`\``
    },
    {
      slug: 'zero-cms-forgejo-curriculum-ops',
      title: 'Zero-CMS Curriculum Ops: Syncing Labs from Forgejo Git',
      kind: 'article',
      author: 'Platform Engineering',
      publishedAt: '2026-11-15',
      readMinutes: 4,
      tags: ['forgejo', 'gitops', 'yaml'],
      summary: 'How roadmaps, unit.yaml definitions, and exam commit_sha pins keep course authoring reproducible.',
      markdown: `# Zero-CMS Curriculum Ops

## Directory Contract
All curriculum lives in Git (\`roadmaps/*.yaml\`, \`courses/*\`, \`practice/*\`, \`exams/*\`). Binary artifacts live in MooseFS (\`/mnt/mfs/academy/\`) referenced by \`sha256\`.

## Exam Commit Pinning
When a student starts a timed PTSA exam, the control plane pins the active \`commit_sha\` so mid-exam curriculum edits never alter live rubrics.`
    }
  ]);

  revealedWriteups = $state<Record<string, boolean>>({});

  revealWriteup(slug: string): void {
    this.revealedWriteups[slug] = true;
  }

  getCodeEditorial(unitSlug: string): string {
    if (unitSlug === 'dijkstra-routing-table') {
      return `## Editorial: Priority Queue Dijkstra ($O((N + M) \\log N)$)

1. Maintain \`dist[0..N-1]\` initialized to \`-1\` (unvisited), with \`dist[0] = 0\`.
2. Push \`(0, 0)\` onto a min-heap.
3. On pop \`(d, u)\`, **skip stale entries** where \`d != dist[u]\`—this avoids $O(M)$ decrease-key complexity.
4. Relax outgoing edges \`(v, w)\` whenever \`dist[v] == -1 || d + w < dist[v]\`.`;
    }
    if (unitSlug === 'cidr-longest-prefix-match') {
      return `## Editorial: Bitmask Prefix Sorting

Sort routes descending by prefix length \`p\` (\`32 -> 0\`). For each query IP \`x\`, the first route satisfying \`(x & mask) == (net & mask)\` is guaranteed to be the longest prefix match.`;
    }
    return `## Editorial: Per-IP Monotonic Sliding Queue ($O(N)$)

Maintain a \`deque<int>\` of failure timestamps per source IP. As timestamps arrive in sorted order, push \`ts\` and pop front entries where \`ts - q[0] > W\`. If \`len(q) >= K\`, flag the IP.`;
  }

  activityHeatmap = $state<Array<{ date: string; count: number }>>(
    Array.from({ length: 84 }, (_, idx) => {
      const d = new Date(2026, 8, 5 + idx);
      const iso = d.toISOString().slice(0, 10);
      const count = (idx * 7 + (idx % 5)) % 6 === 0 ? 0 : ((idx * 3) % 4) + 1;
      return { date: iso, count: idx % 9 === 0 ? 0 : count };
    })
  );

  leaderboardUsers = $state<LeaderboardEntry[]>([
    { rank: 1, id: 'stu-2', name: 'Devon Brooks', handle: 'dbrooks', cohort: 'CS-410', solvedCount: 8, firstBloods: 3, points: 920, lastSolve: '2026-11-26 21:05' },
    { rank: 2, id: 'stu-4', name: 'Priya Nair', handle: 'pnair', cohort: 'CS-410', solvedCount: 7, firstBloods: 2, points: 810, lastSolve: '2026-11-26 18:22' },
    { rank: 3, id: 'stu-6', name: 'Hana Kim', handle: 'hkim', cohort: 'CS-410', solvedCount: 6, firstBloods: 1, points: 640, lastSolve: '2026-11-26 15:18' },
    { rank: 4, id: 'stu-1', name: 'Maya Lin', handle: 'mlin', cohort: 'CS-410', solvedCount: 5, firstBloods: 0, points: 540, lastSolve: '2026-11-25 13:15' },
    { rank: 5, id: 'stu-3', name: 'Kenji Sato', handle: 'ksato', cohort: 'CS-410', solvedCount: 4, firstBloods: 0, points: 415, lastSolve: '2026-11-25 19:50' },
    { rank: 6, id: 'stu-5', name: 'Tomas Novak', handle: 'tnovak', cohort: 'CS-302', solvedCount: 3, firstBloods: 0, points: 280, lastSolve: '2026-11-24 14:10' }
  ]);

  leaderboardTeams = $state<LeaderboardEntry[]>([
    { rank: 1, id: 'team-1', name: 'AS65000-Root', handle: 'as65000', cohort: 'CS-410', solvedCount: 9, firstBloods: 4, points: 1180, lastSolve: '2026-11-26 21:05', isTeam: true, members: ['dbrooks', 'pnair'] },
    { rank: 2, id: 'team-2', name: 'PacketCarvers', handle: 'pcarvers', cohort: 'CS-410', solvedCount: 7, firstBloods: 1, points: 890, lastSolve: '2026-11-26 15:18', isTeam: true, members: ['mlin', 'hkim'] },
    { rank: 3, id: 'team-3', name: 'NullRoute', handle: 'nullroute', cohort: 'CS-302', solvedCount: 5, firstBloods: 0, points: 560, lastSolve: '2026-11-25 19:50', isTeam: true, members: ['ksato', 'tnovak'] }
  ]);

  activeLabsMonitor = $state<ActiveLabMonitorRow[]>([
    { id: 'lab-1', studentName: 'Maya Lin', studentHandle: 'mlin', unitSlug: 'ospf-area0-repair', unitTitle: 'OSPF Area 0 Adjacency Repair', mode: 'network', workerNode: 'runner-vm-01', memoryMb: 412, ttlSeconds: 3300, status: 'running' },
    { id: 'lab-2', studentName: 'Priya Nair', studentHandle: 'pnair', unitSlug: 'linux-privesc-suid', unitTitle: 'SUID Binary Audit', mode: 'ctf', workerNode: 'runner-vm-01', memoryMb: 128, ttlSeconds: 2140, status: 'running' },
    { id: 'lab-3', studentName: 'Hana Kim', studentHandle: 'hkim', unitSlug: 'jwt-kid-traversal', unitTitle: 'JWT kid Header Path Traversal', mode: 'ctf', workerNode: 'runner-vm-02', memoryMb: 164, ttlSeconds: 1850, status: 'running' },
    { id: 'lab-4', studentName: 'Devon Brooks', studentHandle: 'dbrooks', unitSlug: 'acl-dmz-hardening', unitTitle: 'DMZ nftables Egress & Ingress ACL', mode: 'network', workerNode: 'runner-vm-02', memoryMb: 380, ttlSeconds: 2910, status: 'running' }
  ]);

  syncLogs = $state<SyncLogEntry[]>([
    { id: 'sync-3', commitSha: '9f3a1c8d', timestamp: '2026-11-26 22:10', trigger: 'webhook', status: 'ok', summary: 'Validated 2 roadmaps (0 DAG cycles), 9 units, 2 exams' },
    { id: 'sync-2', commitSha: '4c8e21b0', timestamp: '2026-11-24 14:05', trigger: 'cli', status: 'ok', summary: 'Synced ospf-area0-repair topology.yaml + grade.sh' },
    { id: 'sync-1', commitSha: '1a7b04e2', timestamp: '2026-11-20 09:30', trigger: 'webhook', status: 'warning', summary: 'Skipped draft unit without sha256 artifact digest' }
  ]);

  preferences = $state<UserPreferences>({
    editorFontSize: 13,
    tabSize: 4,
    vimMode: false
  });

  updateExamReport(examId: string, markdown: string): void {
    const ex = this.exams.find((e) => e.id === examId);
    if (ex) {
      ex.reportDraft = markdown;
      if (this.backendStatus === 'connected' && this.authenticatedUser) {
        void apiPut(`/api/exams/${encodeURIComponent(examId)}/report`, { reportDraft: markdown }).catch(() => {});
      }
    }
  }

  async hydrateFromApi(): Promise<void> {
    try {
      await apiGet<{ status: string }>('/api/health');
      this.backendStatus = 'connected';
    } catch {
      this.backendStatus = 'offline';
      this.authChecked = true;
      return;
    }

    const [rmRes, unitRes, blogRes, examRes, syncRes, lbRes, meRes] = await Promise.allSettled([
      apiGet<ApiRoadmap[]>('/api/roadmaps'),
      apiGet<ApiUnit[]>('/api/units'),
      apiGet<ApiBlogPost[]>('/api/blog'),
      apiGet<ApiExam[]>('/api/exams'),
      apiGet<ApiSyncRun[]>('/api/admin/sync-runs'),
      apiGet<LeaderboardEntry[]>('/api/leaderboard'),
      apiGet<ApiUser>('/api/auth/me')
    ]);

    if (rmRes.status === 'fulfilled' && rmRes.value.length > 0) {
      this.roadmaps = rmRes.value.map((apiRm) => {
        const rawNodes = apiRm.spec?.nodes ?? [];
        const depthMap = new Map<string, number>();
        const getDepth = (id: string, seen = new Set<string>()): number => {
          if (depthMap.has(id)) return depthMap.get(id)!;
          if (seen.has(id)) return 0;
          seen.add(id);
          const n = rawNodes.find((x) => x.id === id);
          const pids = n?.prereq_ids ?? n?.prereqIds ?? [];
          const d = pids.length
            ? Math.max(...pids.map((pid) => getDepth(pid, seen) + 1))
            : 0;
          depthMap.set(id, d);
          return d;
        };

        const layers = new Map<number, typeof rawNodes>();
        for (const n of rawNodes) {
          const d = getDepth(n.id);
          const list = layers.get(d) ?? [];
          list.push(n);
          layers.set(d, list);
        }

        const sortedDepths = [...layers.keys()].sort((a, b) => a - b);
        const yById = new Map<string, number>();
        const nodes: RoadmapNode[] = [];

        for (const d of sortedDepths) {
          const layer = layers.get(d)!;
          if (d > 0) {
            layer.sort((a, b) => {
              const aPids = a.prereq_ids ?? a.prereqIds ?? [];
              const bPids = b.prereq_ids ?? b.prereqIds ?? [];
              const aAvg = aPids.length
                ? aPids.reduce((sum, pid) => sum + (yById.get(pid) ?? 0), 0) / aPids.length
                : 0;
              const bAvg = bPids.length
                ? bPids.reduce((sum, pid) => sum + (yById.get(pid) ?? 0), 0) / bPids.length
                : 0;
              return aAvg - bAvg;
            });
          }

          const layerSize = layer.length;
          layer.forEach((n, row) => {
            const x = 40 + d * 270;
            const y = Math.round((row - (layerSize - 1) / 2) * 145);
            yById.set(n.id, y);
            nodes.push({
              id: n.id,
              title: n.title,
              phase: n.phase ?? `Phase ${Math.floor(d / 3) + 1}`,
              summary: n.summary ?? `${n.title} module`,
              x,
              y,
              prereqIds: n.prereq_ids ?? n.prereqIds ?? [],
              unitSlugs: n.unit_slugs ?? n.unitSlugs ?? [],
              resources: (n.resources ?? []).map((r) => ({
                title: r.title,
                url: r.url,
                kind: (r.kind as 'doc' | 'rfc' | 'guide' | 'video') || 'doc'
              })),
              bestPractices: n.best_practices ?? n.bestPractices ?? []
            });
          });
        }

        const edges = nodes.flatMap((n) =>
          n.prereqIds.map((pid) => ({ id: `${apiRm.slug}-${pid}-${n.id}`, source: pid, target: n.id }))
        );
        return {
          slug: apiRm.slug,
          title: apiRm.title,
          track: apiRm.track,
          description: apiRm.description,
          nodes,
          edges
        };
      });
    }

    if (unitRes.status === 'fulfilled' && unitRes.value.length > 0) {
      for (const apiU of unitRes.value) {
        const codeSpec: CodeSpec | undefined = apiU.spec
          ? (() => {
              const sourceTemplates = apiU.spec?.templates ?? {};
              const templates: Record<CodeLanguage, string> = {
                python: sourceTemplates.python ?? '',
                cpp: sourceTemplates.cpp ?? '',
                go: sourceTemplates.go ?? '',
                bash: sourceTemplates.bash ?? ''
              };
              const languages = (['python', 'cpp', 'go', 'bash'] as CodeLanguage[]).filter((lang) =>
                Boolean(templates[lang])
              );
              if (languages.length === 0) languages.push('python');
              return {
                languages,
                templates,
                constraints: [],
                timeLimitMs: apiU.spec?.timeLimitMs ?? 1000,
                memoryLimitMb: apiU.spec?.memoryLimitMb ?? 128,
                sampleTests: (apiU.spec?.tests ?? []).map((tc, idx) => ({
                  id: `${apiU.slug}-sample-${idx}`,
                  name: tc.name ?? `sample${idx + 1}`,
                  input: tc.input,
                  expectedOutput: tc.expectedOutput,
                  isHidden: false
                })),
                hiddenTestCount: apiU.spec?.hiddenTestCount ?? 0
              } satisfies CodeSpec;
            })()
          : undefined;

        const existing = this.units.find((u) => u.slug === apiU.slug);
        if (existing) {
          existing.title = apiU.title;
          existing.points = apiU.points;
          if (apiU.markdown) existing.markdown = apiU.markdown;
          if (codeSpec) existing.code = codeSpec;
        } else {
          this.units = [
            ...this.units,
            {
              slug: apiU.slug,
              title: apiU.title,
              source: apiU.source,
              courseName: apiU.courseName || undefined,
              mode: apiU.mode,
              category: apiU.category,
              difficulty: apiU.difficulty,
              points: apiU.points,
              tags: apiU.tags,
              markdown: apiU.markdown,
              code: codeSpec
            }
          ];
        }
      }
    }

    if (blogRes.status === 'fulfilled' && blogRes.value.length > 0) {
      for (const post of blogRes.value) {
        const existing = this.blogPosts.find((b) => b.slug === post.slug);
        if (existing) {
          existing.title = post.title;
          existing.summary = post.summary;
          existing.markdown = post.markdown;
        } else {
          this.blogPosts = [post, ...this.blogPosts];
        }
      }
    }

    if (examRes.status === 'fulfilled' && examRes.value.length > 0) {
      for (const ex of examRes.value) {
        const existing = this.exams.find((e) => e.id === ex.id);
        if (existing) {
          existing.title = ex.title;
          existing.description = ex.description;
          existing.commitSha = ex.commitSha;
          existing.durationMinutes = ex.durationMinutes;
          if (ex.instructionsMarkdown) existing.instructionsMarkdown = ex.instructionsMarkdown;
        } else {
          this.exams = [
            ...this.exams,
            {
              id: ex.id,
              title: ex.title,
              description: ex.description,
              commitSha: ex.commitSha,
              durationMinutes: ex.durationMinutes,
              remainingSeconds: ex.durationMinutes * 60,
              started: false,
              submitted: false,
              score: null,
              instructionsMarkdown: ex.instructionsMarkdown,
              tasks: (ex.tasks ?? []).map((t) => ({
                unitSlug: t.unitSlug ?? t.unit_slug ?? '',
                points: t.points
              })),
              reportDraft: ''
            }
          ];
        }
      }
    }

    const courseMeta: Record<string, { title: string; track: string; summary: string }> = {
      'mikrotik-ojm': {
        title: 'MikroTik OJM 2026 & Service Provider',
        track: 'Networking & Routing',
        summary: 'Materi persiapan Olimpiade Jaringan MikroTik (OJM 2026): static/recursive failover, OSPF troubleshooting, dan arsitektur cluster 224 router.'
      },
      'debian-sysadmin': {
        title: 'Debian Linux System Administrator (TKJ / PKL)',
        track: 'Systems Administration',
        summary: 'Jobsheet lengkap administrasi server Debian: hardening SSH/UFW/Fail2Ban, Nginx+PHP+MariaDB, backup cron, dan incident troubleshooting.'
      }
    };
    const unitsByCourse = new Map<string, Unit[]>();
    for (const u of this.units) {
      if (u.source === 'course' && u.courseName) {
        const list = unitsByCourse.get(u.courseName) ?? [];
        list.push(u);
        unitsByCourse.set(u.courseName, list);
      }
    }
    for (const [cName, cUnits] of unitsByCourse.entries()) {
      if (!this.courses.some((c) => c.slug === cName) && courseMeta[cName]) {
        const meta = courseMeta[cName];
        this.courses = [
          ...this.courses,
          {
            slug: cName,
            title: meta.title,
            track: meta.track,
            difficulty: cUnits[0]?.difficulty ?? 'medium',
            summary: meta.summary,
            modules: [
              {
                id: `mod-${cName}`,
                title: 'Core Competency Units',
                description: meta.summary,
                sections: cUnits.map((u) => ({
                  id: `sec-${u.slug}`,
                  title: u.title,
                  kind: u.mode === 'code' ? 'lesson' : 'lab',
                  unitSlug: u.slug,
                  durationMin: 30
                }))
              }
            ]
          }
        ];
      }
    }

    if (syncRes.status === 'fulfilled') {
      this.syncLogs = syncRes.value.map((s) => ({
        id: `sync-${s.id}`,
        commitSha: s.commitSha,
        timestamp: s.timestamp,
        trigger: s.trigger,
        status: s.status,
        summary: s.summary
      }));
    }

    if (lbRes.status === 'fulfilled') {
      this.leaderboardUsers = lbRes.value;
    }

    if (meRes.status === 'fulfilled') {
      this.applyAuthenticatedUser(meRes.value);
      await this.hydrateAuthenticatedState();
    } else {
      this.clearAuthenticatedState();
    }
    this.authChecked = true;
  }

  private clearAuthenticatedState(): void {
    this.authenticatedUser = null;
    this.classrooms = [];
    this.enrolledClassroomIds = [];
    this.solvedUnits = {};
    this.activeLabsMonitor = [];
    this.submissions = [];
  }

  private applyAuthenticatedUser(user: ApiUser): void {
    this.authenticatedUser = user;
    this.role = user.role === 'student' ? 'student' : 'instructor';
    this.activeUser = {
      id: user.id,
      name: user.displayName,
      handle: user.handle
    };
  }

  async hydrateAuthenticatedState(): Promise<void> {
    if (this.backendStatus !== 'connected' || !this.authenticatedUser) return;
    try {
      const [solves, summaries] = await Promise.all([
        apiGet<ApiSolve[]>('/api/me/solves'),
        apiGet<ApiClassroomSummary[]>('/api/classrooms')
      ]);
      for (const s of solves) {
        this.solvedUnits[s.unitSlug] = true;
      }
      if (summaries.length > 0) {
        const details = await Promise.all(
          summaries.map((c) => apiGet<ApiClassroomDetails>(`/api/classrooms/${encodeURIComponent(c.id)}/details`))
        );
        this.classrooms = details.map((d) => ({
          id: d.id,
          name: d.name,
          term: d.term,
          inviteCode: d.inviteCode,
          instructorName: this.authenticatedUser?.displayName ?? 'Instructor',
          students: d.students,
          assignments: d.assignments,
          grades: d.grades
        }));
        this.enrolledClassroomIds = details.map((d) => d.id);
      }
      if (this.role === 'instructor') {
        try {
          const labs = await apiGet<Array<{
            id: string;
            studentName: string;
            studentHandle: string;
            unitSlug: string;
            workerNode: string;
            status: 'running' | 'stopped';
            ttlSeconds: number;
          }>>('/api/admin/labs');
          this.activeLabsMonitor = labs.map((l) => {
            const u = this.getUnit(l.unitSlug);
            return {
              id: l.id,
              studentName: l.studentName,
              studentHandle: l.studentHandle,
              unitSlug: l.unitSlug,
              unitTitle: u?.title ?? l.unitSlug,
              mode: u?.mode === 'network' ? 'network' : 'ctf',
              workerNode: l.workerNode,
              memoryMb: 256,
              ttlSeconds: l.ttlSeconds,
              status: l.status
            };
          });
        } catch {
          // Keep existing monitor rows if endpoint unavailable
        }
      }
    } catch {
      // Keep existing state if partial fetch fails
    }
  }

  async loadUnitSubmissions(unitSlug: string): Promise<void> {
    if (this.backendStatus !== 'connected' || !this.authenticatedUser) return;
    try {
      const rows = await apiGet<Array<{
        id: string;
        unitSlug: string;
        language: CodeLanguage;
        verdict: Submission['verdict'];
        runtimeMs: number;
        memoryMb: number;
        passedTests: number;
        totalTests: number;
        stdout: string;
        timestamp: string;
      }>>(`/api/units/${encodeURIComponent(unitSlug)}/submissions`);
      if (rows.length > 0) {
        const mapped: Submission[] = rows.map((r) => ({
          ...r,
          verdict: r.verdict || 'AC',
          code: ''
        }));
        const others = this.submissions.filter((s) => s.unitSlug !== unitSlug);
        this.submissions = [...mapped, ...others];
      }
    } catch {
      // Keep local submissions
    }
  }

  async login(identifier: string, password: string): Promise<{ ok: boolean; error?: string }> {
    if (this.backendStatus !== 'connected') {
      this.role = identifier.toLowerCase().includes('vance') ? 'instructor' : 'student';
      return { ok: true };
    }
    try {
      const user = await apiPost<ApiUser>('/api/auth/login', { identifier, password });
      this.applyAuthenticatedUser(user);
      await this.hydrateAuthenticatedState();
      return { ok: true };
    } catch (err) {
      return { ok: false, error: err instanceof Error ? err.message : 'Login failed' };
    }
  }

  async register(
    handle: string,
    email: string,
    displayName: string,
    password: string
  ): Promise<{ ok: boolean; error?: string }> {
    if (this.backendStatus !== 'connected') {
      return { ok: false, error: 'Backend is offline; use Demo Sign-In.' };
    }
    try {
      const user = await apiPost<ApiUser>('/api/auth/register', {
        handle,
        email,
        displayName,
        password
      });
      this.applyAuthenticatedUser(user);
      await this.hydrateAuthenticatedState();
      return { ok: true };
    } catch (err) {
      return { ok: false, error: err instanceof Error ? err.message : 'Registration failed' };
    }
  }

  async logout(): Promise<void> {
    if (this.backendStatus === 'connected') {
      try {
        await apiPost('/api/auth/logout');
      } catch {
        // Ignore
      }
    }
    this.clearAuthenticatedState();
  }

  async triggerSync(): Promise<void> {
    if (this.backendStatus === 'connected' && this.authenticatedUser && this.role === 'instructor') {
      try {
        await apiPost('/api/admin/sync');
        await this.hydrateFromApi();
        return;
      } catch {
        // Fallback to mock sync
      }
    }
    this.triggerMockSync();
  }

  stopMonitoredLab(id: string): void {
    const row = this.activeLabsMonitor.find((r) => r.id === id);
    if (row) row.status = 'stopped';
  }

  extendMonitoredLab(id: string): void {
    const row = this.activeLabsMonitor.find((r) => r.id === id);
    if (row && row.status === 'running') row.ttlSeconds += 1800;
  }

  triggerMockSync(): void {
    const sha = Math.random().toString(16).slice(2, 10);
    this.syncLogs = [
      {
        id: `sync-${Date.now().toString().slice(-4)}`,
        commitSha: sha,
        timestamp: new Date().toISOString().slice(0, 16).replace('T', ' '),
        trigger: 'webhook',
        status: 'ok',
        summary: `Forgejo webhook verified · ${this.roadmaps.length} roadmaps (0 cycles) · ${this.units.length} units`
      },
      ...this.syncLogs
    ];
  }
}

export const store = new AcademyStore();
