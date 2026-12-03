"""Check the production container, including login persistence across restart."""
import json
import os
import secrets
import sys
import time
import urllib.request
from http.cookies import SimpleCookie
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import urlsplit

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

class StorefrontHTML(HTMLParser):
    def __init__(self):
        super().__init__()
        self.module = None
        self.manifest = None

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "script" and attrs.get("type") == "module":
            self.module = attrs.get("src")
        if tag == "link" and attrs.get("rel") == "manifest":
            self.manifest = attrs.get("href")


def check_storefront(require_catalog=False):
    headers, index = request("/")
    assert headers.get_content_type() == "text/html"
    _, expected = request("/store/")
    assert index == expected, "The root did not open the React storefront"
    html = StorefrontHTML()
    html.feed(index.decode())
    assert html.module and html.module.startswith("/store/assets/"), "The React bundle is missing"
    headers, bundle = request(html.module)
    assert "javascript" in headers.get_content_type() and bundle
    assert html.manifest == "/store/manifest.webmanifest", "Missing storefront manifest"
    headers, body = request(html.manifest)
    assert headers.get_content_type() == "application/manifest+json"
    manifest = json.loads(body)
    assert manifest["start_url"] == "/store/" and manifest["scope"] == "/"
    _, body = request("/store/service-worker.js")
    assert b"offline.html" in body, "The storefront worker is missing"
    headers, body = request("/store/offline.html")
    assert headers.get_content_type() == "text/html" and b"offline" in body
    for icon in manifest["icons"]:
        headers, body = request(icon["src"])
        assert headers.get_content_type() == "image/png" and body.startswith(b"\x89PNG\r\n\x1a\n")
    _, body = request("/categories")
    assert json.loads(body), "The category API is empty"
    _, body = request("/products?per_page=12")
    products = json.loads(body)
    assert "data" in products and "total" in products, "The catalog API did not return a page"
    if require_catalog:
        assert products["total"] > 0, "Seed the public catalog before sharing the link"
        product = next((item for item in products["data"] or [] if item["image_path"].startswith("/shop/img/")), None)
        assert product, "The first catalog page needs at least one attached product photo"
        headers, photo = request(product["image_path"])
        assert headers.get_content_type().startswith("image/") and photo
    product_id = (products["data"] or [{"id": 1}])[0]["id"]
    _, deep_link = request(f"/store/products/{product_id}")
    assert deep_link == index, "Direct React product links must load the app"
    _, kit_page = request("/store/study-kit")
    assert kit_page == index, "The study-kit link must load the app"
    _, body = request("/study-kit")
    kit = json.loads(body)
    assert [slot["key"] for slot in kit] == ["notebook", "annotation", "power"]
    assert all(isinstance(slot["products"], list) for slot in kit)


if phase == "public":
    base = state_path.rstrip("/")
    url = urlsplit(base)
    if url.scheme != "https" or not url.hostname or url.username or url.password or url.path or url.query or url.fragment:
        raise SystemExit("Use the HTTPS service origin, without a path")
    _, body = request("/health")
    assert json.loads(body)["status"] == "ok"
    check_storefront(require_catalog=True)
    print(f"Public storefront, catalog, photos, and product links passed at {base}/store/")
    sys.exit(0)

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
    check_storefront()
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
    print("Production startup, React storefront, database migrations, and secure login passed")
elif phase == "after":
    state = json.loads(state_file.read_text())
    _, body = request("/me", cookie=state["cookie"])
    assert json.loads(body)["email"] == state["email"], "Login did not survive restart"
    request("/shop/cart", cookie=state["cookie"])
    state_file.unlink()
    print("Login survived a production server restart")
else:
    raise SystemExit("Expected before, after, or public phase")
