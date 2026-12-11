"""Generate the ignored OAuth defaults source file for CI and release builds."""

import json
import os
from pathlib import Path


def main() -> None:
    """Render the credential template without printing its secret values."""
    client_id = os.environ.get("ANILIST_CLIENT_ID", "")
    client_secret = os.environ.get("ANILIST_CLIENT_SECRET", "")
    if not client_id or not client_secret:
        raise SystemExit(
            "ANILIST_CLIENT_ID and ANILIST_CLIENT_SECRET repository secrets are required"
        )

    template_path = Path("internal/config/credentials.go.example")
    output_path = Path("internal/config/credentials.go")
    template = template_path.read_text(encoding="utf-8")
    source = template.replace("{{ANILIST_CLIENT_ID}}", json.dumps(client_id))
    source = source.replace("{{ANILIST_CLIENT_SECRET}}", json.dumps(client_secret))
    if "{{ANILIST_CLIENT_" in source:
        raise SystemExit("credential template contains an unresolved placeholder")

    output_path.write_text(source, encoding="utf-8")
    output_path.chmod(0o600)


if __name__ == "__main__":
    main()
