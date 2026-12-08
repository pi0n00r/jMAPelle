// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies
// Links to the guide in this repository. The anchor check verifies these headings.
const BASE = "https://github.com/pi0n00r/jMAPelle/blob/main/docs/"

const DOCS = {
  imap: "4-add-an-imap-mailbox",
  proxy: "socks5-proxy",
  googleApp: "51-create-the-oauth-client-in-google-cloud",
  gmail: "52-add-a-gmail-mailbox",
  microsoftApp: "61-register-the-app-in-microsoft-entra",
  microsoft: "63-add-a-microsoft-mailbox",
  adminConsent: "64-organisations-that-block-user-consent",
  exchangeDisabled: "65-exchange-has-imap-or-smtp-auth-turned-off",
  sentCopy: "71-sent-copy",
  identities: "72-sending-identities",
  signIn: "8-sign-in-from-a-jmap-client",
  statuses: "statuses-and-what-to-do",
  testCodes: "connection-test-codes",
  oauthErrors: "gmail-and-microsoft-sign-in-errors",
  upgrade: "10-upgrades-and-backups",
} as const

export type DocTopic = keyof typeof DOCS

export function docUrl(topic: DocTopic): string {
  return BASE + "guide.md#" + DOCS[topic]
}

export const DOC_ANCHORS = DOCS
