# Terraform IaC State Drift & Recovery

## Overview
Infrastructure as Code (IaC) relies on `terraform.tfstate` as the source of truth mapping declared HCL resources to real-world infrastructure. When operators make out-of-band manual changes, delete state entries, or rename resource blocks without `moved` blocks, `terraform plan` proposes destructive replacements. In this lab, you will inspect a drifted Terraform workspace, reconcile state safely without destroying live resources, and recover the flag.

## Learning Objectives
- Diagnose **configuration drift** vs. **state drift** using `terraform plan -refresh-only`.
- Safely refactor resource addresses with `moved {}` blocks or `terraform state mv`.
- Re-attach orphaned live resources using `terraform import` (or `import {}` blocks).
- Understand state locking, serial numbers, and why `terraform.tfstate` must never be edited by hand without backups.

## Lab Scenario
A production infrastructure workspace shows `3 to destroy, 3 to add` in `terraform plan` after a manual hotfix and a module refactor. Destroying the live resources would wipe the service data. Your task is to:
1. Run `terraform plan` and `terraform state list` to identify which resources are drifted vs. renamed.
2. Use `moved` blocks / `terraform state mv` / `terraform import` to achieve a **zero-destroy** plan.
3. Apply the reconciled configuration and retrieve the flag from `terraform output`.

## Key Commands & Concepts

### 1. Inspecting State & Drift
```bash
# List all resources currently tracked in state
terraform state list

# Inspect attributes of a specific tracked resource
terraform state show aws_instance.app

# Check for out-of-band drift without modifying state
terraform plan -refresh-only
```

### 2. Refactoring Without Destruction
```bash
# Move a resource to a new module/address in state
terraform state mv 'local_file.old_name' 'local_file.new_name'

# Or declaratively in HCL (Terraform 1.1+):
# moved {
#   from = local_file.old_name
#   to   = local_file.new_name
# }
```

### 3. Importing Orphaned Resources
```bash
# Re-attach an existing resource into Terraform state
terraform import local_file.recovered /var/lib/academy/recovered.txt
```

## Verification Checklist
- [ ] Identified all drifted and renamed resources in `terraform plan`.
- [ ] Reconciled state with zero destructive (`destroy`) actions.
- [ ] Retrieved the flag from `terraform output` and submitted it.
