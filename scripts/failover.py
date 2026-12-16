#!/usr/bin/env python3
"""Crash the current local PostgreSQL primary and verify automatic failover."""
import argparse
import socket
import subprocess
import time
import urllib.error
import uuid

from smoke import Browser, PROJECT, wait_status

NODES = ("pg-a", "pg-b")
AUTH = "/api/v1/auth"
PROFILE = "/api/v1/profile"


def compose(*args, capture=False, check=True):
    return subprocess.run(
        ["docker", "compose", *args], cwd=PROJECT, check=check, text=True,
        capture_output=capture, timeout=60,
    )


def sql(node, query):
    result = compose(
        "exec", "-T", node, "sh", "-ec",
        'PGPASSWORD=$(cat /run/secrets/db_owner_password) exec psql -XAt -v ON_ERROR_STOP=1 '
        '-U autoeda_owner -d autoeda -c "$1"',
        "postgres-check", query, capture=True, check=False,
    )
    return result.stdout.strip() if result.returncode == 0 else None


def wait_synchronous(primary=None):
    deadline = time.monotonic() + 70
    while time.monotonic() < deadline:
        for node in (primary,) if primary else NODES:
            replica = next(other for other in NODES if other != node)
            sync_peer = sql(
                node,
                "SELECT application_name FROM pg_stat_replication "
                "WHERE state = 'streaming' AND sync_state = 'sync' "
                "AND current_setting('synchronous_commit') = 'remote_apply' "
                "AND NOT pg_is_in_recovery()",
            )
            if sync_peer == replica and sql(replica, "SELECT pg_is_in_recovery()") == "t":
                return node, replica
        time.sleep(0.5)
    raise RuntimeError("Two PostgreSQL nodes did not reach synchronous replication")


def wait_session(browser, expected_id):
    deadline = time.monotonic() + 65
    while time.monotonic() < deadline:
        try:
            response, headers = browser.request(f"{AUTH}/session", (200, 502, 503, 504), timeout=3)
        except (urllib.error.URLError, socket.timeout, ConnectionError):
            time.sleep(0.25)
            continue
        if response and "user" in response:
            if response["user"]["id"] != expected_id or headers.get("Set-Cookie"):
                raise RuntimeError("The original cookie did not resume the same session")
            return response
        time.sleep(0.25)
    raise RuntimeError("The existing session did not recover after the primary crashed")


def check_routers(browser, user_id):
    for router in ("db-router", "db-router-replica"):
        started = time.monotonic()
        try:
            compose("kill", "-s", "SIGKILL", router)
            session = wait_session(browser, user_id)
            deadline = time.monotonic() + 10
            suffix = f"verified {router}"
            profile = {field: session["user"][field] for field in ("name", "company", "role", "bio")}
            while True:
                result, _ = browser.request(PROFILE, (200, 502, 503, 504), method="PATCH",
                                            csrf=session["csrf"], body={**profile, "bio": suffix})
                if result and result.get("bio") == suffix:
                    break
                if time.monotonic() >= deadline:
                    raise RuntimeError(f"Profile write did not resume without {router}")
                time.sleep(0.25)
            if compose("ps", "--status", "running", "--quiet", router, capture=True).stdout.strip():
                raise RuntimeError(f"{router} restarted before fallback was verified")
            print(f"PASS: session and profile write work without {router} after {time.monotonic() - started:.1f} s", flush=True)
        finally:
            compose("start", router)
            compose("exec", "-T", router, "sh", "-ec",
                    'for i in 1 2 3 4 5 6 7 8 9 10; do wget -q --spider http://127.0.0.1:8404/ && exit 0; sleep 1; done; exit 1')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", default="http://localhost:8082")
    args = parser.parse_args()
    base = args.base.rstrip("/")
    wait_status(base, 200)
    primary, standby = wait_synchronous()
    browser = Browser(base)
    unique = uuid.uuid4().hex
    credentials = {"email": f"failover-{unique}@example.test", "password": f"AutoEDA synthetic {unique}"}
    session, _ = browser.request(f"{AUTH}/register", 201, method="POST", body={"name": "Проверка репликации", **credentials})
    profile = {"name": "До сбоя", "company": "", "role": "Студент", "bio": unique}
    browser.request(PROFILE, 200, method="PATCH", csrf=session["csrf"], body=profile)
    original_cookie = browser.current_cookie()
    print(f"PASS: {primary} is primary, {standby} is synchronous; new session and profile change confirmed", flush=True)

    started = time.monotonic()
    try:
        compose("kill", "-s", "SIGKILL", primary)
        restored = wait_session(browser, session["user"]["id"])
        elapsed = time.monotonic() - started
        if compose("ps", "--status", "running", "--quiet", primary, capture=True).stdout.strip():
            raise RuntimeError("The crashed node was unexpectedly running during the failover check")
        if sql(standby, "SELECT pg_is_in_recovery()") != "f":
            raise RuntimeError("The standby was not promoted")
        if browser.current_cookie() != original_cookie or restored["csrf"] != session["csrf"]:
            raise RuntimeError("Session credentials changed during failover")
        if restored["user"]["bio"] != unique or restored["user"]["name"] != profile["name"]:
            raise RuntimeError("A confirmed profile update was lost")
        print(f"PASS: {standby} promoted automatically; the original session worked after {elapsed:.1f} s", flush=True)

        updated, _ = browser.request(PROFILE, 200, method="PATCH", csrf=restored["csrf"], body={**profile, "name": "После сбоя"})
        if updated["name"] != "После сбоя":
            raise RuntimeError("The promoted primary did not accept a profile update")
        analysis, _ = browser.request("/api/v1/analysis", 200, method="POST", csrf=restored["csrf"], body=b"x,y\n1,2\n3,6\n")
        if analysis["report"]["rows"] != 2:
            raise RuntimeError("CSV analysis failed after failover")
        print("PASS: profile write and CSV analysis succeed with the failed node still down", flush=True)
    finally:
        compose("start", primary)

    wait_synchronous(primary=standby)
    current, _ = browser.request(f"{AUTH}/session", 200)
    if current["user"]["name"] != "После сбоя":
        raise RuntimeError("The post-failover update did not survive rejoin")
    print(f"PASS: {primary} rejoined as synchronous standby", flush=True)
    check_routers(browser, current["user"]["id"])
    browser.request(f"{AUTH}/logout", 204, method="POST", csrf=current["csrf"])
    Browser(base).request(f"{AUTH}/session", 401, cookie=original_cookie)
    print("PASS: the restored session was revoked on logout", flush=True)


if __name__ == "__main__":
    main()
