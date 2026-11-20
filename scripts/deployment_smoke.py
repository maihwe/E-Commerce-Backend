"""Check the production container, including login persistence across restart."""
import json
import os
import secrets
import sys
import time
import urllib.request
from http.cookies import SimpleCookie
from pathlib import Path

base = "http://127.0.0.1:10000"
phase, state_path = sys.argv[1:]
state_file = Path(state_path)

def request(path, payload=None, cookie=None):
    headers = {}
    if cookie:
        headers["Cookie"] = cookie
    data = None
    if payload is not None:
        data = json.dumps(payload).encode()
        headers["Content-Type"] = "application/json"
    with urllib.request.urlopen(urllib.request.Request(base + path, data=data, headers=headers), timeout=5) as response:
        return response.headers, response.read()

for attempt in range(30):
    try:
        _, body = request("/health")
        assert json.loads(body)["status"] == "ok"
        break
    except Exception:
        if attempt == 29:
            raise
        time.sleep(1)

if phase == "before":
    email = "container-smoke@example.test"
    password = secrets.token_urlsafe(24)
    request("/register", {"name": "Container smoke", "email": email, "password": password})
    headers, _ = request("/login", {"email": email, "password": password})
    cookies = SimpleCookie(headers["Set-Cookie"])
    session = cookies["session_token"]
    assert session["secure"] and session["httponly"], "Production cookie protections missing"
    cookie = "session_token=" + session.value
    _, body = request("/me", cookie=cookie)
    assert json.loads(body)["email"] == email
    descriptor = os.open(state_file, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(descriptor, "w") as output:
        json.dump({"email": email, "cookie": cookie}, output)
    print("Production startup, database migrations, and secure login passed")
elif phase == "after":
    state = json.loads(state_file.read_text())
    _, body = request("/me", cookie=state["cookie"])
    assert json.loads(body)["email"] == state["email"], "Login did not survive restart"
    request("/shop/cart", cookie=state["cookie"])
    state_file.unlink()
    print("Login survived a production container restart")
else:
    raise SystemExit("Expected before or after phase")
