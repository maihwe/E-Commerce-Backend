"""Import sample listings with an existing owner's private credentials."""
import getpass
import os
from pathlib import Path
import subprocess
import urllib.parse

env = os.environ.copy()
env["BASE"] = input("Render service URL: ").strip().rstrip("/")
url = urllib.parse.urlparse(env["BASE"])
if url.scheme != "https" or not url.hostname or url.username or url.password:
    raise SystemExit("Use the HTTPS URL shown by Render")
env["SEED_EMAIL"] = input("Store account email: ").strip().lower()
env["SEED_PASSWORD"] = getpass.getpass("Store account password: ")
repo = Path(__file__).resolve().parent.parent
subprocess.run(["sh", str(repo / "seed.sh")], cwd=repo, env=env, check=True)
