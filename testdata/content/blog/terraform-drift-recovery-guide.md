---
slug: terraform-drift-recovery-guide
title: "Recovering from Terraform State Drift Without Destroying Production"
kind: guide
author: Academy SRE Team
published_at: 2026-11-30
read_minutes: 6
tags: [terraform, iac, sre, guide]
linked_unit_slug: terraform-iac-drift-recovery
summary: Step-by-step workflow for detecting out-of-band infrastructure changes, importing orphaned resources, and restoring clean terraform plan convergence.
---

# Recovering from Terraform State Drift Without Destroying Production

Out-of-band console edits and emergency hotfixes inevitably cause Terraform state to diverge from real infrastructure.

## 1. Inspect Drift Safely

Run `terraform plan -refresh-only` to see what changed in the real world without proposing destructive replacements.

## 2. Reconcile State

- **Keep the manual change:** Update your `.tf` configuration to match reality, then run `terraform apply -refresh-only`.
- **Import an untracked resource:** Use `import` blocks (or `terraform import`) to bring the resource under state management.
- **Revert to declared state:** Run `terraform apply` after reviewing the diff to ensure no stateful resources are unnecessarily recreated.
