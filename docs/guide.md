<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# jMAPelle guide

jMAPelle is experimental. The current repository can be built locally for
development, but there is no published jMAPelle image or production
qualification. The gateway serves JMAP over HTTP behind a TLS reverse proxy.
The admin interface is at `/admin/`.

## Development setup

Build the current checkout with `docker compose build`. Set
`GATEWAY_MASTER_KEY` to a generated 32-byte base64 value and
`GATEWAY_BASE_URL` to the public HTTPS origin before starting the
service. Keep the master key with the data volume: stored mailbox credentials
and tokens depend on both. Use the Compose file and application code in this
repository as the source for supported settings. The repository does not
provide an upstream image tag.

## 4 Add an IMAP mailbox

In My mailboxes, add the IMAP server, SMTP server, account name, and
credentials. Use TLS or STARTTLS. Test the connection before saving. Each
mailbox becomes a separate JMAP account. Check the result in the mailbox
status panel before using it from a client.

### SOCKS5 proxy

A proxy can be configured for an individual mailbox or as a gateway default.
Verify connectivity and credential handling with the connection test. A
proxy setting changes the gateway's outbound route for that mailbox.

## 5.1 Create the OAuth client in Google Cloud

An administrator enters the Google OAuth client details in OAuth apps. Use
the redirect URI shown by the interface and enable the scopes it requests.
Keep the client secret private. This setup is shared by users of that gateway.

## 5.2 Add a Gmail mailbox

Add the mailbox in My mailboxes and complete the provider authorization flow.
Confirm the returned account and mailbox status before using it from JMAP.

## 6.1 Register the app in Microsoft Entra

An administrator enters the Microsoft app details in OAuth apps. Use the
redirect URI and permissions shown by the interface. The present Microsoft
mailbox route uses IMAP; the Graph transport is not yet a selectable backend.

## 6.3 Add a Microsoft mailbox

Add the account in My mailboxes, authorize it, and inspect the connection
result. Do not assume that the standalone Graph client is in use.

## 6.4 Organisations that block user consent

If authorization is denied by organization policy, an administrator must
review the app permissions and consent process in that tenant. The gateway
cannot override that policy.

## 6.5 Exchange has IMAP or SMTP AUTH turned off

The current Microsoft mailbox path needs the relevant IMAP and SMTP access.
If either is disabled, inspect the connection result and change the provider
configuration only through the tenant administrator.

## 7.1 Sent copy

The gateway can keep a sent copy in the selected upstream mailbox. Test this
with a disposable message before relying on the behavior for a new provider.

## 7.2 Sending identities

The configured identity controls the From address offered to JMAP clients.
An alias must be valid for the upstream mailbox and submission service.
Check the resulting From address and sent copy after setup.

## 8 Sign in from a JMAP client

Create an app password in the admin interface. Add the gateway HTTPS origin,
your gateway account email, and that app password in a JMAP client. The
password appears once and can be revoked. The admin password is separate.

## Statuses and what to do

The mailbox status view reports connection and sync state. If a mailbox is
paused or needs reauthorization, use its action in My mailboxes and retest.
Consult the associated error and time before changing settings.

## Connection test codes

A connection test can report DNS, network, TLS, authentication, or provider
errors. Read the displayed code and message together; a successful TCP
connection alone does not prove mailbox or submission access.

## Gmail and Microsoft sign-in errors

A rejected authorization may reflect a redirect URI mismatch, missing
permissions, expired client secret, tenant consent policy, or a wrong
provider account. Compare the error with the configured OAuth app and
provider account before retrying.

## 10 Upgrades and backups

Keep a recoverable copy of the gateway data volume and its matching
`GATEWAY_MASTER_KEY` before upgrading. Build and test the new checkout
locally, then verify mailbox status and a JMAP sign-in after the change.
Do not substitute an upstream image for a jMAPelle build.
