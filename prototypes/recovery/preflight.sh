#!/usr/bin/env bash
# AI-NOTICE:Schema-Version=0.1
# AI-NOTICE:License=AGPL-3.0-only
# AI-NOTICE:Project=jMAPelle
# AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
# AI-NOTICE:Network-Service=AGPL Section 13 applies
set -euo pipefail
cd "$(dirname "$0")/../.."
if docker ps -a --filter name=jmapelle-recovery-poc --format '{{.Names}}' | grep -q . ||
   docker volume ls --filter name=jmapelle-recovery-poc --format '{{.Name}}' | grep -q .; then
  echo "Refusing to reuse an existing fixture" >&2
  exit 1
fi
cleanup() {
  result=$?
  trap - EXIT
  docker compose -f docker-compose.recovery.test.yml down -v >/dev/null 2>&1 || true
  if docker ps -a --filter name=jmapelle-recovery-poc --format '{{.Names}}' | grep -q . ||
     docker volume ls --filter name=jmapelle-recovery-poc --format '{{.Name}}' | grep -q .; then
    echo "Fixture cleanup incomplete" >&2
    exit 1
  fi
  echo "fixture_cleanup=complete"
  exit "$result"
}
trap cleanup EXIT
docker compose -f docker-compose.recovery.test.yml config --quiet
docker compose -f docker-compose.recovery.test.yml up -d >/dev/null
cid=$(docker compose -f docker-compose.recovery.test.yml ps -q dovecot)
test -n "$cid"
version=$(docker compose -f docker-compose.recovery.test.yml exec -T dovecot dovecot --version)
test "$version" = "2.4.2 (0962ed2104)"
mount_type=$(docker inspect "$cid" --format '{{range .Mounts}}{{if eq .Destination "/srv/vmail"}}{{.Type}}{{end}}{{end}}')
test "$mount_type" = volume
port=$(docker compose -f docker-compose.recovery.test.yml port dovecot 143 | cut -d: -f2)
test -n "$port"
echo "dovecot_version=$version"
echo "dovecot_image_id=$(docker inspect "$cid" --format '{{.Image}}')"
echo "dovecot_binary_sha256=$(docker cp "$cid:/dovecot/sbin/dovecot" - | tar -xO | sha256sum | cut -d' ' -f1)"
echo "mail_storage=$mount_type"
TEST_PORT="$port" python3 - <<'PY'
import imaplib
import os
import time

port = int(os.environ["TEST_PORT"])
deadline = time.monotonic() + 15
while True:
    try:
        client = imaplib.IMAP4("127.0.0.1", port)
        client.login("alice", "alice-pass")
        break
    except (OSError, imaplib.IMAP4.error):
        if time.monotonic() >= deadline:
            raise
        time.sleep(0.25)
with client:
    code, _ = client.append("INBOX", None, None,
        b"From: sender@example.test\r\nTo: alice@example.test\r\nSubject: fixture\r\n\r\nbody\r\n")
    assert code == "OK", code
    code, data = client.select("INBOX")
    assert code == "OK" and data == [b"1"], (code, data)
print("before_restart=1")
PY
docker compose -f docker-compose.recovery.test.yml restart dovecot >/dev/null
port=$(docker compose -f docker-compose.recovery.test.yml port dovecot 143 | cut -d: -f2)
test -n "$port"
TEST_PORT="$port" python3 - <<'PY'
import imaplib
import os
import time

port = int(os.environ["TEST_PORT"])
deadline = time.monotonic() + 15
while True:
    try:
        with imaplib.IMAP4("127.0.0.1", port) as client:
            client.login("alice", "alice-pass")
            code, data = client.select("INBOX")
            assert code == "OK" and data == [b"1"], (code, data)
        break
    except (OSError, imaplib.IMAP4.error):
        if time.monotonic() >= deadline:
            raise
        time.sleep(0.25)
print("after_restart=1")
PY

TEST_PORT="$port" python3 prototypes/recovery/lost_append.py
docker compose -f docker-compose.recovery.test.yml restart dovecot >/dev/null
port=$(docker compose -f docker-compose.recovery.test.yml port dovecot 143 | cut -d: -f2)
test -n "$port"
TEST_PORT="$port" python3 - <<'PYVERIFY'
import imaplib
import os
import time

port = int(os.environ["TEST_PORT"])
deadline = time.monotonic() + 15
while True:
    try:
        with imaplib.IMAP4("127.0.0.1", port) as witness:
            witness.login("alice", "alice-pass")
            code, data = witness.select("INBOX")
            assert code == "OK" and data == [b"2"], (code, data)
        break
    except (OSError, imaplib.IMAP4.error):
        if time.monotonic() >= deadline:
            raise
        time.sleep(0.25)
print("lost_append_after_restart=2")
PYVERIFY
