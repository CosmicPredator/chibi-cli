"""Generate ignored OAuth defaults and the AES key source for builds."""

import json
import os
import re
from pathlib import Path


def main() -> None:
    """Render the credential template without printing its secret values."""
    client_id = os.environ.get("ANILIST_CLIENT_ID", "")
    client_secret = os.environ.get("ANILIST_CLIENT_SECRET", "")
    encryption_key = os.environ.get("CHIBI_TOKEN_ENCRYPTION_KEY", "")
    key_bytes = len(encryption_key.encode("utf-8")) == 32
    key_hex = re.fullmatch(r"[0-9a-fA-F]{64}", encryption_key) is not None
    if not client_id or not client_secret or not (key_bytes or key_hex):
        raise SystemExit(
            "ANILIST_CLIENT_ID and ANILIST_CLIENT_SECRET plus a 32-byte or 64-hex-character CHIBI_TOKEN_ENCRYPTION_KEY repository secret are required"
        )

    template_path = Path("internal/config/credentials.go.example")
    output_path = Path("internal/config/credentials.go")
    template = template_path.read_text(encoding="utf-8")
    source = template.replace("{{ANILIST_CLIENT_ID}}", json.dumps(client_id))
    source = source.replace("{{ANILIST_CLIENT_SECRET}}", json.dumps(client_secret))
    source = source.replace("{{CHIBI_TOKEN_ENCRYPTION_KEY}}", json.dumps(encryption_key))
    if "{{" in source:
        raise SystemExit("credential template contains an unresolved placeholder")

    output_path.write_text(source, encoding="utf-8")
    output_path.chmod(0o600)


if __name__ == "__main__":
    main()
