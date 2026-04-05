# Documentation sync rules

When you **change code** (or project layout) and that change **affects** what Markdown docs describe — **update the relevant `.md` files in the same spirit** so docs do not describe old behavior.

## What counts as "affects"

- Changing flows, API endpoints, request/response shapes, or authentication that docs reference
- Adding/removing/renaming files or folders mentioned in architecture or folder layouts
- Changing GCP service integrations (Pub/Sub topics, Cloud SQL schema, Terraform resources)
- Changing Docker configuration, CI/CD pipeline steps, or environment variables
- Modifying Clean Architecture layer boundaries or dependency directions

## Practice

1. Identify what the change affects (e.g. adding a new endpoint → update `docs/api.md` + `docs/architech.md` flow tables)
2. Update **every related `.md` file** in the same merge as the code change (or immediately after)
3. For the **folder layout** in `docs/architech.md`: verify against actual directory structure, then fix trees to match
4. For **API changes**: update `docs/api.md` endpoint table + request/response examples
5. For **phase completion**: check off the phase in `execute.md` and update the Notes table

## Primary documentation

| Role | File |
|------|------|
| Repo entry | [README.md](./README.md) |
| In-depth index | [docs/README.md](./docs/README.md) |
| Architecture / flows / diagrams | [docs/architech.md](./docs/architech.md) |
| API reference | [docs/api.md](./docs/api.md) |
| Plans / roadmap / trade-offs | [docs/planning.md](./docs/planning.md) |
| Testing strategy | [docs/testing.md](./docs/testing.md) |
| Progress / phases | [execute.md](./execute.md) |

## Layer rules (enforce when reviewing)

These rules from Clean Architecture **must be maintained** in code and reflected in docs:

1. `domain/` — zero imports from other internal packages
2. `usecase/` — imports only `domain/`; defines port interfaces
3. `repository/` — imports `domain/` and implements `usecase/` port interfaces
4. `delivery/http/` — imports `usecase/` only (never repository or infrastructure directly)
5. `infrastructure/` — imports `domain/` and implements `usecase/` port interfaces

If a code change violates these rules, flag it in review — do not just update docs to match the violation.

## Terraform / Infra documentation

When Terraform resources change:
- Update `docs/architech.md` GCP integration map and deployment topology diagram
- Update `docs/planning.md` cost optimization and migration path tables if applicable
- Update `README.md` deployment section if commands or variables change

This file is a project rule — it does not replace each doc's own explanation, but requires keeping docs in sync when changes affect them.
