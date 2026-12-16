"""Check a uv project's installed wheel from outside its source tree."""

import argparse
import os
import subprocess
import tempfile
from pathlib import Path


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path)
    parser.add_argument("--forbid", action="append", default=[], metavar="IMPORT_NAME")
    parser.add_argument("command", nargs="+", help="after --, e.g. python-app Ada")
    args = parser.parse_args()
    project = args.project.resolve()
    command, *arguments = args.command
    if Path(command).name != command or command in (".", ".."):
        parser.error("use a command name without a path")
    subprocess.run(["uv", "lock", "--check"], cwd=project, check=True)
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        dist = root / "dist"
        subprocess.run(["uv", "build", "--out-dir", dist], cwd=project, check=True)
        (wheel,) = dist.glob("*.whl")
        subprocess.run(["uv", "venv", root / "env"], cwd=project, check=True)
        windows = os.name == "nt"
        scripts = root / "env" / ("Scripts" if windows else "bin")
        python = scripts / ("python.exe" if windows else "python")
        subprocess.run(
            ["uv", "pip", "install", "--python", python, wheel], cwd=root, check=True
        )
        env = os.environ.copy()
        env.pop("PYTHONPATH", None)
        env.pop("PYTHONHOME", None)
        env["VIRTUAL_ENV"] = str(root / "env")
        env["PATH"] = os.pathsep.join([str(scripts), env.get("PATH", "")])
        if args.forbid:
            check = (
                "from importlib.util import find_spec\n"
                "import sys\n"
                "for name in sys.argv[1:]:\n"
                "    if find_spec(name) is not None:\n"
                "        sys.exit('Unexpected import: ' + name)"
            )
            subprocess.run(
                [python, "-I", "-c", check, *args.forbid], cwd=root, env=env, check=True
            )
        executable = scripts / (command + ".exe" if windows else command)
        subprocess.run([executable, *arguments], cwd=root, env=env, check=True)


if __name__ == "__main__":
    main()
