<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# Dovecot recovery prototype

The goal is a reproducible reference implementation of the identity and recovery profile. Until the normative cases below pass, this branch is a **candidate reference implementation**.

Status: source-side recovery contract **unproved**. This fixture is disposable and must never receive an operational mailbox. A passing protocol test alone does not qualify production.

## Pins

- jMAPelle baseline: d2f3b45aa0729ca394ebed73e3ede4f8e4a477c2.
- Dovecot 2.4.2 source: 0962ed2104800eae2ea00899f106638f8654c8e2.
- Dovecot image: dovecot/dovecot@sha256:3fe299453447826694a42f7bb04b8ea12bc36bbc353fac154df05a0e7d6eaf48; verify its binary identifies the source commit at each run.

The Compose fixture uses a Docker volume for mailbox, control, and index data, rather than tmpfs. The future source ledger and gateway custody must also be disk backed and survive process/container restart. Keep the source ledger separate from the mailbox volume and capture its exact schema and checksum in each receipt. The current unmodified Dovecot image does not implement that ledger.

## First write-state proof

An admitted gateway APPEND has four distinct internal states: NOT_DISPATCHED, DISPATCHED_UNRESOLVED, COMMITTED, and REJECTED. Persist its execution ID, exact operands, and payload custody before dispatch. The gateway MUST durably enter DISPATCHED_UNRESOLVED before allowing any network send: persisting that state only after sending leaves a crash window that falsely looks NOT_DISPATCHED. A lost tagged reply leaves that state unchanged; it cannot become an ordinary no-effect method error. COMMITTED requires authoritative effect evidence. REJECTED requires authoritative proof of no effect and that no delayed execution remains possible. On restart, recover that same execution from source-side operation-to-effect evidence. Do not use EMAILID, Message-ID, equal bytes, or a time window as proof. A later identical client request has a fresh execution identity unless an explicit retry contract says otherwise.

The first positive test must commit exactly one APPEND, discard its success reply, stop the gateway, restart it, and settle the original execution as committed without a second APPEND. The backend read, source ledger, JMAP response, and recovered ID must agree. A persistent unresolved fence without a recovery exit fails the prototype.

## Investment boundary

One isolated prototype, with a proposed ceiling of ten engineer days. The first decisive cases are APPEND committed with its tagged reply lost, and external native UID MOVE in both Maildir-to-mbox and mbox-to-Maildir directions. Kill the process at acknowledged source failpoints before the effect, after physical effect but before its identity record, between MOVE legs, after receipt but before gateway checkpoint, and after checkpoint but before the client response. A returned test error before mutation is not evidence.

Pass requires the same original execution to settle after restart without blind replay, a stable JMAP Email ID for a proven native MOVE, separate IDs for independent identical copies, intact unrelated mbox messages and flags, coherent state/change history, and no indefinite account fence. Use an independent Dovecot read and offline storage/ledger inspection as oracles. The external client's COPYUID is available only to the test oracle. Keep a fresh identical client request distinct from recovery of the original execution.

A source-side operation reservation, physical recovery, durable terminal outcome/feed, and gateway checkpoint are required for a positive result. A notification callback or EMAILID match alone cannot meet this gate. The prototype must record binary/image identity, filesystem, fsync assumptions, fault transcript, and cleanup. SIGKILL and power loss are separate claims. Production, stable release, and standards-qualified external-MOVE claims stay blocked after this prototype until the remaining P0 and client gates pass.

If mbox recovery alone exceeds the ceiling, assess Archive-only sdbox. If writer coordination or outcome settlement exceeds it, assess a shared authoritative IMAP/JMAP store.
