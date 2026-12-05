import sys


def solve(lines):
    first = lines[0].split()
    rwnd = int(first[0])
    e = int(first[1])
    rcv_nxt = 0
    buf = {}
    dup = drops = ooo = 0
    out = []
    for i in range(1, e + 1):
        parts = lines[i].split()
        if parts[0] == 'win':
            rwnd = int(parts[1])
            out.append(f'WINDOW {rwnd}')
            continue
        seq, ln = int(parts[1]), int(parts[2])
        if seq + ln <= rcv_nxt:
            dup += 1
        elif seq >= rcv_nxt + rwnd:
            drops += 1
        else:
            if seq == rcv_nxt:
                rcv_nxt += ln
                while rcv_nxt in buf:
                    rcv_nxt += buf.pop(rcv_nxt)
            else:
                buf[seq] = ln
                ooo += 1
        adv = rwnd - sum(buf.values())
        out.append(f'ACK {rcv_nxt} {adv}')
    out.append(f'delivered {rcv_nxt}')
    out.append(f'duplicates {dup}')
    out.append(f'drops {drops}')
    out.append(f'out-of-order {ooo}')
    return '\n'.join(out)


def main():
    print(solve(sys.stdin.read().splitlines()))


if __name__ == "__main__":
    main()
