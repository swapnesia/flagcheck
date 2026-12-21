import hashlib
import os
import re
import subprocess
import sys
import tarfile
import zipfile
from pathlib import Path

version = sys.argv[1]
if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", version):
    raise SystemExit("Expected vX.Y.Z")

os.chdir(Path(__file__).resolve().parents[1])
out = Path("dist")
out.mkdir(exist_ok=True)
assets = []
common = [Path("LICENSE"), Path("README.md"), Path("examples/deploy.txt"),
          *sorted(Path("integrations").glob("flagcheck.*"))]

for target in ("linux/amd64", "linux/arm64", "darwin/arm64", "darwin/amd64", "windows/amd64"):
    system, arch = target.split("/")
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0")
    binary = out / ("flagcheck.exe" if system == "windows" else "flagcheck")
    subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags",
                    f"-s -w -X main.version={version}", "-o", binary, "."], check=True, env=env)
    stem = f"flagcheck_{version}_{system}_{arch}"
    entries = [(binary, binary.name), *((p, p.as_posix()) for p in common)]
    if system == "windows":
        asset = out / (stem + ".zip")
        with zipfile.ZipFile(asset, "w", zipfile.ZIP_DEFLATED) as archive:
            for file, name in entries:
                archive.write(file, name)
    else:
        asset = out / (stem + ".tar.gz")
        with tarfile.open(asset, "w:gz") as archive:
            for file, name in entries:
                info = archive.gettarinfo(str(file), name)
                info.mode = 0o755 if file == binary else 0o644
                info.uname = info.gname = ""
                with file.open("rb") as source:
                    archive.addfile(info, source)
    assets.append(asset)
    print(asset, flush=True)

vsix = out / f"flagcheck-{version[1:]}.vsix"
if not vsix.exists():
    raise SystemExit("Package the VS Code extension first")
assets.append(vsix)
with (out / "SHA256SUMS").open("w", encoding="utf-8", newline="\n") as sums:
    for file in assets:
        print(hashlib.sha256(file.read_bytes()).hexdigest(), file.name, sep="  ", file=sums)
