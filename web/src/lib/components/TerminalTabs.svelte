<script lang="ts">
  import { untrack } from 'svelte';
  import { Terminal } from '@xterm/xterm';
  import { FitAddon } from '@xterm/addon-fit';
  import Icon from './Icon.svelte';
  import { theme } from '../utils/theme.svelte';
  import { store } from '../stores/mockStore.svelte';

  export interface TerminalTabSpec {
    id: string;
    label: string;
    deviceKind: 'linux-webshell' | 'target-ssh' | 'router' | 'switch' | 'server' | 'pc';
    prompt: string;
    banner?: string;
  }

  interface Props {
    unitSlug: string;
    tabs: TerminalTabSpec[];
    activeTabId: string;
    onSelectTab: (id: string) => void;
    onCloseTab?: (id: string) => void;
    onAddTab?: () => void;
  }

  let { unitSlug, tabs, activeTabId, onSelectTab, onCloseTab, onAddTab }: Props = $props();

  let hostEl = $state<HTMLDivElement | null>(null);
  let termInstance: Terminal | null = null;
  let fitAddon: FitAddon | null = null;
  let lastRenderedKey = '';

  interface TabRuntime {
    lineBuffer: string;
    configMode: 'exec' | 'config' | 'router-ospf';
    history: string[];
    historyIndex: number;
    transcript: string[];
  }

  const runtimes = new Map<string, TabRuntime>();

  function getRuntime(tab: TerminalTabSpec): TabRuntime {
    let rt = runtimes.get(tab.id);
    if (!rt) {
      const initialLines = [
        `\x1b[90m[${tab.label} — simulated PTY session ready. Type 'help' or press Tab to autocomplete.]\x1b[0m`,
        ...(tab.banner ? [tab.banner] : [])
      ];
      rt = { lineBuffer: '', configMode: 'exec', history: [], historyIndex: -1, transcript: initialLines };
      runtimes.set(tab.id, rt);
    }
    return rt;
  }

  function getCompletions(deviceKind: TerminalTabSpec['deviceKind']): string[] {
    if (deviceKind === 'router') {
      return [
        'show ip ospf neighbor',
        'show running-config',
        'configure terminal',
        'router ospf',
        'no passive-interface eth1',
        'apply-dmz-policy',
        'nft list ruleset',
        'end',
        'exit',
        'clear',
        'help'
      ];
    }
    if (deviceKind === 'switch') {
      return ['ovs-vsctl show', 'ovs-vsctl set port eth1 trunks=10,20', 'clear', 'help'];
    }
    return [
      'id',
      'whoami',
      'ls -la',
      'cat audit-notes.txt',
      'ip addr',
      'ping 10.20.2.10',
      'find / -perm -4000 -type f 2>/dev/null',
      '/usr/bin/find . -exec cat /root/flag.txt \\;',
      'curl -s http://10.42.19.22:8080/api/token',
      'tshark -r egress-capture.pcap -Y dns.qry.type==16',
      'nft list ruleset',
      'apply-dmz-policy',
      'clear',
      'help'
    ];
  }

  function currentPrompt(tab: TerminalTabSpec, rt: TabRuntime): string {
    if (tab.deviceKind === 'router') {
      const base = tab.label;
      if (rt.configMode === 'config') return `${base}(config)# `;
      if (rt.configMode === 'router-ospf') return `${base}(config-router)# `;
      return `${base}# `;
    }
    return tab.prompt;
  }

  function executeCommand(tab: TerminalTabSpec, rt: TabRuntime, rawCmd: string): string[] {
    const cmd = rawCmd.trim();
    if (!cmd) return [];

    if (cmd === 'clear') {
      rt.transcript = [];
      termInstance?.clear();
      return [];
    }

    if (cmd === 'help') {
      if (tab.deviceKind === 'router') {
        return [
          'FRRouting simulated vtysh commands:',
          '  show ip ospf neighbor   | show running-config | show ip route',
          '  configure terminal      | router ospf         | no passive-interface eth1',
          '  end | exit | clear'
        ];
      }
      if (tab.deviceKind === 'switch') {
        return [
          'Open vSwitch commands:',
          '  ovs-vsctl show | ovs-vsctl set port eth1 trunks=10,20 | clear'
        ];
      }
      return [
        'Simulated POSIX Lab Shell commands:',
        '  id | whoami | ls | cat audit-notes.txt | ip addr | ping 10.20.2.10',
        '  find / -perm -4000 -type f 2>/dev/null',
        '  /usr/bin/find . -exec cat /root/flag.txt \\;',
        '  curl -s http://10.42.19.22:8080/api/token | tshark -r egress-capture.pcap -Y dns.qry.type==16',
        '  nft list ruleset | apply-dmz-policy | clear'
      ];
    }

    // Router FRR handlers
    if (tab.deviceKind === 'router') {
      if (cmd === 'configure terminal' || cmd === 'conf t') {
        rt.configMode = 'config';
        return ['Entering configuration mode.'];
      }
      if (cmd === 'router ospf') {
        rt.configMode = 'router-ospf';
        return [];
      }
      if (cmd === 'no passive-interface eth1') {
        store.markNetworkFixApplied(unitSlug, 'ospf-active');
        return [
          '% OSPF adjacency forming on eth1 (172.30.12.0/30)...',
          '%OSPF-5-ADJCHG: Process 1, Nbr 1.1.1.1 on eth1 from LOADING to FULL'
        ];
      }
      if (cmd === 'end' || cmd === 'exit') {
        rt.configMode = 'exec';
        return [];
      }
      if (cmd.startsWith('show ip ospf neighbor')) {
        const fixed = Boolean(store.labSessions[unitSlug]?.fixedIssues['ospf-active']);
        if (fixed || tab.label === 'R1-Edge') {
          return [
            'Neighbor ID     Pri State           Up Time   Address         Interface',
            fixed
              ? '1.1.1.1           1 Full/DR         00:00:14  172.30.12.1     eth1:172.30.12.2'
              : '(Waiting for peer hello on eth1)'
          ];
        }
        return ['% No OSPF neighbors active (eth1 is configured passive-interface)'];
      }
      if (cmd.startsWith('show running-config')) {
        const fixed = Boolean(store.labSessions[unitSlug]?.fixedIssues['ospf-active']);
        return [
          'router ospf',
          ' ospf router-id 2.2.2.2',
          fixed ? ' ! eth1 active in Area 0' : ' passive-interface eth1   <-- blocks OSPF Hellos',
          ' network 172.30.12.0/30 area 0',
          ' network 10.20.2.0/24 area 0'
        ];
      }
      if (cmd === 'apply-dmz-policy' || cmd.startsWith('nft add rule')) {
        store.markNetworkFixApplied(unitSlug, 'dmz-drop');
        return ['Applied nftables drop rule for DMZ-Web -> 172.16.0.0/12 inside table inet dmz_fw.'];
      }
      if (cmd === 'nft list ruleset') {
        const dmzFixed = Boolean(store.labSessions[unitSlug]?.fixedIssues['dmz-drop']);
        return [
          'table inet dmz_fw {',
          '  chain forward {',
          '    type filter hook forward priority filter; policy accept;',
          '    tcp dport 443 ip daddr 10.30.0.10 accept',
          dmzFixed
            ? '    ip saddr 10.30.0.10 ip daddr 172.16.0.0/12 drop'
            : '    # WARNING: RFC1918 egress rule missing!',
          '  }',
          '}'
        ];
      }
      return [`% Unknown vtysh command: ${cmd}`];
    }

    if (tab.deviceKind === 'switch') {
      if (cmd === 'ovs-vsctl show') {
        const fixed = Boolean(store.labSessions[unitSlug]?.fixedIssues['vlan-trunk']);
        return [
          'Bridge br0',
          '  Port eth0 (tag: 20)',
          `  Port eth1 (trunks: [${fixed ? '10, 20' : '10'}])`
        ];
      }
      if (cmd.includes('trunks=10,20')) {
        store.markNetworkFixApplied(unitSlug, 'vlan-trunk');
        return ['Updated OVS trunk port eth1 -> allowed VLANs [10, 20].'];
      }
      return [`ovs-vsctl: executed '${cmd}'`];
    }

    // POSIX shell & CTF handlers
    if (cmd === 'id' || cmd === 'whoami') {
      return ['uid=1000(student) gid=1000(student) groups=1000(student)'];
    }
    if (cmd === 'ls' || cmd === 'ls -la') {
      return ['audit-notes.txt   egress-capture.pcap   exploit_jwt.py'];
    }
    if (cmd.startsWith('cat audit-notes.txt')) {
      return [
        'Host: srv-app-04',
        'Note: Ops deployed a backup helper using find with setuid root.',
        'Check /usr/bin/find and read /root/flag.txt'
      ];
    }
    if (cmd.includes('find') && cmd.includes('-4000')) {
      return ['/usr/bin/sudo', '/usr/bin/passwd', '/usr/bin/find'];
    }
    if (cmd.includes('/usr/bin/find') && cmd.includes('/root/flag.txt')) {
      return ['\x1b[32mFLAG{suid_find_7f3a91}\x1b[0m'];
    }
    if (cmd.includes('api/token')) {
      return ['{"token":"eyJhbGciOiJIUzI1NiIsImtpZCI6ImtleTEucGVtIn0.eyJyb2xlIjoiZ3Vlc3QifQ.sig"}'];
    }
    if (cmd.includes('exploit_jwt.py') || cmd.includes('api/admin/flag')) {
      return ['Forged kid=../../../../dev/null with empty HMAC key -> \x1b[32mFLAG{jwt_dev_null_91c2}\x1b[0m'];
    }
    if (cmd.includes('tshark')) {
      return [
        '  1 0.000 10.20.4.19 -> 10.20.4.53 DNS Standard query TXT 464c41477b646e735f7478745f626561636f6e5f343465307d.c2.lan',
        '  Decoded ASCII: \x1b[32mFLAG{dns_txt_beacon_44e0}\x1b[0m'
      ];
    }
    if (cmd.startsWith('ping')) {
      const fixed = Boolean(store.labSessions[unitSlug]?.fixedIssues['ospf-active']);
      if (fixed) {
        return [
          'PING 10.20.2.10 (10.20.2.10): 56 data bytes',
          '64 bytes from 10.20.2.10: seq=0 ttl=62 time=0.48 ms',
          '64 bytes from 10.20.2.10: seq=1 ttl=62 time=0.41 ms'
        ];
      }
      return ['From 172.30.12.2 icmp_seq=1 Destination Net Unreachable'];
    }
    if (cmd === 'ip addr' || cmd === 'ip a') {
      return ['1: lo: <LOOPBACK,UP> inet 127.0.0.1/8', '2: eth0: <BROADCAST,UP> inet 10.20.1.10/24'];
    }

    return [`bash: ${cmd.split(' ')[0]}: simulated output OK (try 'help')`];
  }

  function renderActiveTab(term: Terminal, tab: TerminalTabSpec): void {
    const rt = getRuntime(tab);
    term.reset();
    for (const line of rt.transcript) {
      term.writeln(line);
    }
    term.write(currentPrompt(tab, rt) + rt.lineBuffer);
  }

  $effect(() => {
    if (!hostEl) return;

    const isDark = untrack(() => theme.effectiveTheme === 'dark');
    const fontSize = untrack(() => store.preferences.editorFontSize);
    const term = new Terminal({
      cursorBlink: true,
      fontSize,
      fontFamily: "'JetBrains Mono', 'IBM Plex Mono', monospace",
      theme: isDark
        ? { background: '#111214', foreground: '#eceef2', cursor: '#e09f3e' }
        : { background: '#181a1f', foreground: '#eceef2', cursor: '#e09f3e' }
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(hostEl);
    if (hostEl.clientWidth > 0 && hostEl.clientHeight > 0) {
      fit.fit();
    }

    termInstance = term;
    fitAddon = fit;
    lastRenderedKey = '';

    let rafId = 0;
    let lastW = hostEl.clientWidth;
    let lastH = hostEl.clientHeight;
    const ro = new ResizeObserver(() => {
      if (!hostEl) return;
      const w = hostEl.clientWidth;
      const h = hostEl.clientHeight;
      if (w <= 0 || h <= 0 || (w === lastW && h === lastH)) return;
      lastW = w;
      lastH = h;
      cancelAnimationFrame(rafId);
      rafId = requestAnimationFrame(() => {
        try {
          fit.fit();
        } catch {
          // Ignore transient resize errors
        }
      });
    });
    ro.observe(hostEl);

    const dataDispose = term.onData((data) => {
      const tab = tabs.find((t) => t.id === activeTabId) ?? tabs[0];
      if (!tab) return;
      const rt = getRuntime(tab);

      if (data === '\r') {
        term.writeln('');
        const cmd = rt.lineBuffer;
        rt.transcript.push(`${currentPrompt(tab, rt)}${cmd}`);
        if (cmd.trim()) rt.history.push(cmd);
        rt.historyIndex = -1;
        rt.lineBuffer = '';
        const out = executeCommand(tab, rt, cmd);
        for (const ln of out) {
          rt.transcript.push(ln);
          term.writeln(ln);
        }
        term.write(currentPrompt(tab, rt));
      } else if (data === '\x1b[A') {
        if (rt.history.length > 0) {
          const nextIdx = rt.historyIndex === -1 ? rt.history.length - 1 : Math.max(0, rt.historyIndex - 1);
          rt.historyIndex = nextIdx;
          rt.lineBuffer = rt.history[nextIdx] ?? '';
          term.write(`\r\x1b[K${currentPrompt(tab, rt)}${rt.lineBuffer}`);
        }
      } else if (data === '\x1b[B') {
        if (rt.historyIndex !== -1) {
          if (rt.historyIndex >= rt.history.length - 1) {
            rt.historyIndex = -1;
            rt.lineBuffer = '';
          } else {
            rt.historyIndex += 1;
            rt.lineBuffer = rt.history[rt.historyIndex] ?? '';
          }
          term.write(`\r\x1b[K${currentPrompt(tab, rt)}${rt.lineBuffer}`);
        }
      } else if (data === '\t') {
        const prefix = rt.lineBuffer.trimStart();
        if (prefix) {
          const match = getCompletions(tab.deviceKind).find((c) => c.startsWith(prefix));
          if (match) {
            rt.lineBuffer = match;
            term.write(`\r\x1b[K${currentPrompt(tab, rt)}${rt.lineBuffer}`);
          }
        }
      } else if (data === '\x0c') {
        rt.transcript = [];
        term.clear();
        term.write(`\r\x1b[K${currentPrompt(tab, rt)}${rt.lineBuffer}`);
      } else if (data === '\u007f') {
        if (rt.lineBuffer.length > 0) {
          rt.lineBuffer = rt.lineBuffer.slice(0, -1);
          term.write('\b \b');
        }
      } else if (data === '\u0003') {
        rt.lineBuffer = '';
        rt.transcript.push(`${currentPrompt(tab, rt)}^C`);
        term.writeln('^C');
        term.write(currentPrompt(tab, rt));
      } else if (!data.startsWith('\x1b') && data >= ' ') {
        rt.lineBuffer += data;
        term.write(data);
      }
    });

    return () => {
      cancelAnimationFrame(rafId);
      ro.disconnect();
      dataDispose.dispose();
      term.dispose();
      termInstance = null;
      fitAddon = null;
      lastRenderedKey = '';
    };
  });

  $effect(() => {
    const tab = tabs.find((t) => t.id === activeTabId) ?? tabs[0];
    const key = tab ? `${unitSlug}:${tab.id}` : '';
    if (termInstance && tab && key !== lastRenderedKey) {
      lastRenderedKey = key;
      renderActiveTab(termInstance, tab);
    }
  });

  $effect(() => {
    const fontSize = store.preferences.editorFontSize;
    if (termInstance) {
      termInstance.options.fontSize = fontSize;
      fitAddon?.fit();
    }
  });
</script>

<div class="term-shell">
  <div class="term-tabs-header">
    <div
      class="tabs-bar"
      role="tablist"
      aria-label="Device Consoles"
      {...({ focusgroup: 'tablist nomemory' } as Record<string, unknown>)}
    >
      {#each tabs as tab (tab.id)}
        {@const selected = tab.id === activeTabId}
        <div class="term-tab-wrap">
          <button
            type="button"
            role="tab"
            aria-selected={selected ? 'true' : 'false'}
            tabindex={selected ? 0 : -1}
            onclick={() => onSelectTab(tab.id)}
            class="term-tab-btn"
          >
            <Icon name="terminal" size={13} />
            <span class="font-mono">{tab.label}</span>
          </button>
          {#if onCloseTab && tabs.length > 1}
            <button
              type="button"
              class="close-tab-btn"
              aria-label={`Close ${tab.label} tab`}
              onclick={() => onCloseTab(tab.id)}
            >
              <Icon name="x" size={11} />
            </button>
          {/if}
        </div>
      {/each}
    </div>

    {#if onAddTab}
      <button type="button" class="btn btn-ghost add-tab-btn" onclick={onAddTab} title="New shell tab">
        <Icon name="plus" size={14} />
        <span>Shell</span>
      </button>
    {/if}
  </div>

  <div bind:this={hostEl} class="xterm-host"></div>
</div>

<style>
  .term-shell {
    display: flex;
    flex-direction: column;
    block-size: 100%;
    min-block-size: 0;
    background: #111214;
  }

  .term-tabs-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    background: var(--bg-elevated);
    border-block-end: 1px solid var(--border);
  }

  .term-tabs-header .tabs-bar {
    border-block-end: none;
    flex: 1;
  }

  .term-tab-wrap {
    display: inline-flex;
    align-items: center;
    flex: none;
    border-inline-end: 1px solid var(--border);
  }

  .term-tab-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
  }

  .close-tab-btn {
    padding: 0.25rem 0.4rem 0.25rem 0;
    border: none;
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
  }

  .close-tab-btn:hover {
    color: var(--status-fail);
  }

  .add-tab-btn {
    padding: 0.25rem 0.55rem;
    font-size: 11.5px;
    margin-inline-end: 0.25rem;
  }

  .xterm-host {
    position: relative;
    flex: 1;
    min-block-size: 0;
    overflow: hidden;
    padding: 0.35rem 0.5rem;
  }
</style>
