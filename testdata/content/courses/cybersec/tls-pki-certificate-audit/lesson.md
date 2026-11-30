# TLS & PKI Certificate Chain Auditing

## Overview
Misconfigured TLS certificates—missing intermediate CAs, expired leaf certs, mismatched Subject Alternative Names (SANs), or weak cipher suites—are among the most common causes of production outages and security audit findings. In this lab, you will inspect X.509 certificate chains and live TLS handshakes using `openssl`.

## Learning Objectives
- Inspect X.509 leaf, intermediate, and root certificates (`Subject`, `Issuer`, `SAN`, `Key Usage`, `Validity`).
- Verify a complete certificate chain against a custom trust store (`openssl verify`).
- Debug live TLS handshakes with SNI (`openssl s_client -servername ...`).
- Identify common PKI misconfigurations: incomplete chains, self-signed leaf certs, and hostname mismatches.

## Lab Scenario
Several internal services in `/opt/pki-audit/` are failing TLS verification from client applications. You are given a set of PEM certificates and a local TLS endpoint. Audit the chains, identify which certificate is misconfigured (and why), and extract the flag from the valid verified endpoint.

## Key Commands & Concepts

### 1. Inspecting X.509 Certificate Details
```bash
# Print human-readable certificate fields
openssl x509 -in server.crt -noout -text | grep -A3 -E 'Subject:|Issuer:|Validity|Subject Alternative Name'

# Check expiration dates quickly
openssl x509 -in server.crt -noout -dates
```

### 2. Verifying Certificate Chains
```bash
# Verify a leaf certificate against a root CA and intermediate bundle
openssl verify -CAfile root-ca.crt -untrusted intermediate.crt server.crt
```
Common errors:
- `unable to get local issuer certificate`: Missing intermediate CA in the chain.
- `certificate has expired`: `notAfter` is in the past.
- `purpose unsupported`: Leaf cert lacks `serverAuth` in Extended Key Usage.

### 3. Testing Live TLS Handshakes with SNI
```bash
# Connect with SNI and inspect the full presented chain
openssl s_client -connect 127.0.0.1:8443 -servername api.internal.lan -showcerts </dev/null

# Check negotiated TLS version and cipher
openssl s_client -connect 127.0.0.1:8443 -servername api.internal.lan -tls1_3 </dev/null 2>&1 | grep -E 'Protocol|Cipher|Verify return code'
```

## Verification Checklist
- [ ] Audited all provided `.crt` files for validity, SANs, and issuer/subject chaining.
- [ ] Verified the valid chain with `openssl verify`.
- [ ] Connected to the live TLS endpoint with the correct SNI and retrieved the flag.
