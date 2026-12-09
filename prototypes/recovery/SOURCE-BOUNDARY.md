<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# Source boundary for the first recovery proof

Status: **unproved**. The disposable Dovecot fixture demonstrates mailbox
persistence and a committed APPEND whose tagged reply the actor never reads.
It does not establish operation-to-occurrence recovery for jMAPelle.

## Pinned observations

- Dovecot 2.4.2 src/imap/cmd-append.c, cmd_append_finish_parsing:
  mailbox_transaction_commit_get_changes precedes construction of the
  tagged APPENDUID response. Commit can therefore precede reply receipt.
- src/plugins/notify/notify-storage.c, notify_transaction_commit:
  the wrapped storage commit returns before notification callbacks run.
  A callback plus a separate log is not automatically commit-coupled.
- src/imap/cmd-copy.c, cmd_copy_full:
  destination commit precedes source removal and sync for cross-mailbox MOVE.
  A destination-only record cannot prove completed MOVE.
- src/lib-storage/index/maildir/maildir-storage.c advertises
  HAVE_MAIL_SAVE_GUIDS; src/lib-storage/index/mbox/mbox-storage.c does
  not. A design that depends on caller-set save GUIDs is not yet a
  Maildir-and-mbox design.
- Current jMAPelle service/upstream/imap/write.go returns an upstream
  unreachable error for a committed APPEND without APPENDUID; in
  service/mail/email_create.go, resp.wrote becomes true only after
  full Append success. This can feed an ordinary method error through
  service/mail/set.go despite an effect that may have committed.

These observations identify the gap. They do not prove that no Dovecot
extension can close it.

## Required source contract

1. A stable execution ID and exact operands are durably reserved before
   dispatch. The source executor must recognize that ID; an IMAP client-side
   UUID by itself is insufficient.
2. The gateway durably marks the attempt dispatch-uncertain before sending.
   A crash after send but before a later journal update must remain
   recoverable as uncertain.
3. The source records or reconstructs the exact mailbox occurrence and
   outcome, even if the physical storage effect precedes a separate journal
   write. It must distinguish no effect, effect committed, and still
   unresolved, including each member of a multi-message MOVE.
4. A replayed execution ID cannot create a second occurrence. A new
   independent client request must not be collapsed into the old attempt.
5. The source exposes an ordered, durable result feed with a committed
   frontier and gap detection. The gateway commits consumed cursor, JMAP ID
   mapping, and change history together.
6. Every relevant writer participates or runs behind an enforced maintenance
   barrier. Gateway-only tagging cannot classify an independent IMAP MOVE.

## Test oracle

The first executable source extension must be faulted after physical APPEND
commit but before the normal success reply, then killed and restarted. It must
settle the **same execution** as committed with one backend occurrence. A
second independent identical request must create a second occurrence.
Content digests and EMAILID are verification data, never continuity proof.

After APPEND passes, run external native MOVE in both mixed-storage
directions. Test independent identical copies, source/destination partial
commit, and exact retained JMAP ID. Preserve a fault transcript, storage
inspection, source-ledger inspection, and API readback for each case.

preflight.sh is a fixture check only. Its lost-reply case deliberately
discards the tagged response while an independent IMAP connection observes
the committed effect; it does not simulate a jMAPelle restart or source
ledger recovery.
