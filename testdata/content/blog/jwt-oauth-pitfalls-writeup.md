---
slug: jwt-oauth-pitfalls-writeup
title: "Auditing JWT & OAuth2 Implementations: Common Pitfalls"
kind: writeup
author: Academy Security Team
published_at: 2026-11-30
read_minutes: 6
tags: [security, jwt, oauth2, appsec, writeup]
linked_unit_slug: jwt-oauth-session-audit
summary: Walkthrough of classic JWT and OAuth2 vulnerabilities including alg=none, key confusion, and missing state/PKCE validation.
---

# Auditing JWT & OAuth2 Implementations: Common Pitfalls

JSON Web Tokens and OAuth2 authorization flows are ubiquitous, yet subtle implementation bugs frequently lead to authentication bypasses.

## 1. Algorithm Confusion (`alg: none` and `RS256` -> `HS256`)

Always enforce an explicit allowlist of expected signing algorithms on the verifier side—never trust the `alg` header from an unverified token.

## 2. Missing `state` and PKCE (`code_challenge`)

Without `state` validation on the OAuth2 callback, attackers can mount Login CSRF attacks. Public and confidential clients alike should use PKCE (`S256`) to bind authorization codes to the initiating client.
