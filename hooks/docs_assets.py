"""Build local browser diagram assets; never performs recovery or reads credentials."""
from pathlib import Path
import subprocess


def on_pre_build(config):
    root = Path(config.config_file_path).resolve().parent
    subprocess.run(["node", "scripts/build-docs-assets.mjs"], cwd=root, check=True)
