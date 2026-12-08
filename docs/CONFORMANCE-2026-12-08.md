<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# Independent JMAP conformance, 2026-12-08

The pinned jmapio/jmap-test-suite revision is
0f2c117dc5f3621bfa50cb0b8b4d4ac87a4154be. The only suite-source change
was a test-harness EventSource abort guard; no assertion changed. Both runs
used an in-process jMAPelle gateway and disposable Dovecot 2.4.2 accounts on
a nonproduction build host. No production mailbox or persistent mail store was used. The final
run configured two disposable accounts so cross-account copy could execute.

| Run | Required pass | Required fail | Recommended pass | Recommended fail | Skip | Raw total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Public English-root baseline 16f9627 | 232 | 43 | 3 | 2 | 15 | 295 |
| Repair candidate, two accounts | 267 | 13 | 5 | 0 | 10 | 295 |

The final raw report is retained as conformance-report-2026-12-08.json.gz in
the private release evidence folder. Counts are unadjusted.

The 13 required failures are nine Mailbox/Email queryChanges cases and four
cases that try to use a message in multiple mailboxes or rely on that failed
fixture. The gateway advertises canCalculateChanges=false and
maxMailboxesPerEmail=1 for generic IMAP. It returns cannotCalculateChanges
for the former and rejects the latter. The suite invokes these calls anyway.
These failures must remain visible; they do not qualify multi-mailbox behavior.

This result supports disposable client evaluation, subject to the integrity
and client gates. It is not a full RFC pass or production mailbox acceptance.

Companion tests cover lost APPEND response without replay, partial fetch with
no published partial bytes, UIDVALIDITY reset without reuse of an old Email ID,
external rename without a false identity guess, gateway MOVE identity with
COPYUID, and mixed Maildir-to-mbox moves. Cross-account Email/copy and Blob/copy
were tested on disposable accounts. Push/reconnect, flags, and a real client
still require acceptance before connecting an operational mailbox.

References:
- Suite: https://github.com/jmapio/jmap-test-suite/tree/0f2c117dc5f3621bfa50cb0b8b4d4ac87a4154be
- JMAP Core: https://www.rfc-editor.org/rfc/rfc8620.html
- JMAP Mail: https://www.rfc-editor.org/rfc/rfc8621.html
