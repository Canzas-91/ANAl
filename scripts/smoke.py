#!/usr/bin/env python3
"""Exercise the local API and optionally verify recovery of this Compose stack."""
import argparse
import http.cookiejar
import json
from pathlib import Path
import subprocess
import time
import urllib.error
import urllib.request
import uuid

PROJECT = Path(__file__).resolve().parents[1]
PASSWORD = "Smoke-test-only " + uuid.uuid4().hex


class Browser:
    def __init__(self, base):
        self.base = base
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))

    def request(self, path, status, *, method="GET", body=None, csrf=None, origin=None, cookie=None, timeout=15):
        headers = {"Accept": "application/json"}
        if method != "GET":
            headers.update({"Origin": self.base if origin is None else origin, "X-AutoEDA-Request": "1"})
        if csrf is not None:
            headers["X-CSRF-Token"] = csrf
        if cookie is not None:
            headers["Cookie"] = cookie
        if isinstance(body, dict):
            headers["Content-Type"] = "application/json"
            body = json.dumps(body).encode()
        elif body is not None:
            headers["Content-Type"] = "text/csv"
        request = urllib.request.Request(self.base + path, data=body, headers=headers, method=method)
        try:
            response = self.opener.open(request, timeout=timeout)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            payload = response.read()
            expected = status if isinstance(status, tuple) else (status,)
            if response.status not in expected:
                raise RuntimeError(f"{method} {path}: expected HTTP {expected}, got {response.status}")
            return (json.loads(payload) if payload else None), response.headers

    def current_cookie(self):
        return "; ".join(f"{cookie.name}={cookie.value}" for cookie in self.jar)


def wait_status(base, target):
    deadline = time.monotonic() + 40
    while time.monotonic() < deadline:
        try:
            Browser(base).request("/readyz", target)
            return
        except (RuntimeError, urllib.error.URLError, TimeoutError):
            time.sleep(1)
    raise RuntimeError(f"readiness did not return HTTP {target}")


def compose(*arguments):
    subprocess.run(["docker", "compose", *arguments], cwd=PROJECT, check=True)


def recovery(browser, user_id):
    for service in ("api", "api-replica"):
        try:
            compose("stop", service)
            wait_status(browser.base, 200)
            for _ in range(3):
                result, _ = browser.request("/api/v1/auth/session", 200)
                assert result["user"]["id"] == user_id
        finally:
            compose("start", service)
            wait_status(browser.base, 200)
        print(f"PASS: session remains available without {service}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", default="http://localhost:8082")
    parser.add_argument("--resilience", action="store_true", help="stop and restart each Go API")
    args = parser.parse_args()
    base = args.base.rstrip("/")
    wait_status(base, 200)
    browser = Browser(base)
    other_device = Browser(base)
    anonymous = Browser(base)
    emails = [f"smoke-{uuid.uuid4().hex}@example.test" for _ in range(2)]
    credentials = {"email": emails[0], "password": PASSWORD}
    auth = "/api/v1/auth"
    profile = "/api/v1/profile"
    analysis = "/api/v1/analysis"

    anonymous.request(f"{auth}/session", 401)
    anonymous.request(analysis, 401, method="POST", body=b"x\n1\n")
    browser.request(f"{auth}/register", 403, method="POST", body={**credentials, "name": "Smoke"}, origin="https://invalid.example")
    first, headers = browser.request(f"{auth}/register", 201, method="POST", body={**credentials, "name": "Smoke"})
    cookie = headers["Set-Cookie"]
    assert "HttpOnly" in cookie and "SameSite=Strict" in cookie and "Path=/" in cookie
    if base.startswith("https:"):
        assert cookie.startswith("__Host-") and "Secure" in cookie
    old_cookie = browser.current_cookie()
    browser.request(f"{auth}/register", 409, method="POST", body={**credentials, "name": "Smoke"})
    browser.request(f"{auth}/login", 401, method="POST", body={**credentials, "password": "wrong-password"})
    session, _ = browser.request(f"{auth}/login", 200, method="POST", body=credentials)
    assert session["csrf"] != first["csrf"] and browser.current_cookie() != old_cookie
    anonymous.request(f"{auth}/session", 401, cookie=old_cookie)
    print("PASS: registration, credential verification, cookie flags and session rotation")

    fields = {"name": "Smoke Updated", "company": "Smoke tests", "role": "Студент", "bio": "Тест профиля"}
    browser.request(profile, 403, method="PATCH", body=fields)
    browser.request(profile, 403, method="PATCH", body=fields, csrf=session["csrf"], origin="https://invalid.example")
    current, _ = browser.request(profile, 200, method="PATCH", body=fields, csrf=session["csrf"])
    assert current["name"] == fields["name"]
    device, _ = other_device.request(f"{auth}/login", 200, method="POST", body=credentials)
    assert device["user"]["company"] == fields["company"]
    second_user, _ = anonymous.request(f"{auth}/register", 201, method="POST", body={
        "name": "Another Smoke", "email": emails[1], "password": PASSWORD,
    })
    anonymous.request(profile, 400, method="PATCH", body={**fields, "id": current["id"]}, csrf=second_user["csrf"])
    anonymous_profile, _ = anonymous.request(f"{auth}/session", 200)
    assert anonymous_profile["user"]["id"] != current["id"]
    print("PASS: CSRF, persisted profile, and account isolation")

    browser.request(analysis, 422, method="POST", body=b"x,x\n1,2\n", csrf=session["csrf"])
    response, _ = browser.request(
        analysis, 200, method="POST",
        body="x;y;label\r\n1;2;x\r\n2;4;y\r\n3;;x\r\n4;8;x\r\n100;200;y\r\n".encode(),
        csrf=session["csrf"],
    )
    report = response["report"]
    assert report["rows"] == 5 and report["missing"] == 1 and report["outliers"] == 2
    assert abs(report["correlations"][0]["values"][1]["value"] - 1) < 1e-12
    assert response["data"]["rows"][2][1] == ""
    compact, _ = browser.request(
        analysis + "?view=preview&delimiter=auto", 200, method="POST",
        body="name;Revenue, RUB\nKazan;100\nMoscow;200\n".encode(), csrf=session["csrf"],
    )
    assert compact["delimiter"] == "semicolon" and compact["data"]["rows"][1][1] == "200"
    print("PASS: CSV validation, parse, missing cells, outliers, and correlations")

    separate = Browser(base)
    second_credentials = {"email": emails[1], "password": PASSWORD}
    for _ in range(6):
        separate.request(f"{auth}/login", 200, method="POST", body=second_credentials)
    for _ in range(5):
        separate.request(f"{auth}/login", 401, method="POST", body={**second_credentials, "password": "wrong-password"})
    _, cooldown = separate.request(f"{auth}/login", 429, method="POST", body=second_credentials)
    assert 1 <= int(cooldown["Retry-After"]) <= 15
    print("PASS: successful logins do not count as failures; cooldown reports Retry-After")

    if args.resilience:
        recovery(browser, current["id"])

    browser.request(f"{auth}/logout-all", 204, method="POST", csrf=session["csrf"])
    browser.request(f"{auth}/session", 401)
    other_device.request(f"{auth}/session", 401)
    session, _ = browser.request(f"{auth}/login", 200, method="POST", body=credentials)
    logout_cookie = browser.current_cookie()
    browser.request(f"{auth}/logout", 204, method="POST", csrf=session["csrf"])
    Browser(base).request(f"{auth}/session", 401, cookie=logout_cookie)
    anonymous.request(f"{auth}/logout-all", 204, method="POST", csrf=second_user["csrf"])
    separate.request(f"{auth}/session", 401)
    print("PASS: logout revokes server-side sessions on this device and on all devices")


if __name__ == "__main__":
    main()
