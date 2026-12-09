<!--
AI-NOTICE:Schema-Version=0.1
AI-NOTICE:License=AGPL-3.0-only
AI-NOTICE:Project=jMAPelle
AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
AI-NOTICE:Network-Service=AGPL Section 13 applies
-->
# jMAPelle

jMAPelle is an experimental, self-hosted JMAP mail gateway. It presents
IMAP-backed mailboxes as JMAP accounts and includes an admin interface for
account setup, app passwords, and service status. The gateway has not been
qualified for production use. The v2026.12.1 source release is for disposable
Dovecot and JMAP client evaluation; it does not publish a release image.
The [current qualification checkpoint](docs/QUALIFICATION-STATUS-2026-12-09.md)
parks operational JMAP MUA use pending source-side recovery proof.

## Implemented and pending

- The Go gateway and its IMAP/JMAP path build and have local service tests.
  Gateway-owned IMAP moves can retain JMAP identity when COPYUID is available.
  External moves without reliable provider identity may appear as a deletion
  and a new message.
- The Microsoft Graph client in `service/upstream/graphapi` implements
  folder delta and move operations, but is not connected as a gateway account
  backend. The existing Microsoft account path still uses IMAP.
- CI tests the Go service and admin web app. It does not publish images.

## Development

Run `go test ./...` for Go checks. The integration suite can use the
disposable Dovecot and SMTP fixtures in `docker-compose.test.yml`.
In `web/`, run `npm ci`, `npm run lint`,
`npm run typecheck`, `npm run i18n:check`, and `npm run build`.
The root Compose file builds the current checkout locally; it does not pull
an upstream image. See `docs/guide.md` for the current setup and
interface guide, and `docs/RELEASE-v2026.12.1.md` for the evaluation boundary.

## License and provenance

The gateway is a derivative of woodchen-ink/czlmail-gateway and remains under
GNU AGPL version 3. The license text is in `LICENSE`. AI-NOTICE headers
identify fork modifications. Mailwoman informed the Graph transport design;
its source is not included here.
