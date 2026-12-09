<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# Qualification status, 2026-12-09

**Parked for operational JMAP MUA use.** The v2026.12.1 evaluation release remains a prerelease. No stable release, production mailbox migration, or external-move identity guarantee is claimed by this checkpoint.

The main source now requires occurrence evidence before reusing a JMAP Email ID. Matching IMAP EMAILID or message bytes alone cannot rebind an old ID. Gateway-owned moves can retain the ID when their COPYUID lineage is complete. A separate recovery-prototype branch records the missing source-side proof obligation; its current Dovecot image has no operation-to-effect ledger.

The disposable Dovecot preflight confirmed that an APPEND remained after server restart. A second fault fixture discarded the tagged APPEND reply; sending the same APPEND again produced a second message, and both remained after restart. This fixture demonstrates the retry hazard. It is not a claim that the gateway itself sent the second command or that source-side recovery has been implemented.

Before qualifying an operational account, demonstrate a committed APPEND with its success reply lost, gateway restart, and deterministic settlement of the original execution without replay. Then prove native external MOVE continuity and independent-copy separation across the intended storage formats. Finally run a disposable JMAP MUA against the intended upstream account for read, flags, create, move, push, reconnect, and recovered write outcomes. Tests on one upstream or a successful folder listing do not substitute for those gates.

The Graph client correction on this source line distinguishes failures before HTTP dispatch from uncertain effects and bounds delta pages. Graph remains outside this operational qualification.
