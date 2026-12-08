<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# Foundation decision: Dovecot-backed JMAP

The first deployable evaluation release retains Dovecot as the mail store,
including daily Maildir and archival mbox namespaces. It uses IMAP for mailbox
operations. Gateway-owned IDs are account scoped. A gateway-initiated MOVE
retains an Email ID only when Dovecot returns a complete COPYUID map.
An unproved move is left for resynchronization. External cross-format moves
may appear as deletion and creation. Neither Message-ID nor matching content
is an identity proof.

| Candidate | Protocol benefit | Dovecot Maildir/mbox fit | Decision |
| --- | --- | --- | --- |
| Current CZL-derived Go service | Existing accounts, IMAP adapter, gateway index, and JMAP runtime | Directly serves Dovecot namespaces over IMAP | Keep for a bounded evaluation release after integrity repairs and independent conformance. |
| naust-jmap at 5ecc6785197ada57e910253345143b3b94e7cd35 | Modular Go JMAP dispatch, objects, states, and push | Its storage backend is ordered key-value Get/Scan/atomic WriteBatch, not an IMAP/Dovecot mailbox interface. Its mail module ingests into its own object store. | Evaluate its runtime later as a replaceable component. A Dovecot adapter and identity model remain necessary. |
| Stalwart Community | Native JMAP mail server and useful disposable standards control | Its own mail metadata/blob store changes the live storage contract | Use as a conformance control, not an implicit Dovecot migration. |

This decision does not qualify the CZL-derived base for production. The pinned
conformance report and mixed Maildir/mbox integrity tests are release evidence.
The Graph path is not wired as an account backend; Nextcloud contacts and
calendars are outside this mail-only release.

References:
- RFC 8620: https://www.rfc-editor.org/rfc/rfc8620.html
- RFC 8621: https://www.rfc-editor.org/rfc/rfc8621.html
- naust-jmap: https://github.com/naust-mail/naust-jmap/tree/5ecc6785197ada57e910253345143b3b94e7cd35
- naust storage API: https://github.com/naust-mail/naust-jmap/blob/5ecc6785197ada57e910253345143b3b94e7cd35/core/providers/backend/backend.go
- Stalwart storage: https://stalw.art/docs/storage/
