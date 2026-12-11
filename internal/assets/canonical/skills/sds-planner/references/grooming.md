# Grooming

Grooming is the first phase of every change. It happens before lane selection and before any artifact is written. It is a conversation with the user, grounded in repository evidence, not a questionnaire.

## When It Runs

- Before selecting brief or full.
- Before writing `brief.md`, `requirements.md`, `design.md`, or `tasks.md`.
- Again whenever a new material ambiguity appears during planning. Never write a placeholder to avoid the conversation.

## Materiality Test

A question is material only when its answer can change one of:

- scope or non-goals;
- observable behavior or acceptance criteria;
- a contract, data shape, or integration;
- risk, rollback, or a destructive action;
- the verification strategy;
- a security, privacy, or compliance constraint.

If the answer cannot change any of those, do not ask. Record it as a low-risk assumption or proceed.

## Evidence First

Before asking the user:

- read the relevant `AGENTS.md`, `CONVENTIONS.md`, `ARCHITECTURE.md`, `TESTING.md`, and `SECURITY.md`;
- inspect the code, contracts, and configuration that could answer the question;
- never ask the user what the repository already answers.

When there is no material ambiguity, say so with the evidence:

```text
No material ambiguity; proceeding.
Checked: AGENTS.md, CONVENTIONS.md, <targeted code paths>.
```

## Required Categories

Resolve each category that applies to the change:

- goal and expected outcome;
- actors and roles;
- scope and non-goals;
- observable behavior and acceptance criteria;
- data, contracts, and integrations;
- risk, rollback, and destructive actions;
- verification and evidence of success;
- constraints, dependencies, and compliance.

## Conversation Rules

- Ask all material questions in one round, grouped by decision, in plain language.
- Do not present a form or a numbered questionnaire.
- Do not create an `Open Questions` section.
- Record resolved decisions in the artifact.
- Record low-risk assumptions under `## Assumptions`.
- If the user does not answer, stop, or record an explicitly accepted assumption.
- Do not repeat a question the planner or another phase already resolved.

## Exit Criteria

Grooming is complete only when:

- every applicable category is resolved or explicitly out of scope;
- the decisions are recorded in the artifact that will carry them;
- low-risk assumptions are listed under `## Assumptions`;
- the verification path is clear;
- destructive work has an executable rollback or recovery;
- no `Open Questions` and no unresolved placeholder remain.