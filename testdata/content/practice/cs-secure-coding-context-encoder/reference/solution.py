import re
import sys

IDENT = re.compile(r"^[A-Za-z0-9_]{1,32}$")
HEX = re.compile(r"^[0-9a-fA-F]+$")


def validate(ctx, value):
    """Return None if accepted, else a rejection code."""
    if ctx == "ident":
        return None if IDENT.match(value) else "REJECT_IDENT"
    if ctx == "hex":
        if not value or len(value) % 2 or not HEX.match(value):
            return "REJECT_HEX"
        return None
    return None


def encode(ctx, value):
    if ctx == "html":
        return (value.replace("&", "&amp;").replace("<", "&lt;")
                .replace(">", "&gt;").replace('"', "&quot;"))
    if ctx == "js":
        out = []
        for ch in value:
            o = ord(ch)
            if ch == "\\":
                out.append("\\\\")
            elif ch == "'":
                out.append("\\'")
            elif 32 <= o < 127:
                out.append(ch)
            else:
                out.append("\\u%04x" % o)
        return "'" + "".join(out) + "'"
    if ctx == "sql":
        return "'" + value.replace("'", "''") + "'"
    if ctx == "shell":
        return "'" + value.replace("'", "'\\''") + "'"
    if ctx == "url":
        safe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~"
        out = []
        for b in value.encode("utf-8"):
            c = chr(b)
            out.append(c if c in safe else "%%%02X" % b)
        return "".join(out)
    if ctx == "htmlattr":
        return (value.replace("&", "&amp;").replace("<", "&lt;")
                .replace(">", "&gt;").replace('"', "&quot;"))
    return value


def main():
    out = []
    for line in sys.stdin.read().splitlines()[1:]:
        if not line.strip():
            continue
        parts = line.split(" ", 2)
        op, ctx = parts[0], parts[1]
        value = parts[2] if len(parts) == 3 else ""
        if op == "validate":
            code = validate(ctx, value)
            out.append("OK" if code is None else code)
        else:
            out.append(encode(ctx, value))
    print("\n".join(out))


if __name__ == "__main__":
    main()
