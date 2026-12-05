# Context-Aware Output Encoding and Allowlist Validation

A web framework's gateway must do two jobs before untrusted data touches a template, a query, a shell or a URL: **reject** input that does not match a strict allowlist at the trust boundary, and **encode** the data that is accepted for the exact context it will be rendered in. This drill implements both sides so the rules stop being abstract advice and become code you can test.

## Task

The input is a list of records. Each record is `<op> <context> <value>`, where `op` is `validate` or `encode`. Process records in order and print one line per record.

**validate** rules:
- context `ident`: accept only if `value` matches `^[A-Za-z0-9_]{1,32}$`. Print `OK`, else `REJECT_IDENT`.
- context `hex`: accept only if `value` is non-empty, has even length, and every character is a hex digit `[0-9a-fA-F]`. Print `OK`, else `REJECT_HEX`.

**encode** rules (print the encoded value):
- `html`: replace `&`→`&amp;`, `<`→`&lt;`, `>`→`&gt;`, `"`→`&quot;` (in that order).
- `htmlattr`: same replacements as `html`.
- `js`: wrap the value in single quotes `'…'`. Every character with code point outside 32..126 becomes `\uXXXX` (4 lowercase hex digits). `\` becomes `\\`, `'` becomes `\'`. Other printable ASCII is unchanged.
- `sql`: wrap in single quotes; every `'` in the value becomes `''`.
- `shell`: wrap in single quotes; every `'` in the value becomes `'\''` (close quote, escaped quote, reopen).
- `url`: percent-encode every byte of the UTF-8 encoding except unreserved `A–Z a–z 0–9 - _ . ~`. Hex digits uppercase: `%20`, `%2F`.

## Input

First line: integer `N` (number of records). Then `N` lines, each `<op> <context> <value>`. `value` is the rest of the line after the second space; it may be empty and may contain spaces.

```text
N
<op> <context> <value>
```

Constraints: `1 <= N <= 2000`. Value length ≤ 200 characters. Contexts are limited to those listed above. Input is UTF-8 text; no record contains characters outside ASCII except in `encode` records.

## Output

`N` lines, one per record: `OK`/`REJECT_*` for `validate`, the encoded string for `encode`. Exact string match, no extra whitespace.

## Sample

Input:
```text
6
validate ident alice_01
validate ident robert'); DROP TABLE users;--
encode html <b>hi & "bye"</b>
encode js alert('x')
encode url a b/c?d=1
encode shell it's
```

Output:
```text
OK
REJECT_IDENT
&lt;b&gt;hi &amp; &quot;bye&quot;&lt;/b&gt;
'alert(\'x\')'
a%20b%2Fc%3Fd%3D1
'it'\''s'
```

## Notes

- Order matters in `html`: `&` must be escaped first, or the `&` you just inserted gets double-escaped.
- In `shell`, the standard sequence `'\''` works because the shell concatenates adjacent quoted strings.
- Non-ASCII in `js` is escaped per code point; a Latin-1 character like `é` becomes `\u00e9`. Encode by Unicode code point, not by UTF-8 byte.
- Validation is a strict allowlist; `'^…OR 1=1 --` fails the identifier rule because of the quote and space, not because of the SQL keywords.
