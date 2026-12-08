<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# jMAPelle v2026.12.1 evaluation release

This source release is for disposable Dovecot and JMAP client evaluation.
It is not a production mailbox migration or a claim of full RFC conformance.

Changes from the English-root source:
- Preserve gateway-owned move identity only with a complete COPYUID response;
  stop guessing from Message-ID or equal UIDVALIDITY.
- Do not replay a mutating IMAP command after a lost response. Stage body
  fetches and publish bytes only after a complete UIDVALIDITY-checked read.
- Add standards-based Email/parse, bodyStructure creation, Email/copy,
  Blob/copy, and precise method errors.
- Preserve Mailbox sortOrder across full sync.
- Keep Microsoft Graph accounts and contacts/calendars integration pending.

Evaluation path:
1. Pin this source tag and hash. Set GATEWAY_VERSION=2026.12.1 and build the Compose image locally with a new
   master key and disposable accounts behind a TLS reverse proxy.
2. Run mixed Maildir/mbox move, flags, push/reconnect and client navigation
   checks on disposable mail. Stop if identity or content is ambiguous.
3. Use one disposable Dovecot mailbox, then CZL Mail on Windows only after
   fixture acceptance. Keep operational mailboxes disconnected.

The raw conformance result is 267 required passes, 13 required failures,
10 skips, 5 recommended passes and no recommended failures. See the
conformance and foundation notes in this folder.
