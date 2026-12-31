# AI-NOTICE:Schema-Version=0.1
# AI-NOTICE:License=AGPL-3.0-only
# AI-NOTICE:Project=jMAPelle
# AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
# AI-NOTICE:Network-Service=AGPL Section 13 applies
"""Prove that Dovecot can commit APPEND while the actor discards its reply.

This is a disposable backend fixture test, not a jMAPelle recovery test.
"""
import imaplib
import os
import socket
import time

port = int(os.environ["TEST_PORT"])
payload = (
    b"From: sender@example.test\r\n"
    b"To: alice@example.test\r\n"
    b"Subject: lost-reply-fixture\r\n"
    b"\r\nbody\r\n"
)


def expect_line(reader, prefix: bytes) -> bytes:
    while True:
        line = reader.readline()
        if not line:
            raise RuntimeError("IMAP connection closed before expected response")
        if line.startswith(prefix):
            return line


with socket.create_connection(("127.0.0.1", port), timeout=5) as actor:
    actor.settimeout(5)
    reader = actor.makefile("rb")
    assert reader.readline().startswith(b"* OK ")
    actor.sendall(b"a1 LOGIN alice alice-pass\r\n")
    assert b"OK" in expect_line(reader, b"a1 ")
    actor.sendall(b"a2 APPEND INBOX {" + str(len(payload)).encode() + b"}\r\n")
    assert expect_line(reader, b"+").startswith(b"+")
    actor.sendall(payload + b"\r\n")
    # Never read the a2 tagged response. An independent connection checks effect.
    deadline = time.monotonic() + 15
    while True:
        with imaplib.IMAP4("127.0.0.1", port) as witness:
            witness.login("alice", "alice-pass")
            code, data = witness.select("INBOX")
            if code == "OK" and data == [b"2"]:
                break
        if time.monotonic() >= deadline:
            raise RuntimeError("APPEND effect not observed by independent witness")
        time.sleep(0.25)
    reader.close()

print("lost_append_effect=committed")
print("tagged_reply_consumed=false")
