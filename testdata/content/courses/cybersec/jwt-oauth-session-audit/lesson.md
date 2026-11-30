# JWT & OAuth2 Session Security Audit

## Overview
JSON Web Tokens (JWTs) and OAuth 2.0 / OpenID Connect power modern stateless authentication, but subtle implementation flaws—such as `alg: none` acceptance, symmetric/asymmetric key confusion (`RS256` → `HS256`), weak HMAC secrets, missing `state`/`PKCE` validation, or unvalidated `redirect_uri` prefixes—frequently lead to full account takeover. In this lab, you will audit a target authentication service, exploit a token validation flaw, and patch the verification logic.

## Learning Objectives
- Decode and inspect JWT **Header**, **Payload**, and **Signature** segments.
- Identify **algorithm confusion** (`alg: none`, `RS256` vs. `HS256` using a public key as HMAC secret) and weak `HS256` signing secrets.
- Audit OAuth 2.0 **Authorization Code + PKCE** flows for `state` CSRF and open `redirect_uri` bypasses.
- Enforce strict `iss`, `aud`, `exp`, and `alg` allowlists in token verification.

## Lab Scenario
An internal API gateway issues `RS256` JWTs and exposes its public key at `/.well-known/jwks.json`. However, the `/api/admin/flag` endpoint uses a legacy verification middleware with a subtle flaw. Your task is to:
1. Inspect a captured session JWT and the JWKS endpoint.
2. Identify the signature/claim validation weakness and forge an `admin` role token.
3. Retrieve the flag from `/api/admin/flag`.

## Key Commands & Concepts

### 1. Decoding JWTs from the CLI
```bash
# Split and base64url-decode header and payload
TOKEN="<paste-jwt-here>"
echo "$TOKEN" | cut -d. -f1 | tr '_-' '/+' | base64 -d 2>/dev/null | jq .
echo "$TOKEN" | cut -d. -f2 | tr '_-' '/+' | base64 -d 2>/dev/null | jq .
```

### 2. Common JWT & OAuth2 Pitfalls
- **Algorithm Allowlist:** Never trust the `alg` header in the incoming token to choose the verification algorithm. Always pin the expected algorithm (e.g., `RS256` or `EdDSA`) server-side.
- **Key Confusion:** If a server accepts `HS256` and passes its RSA public key as the HMAC secret, an attacker can sign forged tokens with the publicly available key.
- **OAuth2 `state` & `PKCE`:** Always bind `state` to the user's session to prevent login CSRF, and require `code_challenge` (`S256`) for public clients.

### 3. Hardening Checklist
- Validate `exp`, `nbf`, `iss`, and `aud` on every request.
- Reject `alg: none` and unknown `kid` values.
- Use short-lived access tokens with rotating refresh tokens stored in `HttpOnly; Secure; SameSite=Lax` cookies.

## Verification Checklist
- [ ] Decoded the target JWT and inspected `/.well-known/jwks.json`.
- [ ] Exploited the validation flaw to obtain `admin` access.
- [ ] Retrieved and submitted the flag from `/api/admin/flag`.
