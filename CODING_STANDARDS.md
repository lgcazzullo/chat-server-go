# Coding standards

Read during review, not implementation. Every rule here is a judgement call: what a check can enforce (import rules, formatting, generated code) is already enforced by `make check` and is not repeated here.

## Tests

- **Seam.** The e2e suite, through the typed driver (`test/e2e/driver`), is the primary seam (ADR-0011): every acceptance criterion is verified there, by observable behaviour. Domain unit tests are optional support. Flag a criterion with no e2e test, not the absence of unit tests.
- **Contract tests.** A test that checks a status code, an error `code`, a header or the exact shape of a body is a contract test. It calls `d.API` (raw HTTP) and may decode the body itself. A test of a missing or malformed `Authorization` header uses the endpoint's `d.API.<Action>WithAuthorization` when the driver has one; otherwise it may call the harness directly (`d.H.GetWithAuthorization(path, "")`), as in `test/e2e/accept_friend_request_test.go`, rather than adding a variant used by that one test. Contract tests live in the same file as the journey tests of their endpoint (as in `test/e2e/lookup_test.go`). A journey test uses only the driver's typed actions.
- **Error asserts** match the error `code`, never the `message`.

## Scope

- **Sibling tickets.** A spec is split into tickets under `.scratch/<feature>/issues/`. Before reporting something the spec asks for as missing, read the sibling tickets' checklists: if a later ticket names it, it is scheduled, not missing. Say which ticket.
- **Recorded decisions.** The `**Implementado.**` block in a ticket's `## Comments` lists the decisions it left open and the deviations from the spec. Review them as choices to confirm or challenge, citing the block, rather than rediscovering them as defects.

## Features

- **Deliberate duplication.** Features repeat small types across their boundaries on purpose (ADR-0001): ports, `Principal`, `PublicProfile`, parameter helpers like `userIDParam`. Duplication across features is not a finding; duplication within one feature, or within `platform`, is.
- **Constraints map to errors.** Every UNIQUE, CHECK or exclusion constraint a migration adds is either impossible to violate by construction or translated by the repository into a domain error. A violation that reaches the client as a 500 is a finding unless the ticket's `**Implementado.**` block records it as a known gap.
