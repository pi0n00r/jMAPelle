<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# jmap-perl comparison for the identity and recovery profile

Source pin: jmapio/jmap-perl 05b71dfa21730ff624e0f2fa44a8377cc1425a29.
This is a source comparison, not an executed interoperability result.
No jmap-perl code is copied into this AGPL repository.

| Area | Pinned jmap-perl behavior | jMAPelle prototype rule |
| --- | --- | --- |
| JMAP Email ID from IMAP | JMAP/ImapDB.pm _msgid_for returns EMAILID when present; otherwise it hashes envelope and RFC822.SIZE. t/msgid.t asserts this. | Keep a private occurrence ID. Equal EMAILID, bytes, or envelope is not proof that separately mutable copies are the same Email. |
| Gateway-initiated move | JMAP/Sync/Common.pm imap_move prefers native MOVE when advertised, with COPY/STORE/EXPUNGE fallback; JMAP/ImapDB.pm uses that path. | Prefer native MOVE and retain ID only from an authoritative operation result. Treat fallback as separately specified semantics, with partial-effect recovery. |
| APPEND | JMAP/Sync/Common.pm imap_append reads APPENDUID and JMAP/ImapDB.pm import_message uses the returned UID for sync. | Reserve a durable execution ID before dispatch. Mark dispatch uncertain durably before send. A missing reply cannot establish no effect. Recover from source-side operation-to-occurrence evidence. |
| Comparative testing | bin/run-jmap-tests.sh supports the JMAP test suite and a direct Cyrus route. | Reuse the independent black-box conformance method and add source-fault tests for identical copies, lost replies, restart, and mixed Maildir/mbox moves. |

The shared ground is standards-led behavior, independent conformance tests,
native IMAP operations where they have a qualified result, and transparent
failure limits. The two implementations need not share an internal identity
algorithm. In particular, RFC 8474 permits distinct mutable messages to
share EMAILID. Reusing EMAILID as the JMAP Email ID would not satisfy this
profile's occurrence model without additional provider-specific guarantees.

The unresolved question for both IMAP-backed gateways is how an independent
observer obtains authoritative lineage for a move performed by another
client. Compare implementation behavior against the same test oracle before
claiming agreement. Do not treat a code comment or a conformance pass that
does not exercise the fault as the answer.
