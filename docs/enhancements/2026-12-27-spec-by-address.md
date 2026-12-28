# A spec at an address, everywhere a spec is chosen

**Status:** Accepted (2026-12-27). Built 2026-12-27, not released.

## 1. Summary

A spec can be given as a web address on the Spec Report, Agent Readiness, in a scenario and to `clrsig conform`, but not on the app's Conformance page, and **Start from a spec** replaces an address with a copy that never changes again. This makes the address work everywhere and lets the user choose whether to keep a copy.

## 2. Goals and non-goals

**Goals:** the Conformance page accepts an address; **Start from a spec** and `clrsig init --smoke` keep the address by default; a copy stays a clear choice.

**Non-goals:** synchronising a copy with its source; sending credentials when a spec is fetched; regenerating request files or scenarios when a spec changes.

## 3. Requirement review

- **Behaviour change:** `init --smoke --spec <address>` and **Start from a spec** no longer copy by default. There are no users to migrate.
- **Format:** none. `clrsig.yaml` and scenarios already take an address.
- **Two purposes:** Spec Conformance only; nothing is added to Contract Validation.

## 4. Design

- A spec is **an address** (read fresh on every run) or **a file** (changes only when the user changes it). Nothing is in between.
- **Conformance page:** the spec list gains **Web address…**, with a field and **Read spec**. Nothing is fetched until the button (or Enter) is pressed, including for an address that `clrsig.yaml` names: opening a workspace someone else made must not send a request by itself. A run fetches the spec again. If it cannot be read, nothing is sent; no older copy is used.
- **Start from a spec:** for an address, **Use the address** (default) or **Keep a copy in specs/**. `clrsig init --smoke` has `--copy-spec` for the second.
- **Credentials:** an address that holds them (user and password, or a token in the query) is never written into the project; a copy is kept and the app and CLI say so.
- A copy is worth keeping to work offline, when the address needs a sign-in, or as the agreed contract in git: a server that generates its spec from its code would otherwise be checked against whatever it does now.

## 5. Acceptance

A Conformance run of an address works and records coverage under that address; **Start from a spec** with an address writes it into `clrsig.yaml` and the smoke scenarios, with no file in `specs/`; with a copy chosen, as before.

## 6. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-27 | Accepted and to be built, as answered in chat: no synchronisation; address by default; copy as a choice | Owner |
