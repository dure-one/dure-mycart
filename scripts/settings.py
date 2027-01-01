#!/usr/bin/env python3
"""
mycart settings backup & restore

Usage:
  python3 scripts/settings.py backup [--out settings-backup.json]
  python3 scripts/settings.py restore --in settings-backup.json [--dry-run]

Auth: set MYCART_EMAIL / MYCART_PASSWORD env vars, or edit DEFAULTS below.
      Or set MYCART_TOKEN to skip login.
"""

import json
import os
import sys
import urllib.request
import urllib.error
from datetime import datetime, timezone

BASE = os.getenv("MYCART_BASE", "http://localhost:8080")
EMAIL = os.getenv("MYCART_EMAIL", "nikescar@gmail.com")
PASSWORD = os.getenv("MYCART_PASSWORD", "")
TOKEN = os.getenv("MYCART_TOKEN", "")

# Never returned by GET — write-only secrets
SKIP_GET = {"password", "account_jwt_secret"}

# Protected — not writable via PATCH /:key
SKIP_PATCH = {"installed", "jwt_secret", "account_jwt_secret", "password"}

# Written only via their own group endpoint, not PATCH /:key
GROUP_ONLY = {"branding_logo", "branding_favicon", "branding_tagline", "waf_iplists"}

# All known simple setting keys (fetched individually)
ALL_KEYS = [
    "account_enabled", "account_jwt_expire_hours",
    "branding_tagline",
    "coinbase_active", "coinbase_api_key",
    "currency", "date_time_format", "domain",
    "dureone_business_address", "dureone_business_name",
    "dureone_business_reg_number", "dureone_customer_service",
    "dureone_ecommerce_license", "dureone_email",
    "dureone_enabled", "dureone_representative",
    "dureone_rep_product_1", "dureone_rep_product_2", "dureone_rep_product_3",
    "dureone_rep_product_4", "dureone_rep_product_5",
    "email", "footer_md",
    "jwt_secret_expire_hours",
    "mail_letter_payment", "mail_letter_purchase",
    "mail_sender_email", "mail_sender_name",
    "number_format",
    "paypal_active", "paypal_client_id", "paypal_secret_key",
    "portone_active", "portone_api_secret", "portone_channel_key",
    "portone_debug_enabled", "portone_store_id", "portone_supported_currencies",
    "routing_default_provider", "routing_fallback_order",
    "routing_google_api_key", "routing_kakao_rest_api_key",
    "routing_naver_client_id", "routing_naver_client_secret",
    "site_name",
    "smtp_encryption", "smtp_host", "smtp_password",
    "smtp_port", "smtp_username",
    "social_dribbble", "social_facebook", "social_github",
    "social_instagram", "social_other", "social_twitter", "social_youtube",
    "spectrocoin_active", "spectrocoin_callback_api_id",
    "spectrocoin_callback_merchant_id", "spectrocoin_private_key",
    "stripe_secret_key",
    "waf_paranoia", "waf_refresh_hours",
    "webhook_url",
]

# Special endpoints with their PATCH path (None = read-only / skip restore)
SPECIAL = {
    "waf_config":     ("/api/_/settings/waf/config",    "PATCH", "/api/_/settings/waf"),
    "waf_pathrules":  ("/api/_/settings/waf/pathrules", None,    None),
    "sellerinfo":     ("/api/_/settings/sellerinfo",    "PATCH", "/api/_/settings/sellerinfo"),
    "responder":      ("/api/_/settings/responder",     "PATCH", "/api/_/settings/responder"),
}


def request(method, path, body=None, token=None):
    url = BASE + path
    data = json.dumps(body).encode() if body is not None else None
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req) as resp:
            return json.loads(resp.read())
    except urllib.error.HTTPError as e:
        body_text = e.read().decode(errors="replace")
        return {"success": False, "status": e.code, "message": body_text}


def login():
    if TOKEN:
        return TOKEN
    resp = request("POST", "/api/sign/in", {"email": EMAIL, "password": PASSWORD})
    if not resp.get("success"):
        print(f"Login failed: {resp.get('message')}", file=sys.stderr)
        sys.exit(1)
    return resp["result"]["access_token"]


def backup(out_path):
    token = login()
    backup_data = {
        "version": 1,
        "created_at": datetime.now(timezone.utc).isoformat(),
        "base": BASE,
        "settings": {},
        "special": {},
    }

    # Individual keys
    for key in ALL_KEYS:
        if key in SKIP_GET:
            continue
        resp = request("GET", f"/api/_/settings/{key}", token=token)
        if resp.get("success") and resp.get("result"):
            result = resp["result"]
            inner = result.get(key, result)
            # strip DB row metadata — keep only the value (or group dict minus id)
            if isinstance(inner, dict) and "value" in inner and set(inner.keys()) <= {"id", "key", "value"}:
                backup_data["settings"][key] = inner["value"]
            else:
                backup_data["settings"][key] = {k: v for k, v in inner.items() if k != "id"}
        elif resp.get("status") == 404:
            pass  # key doesn't exist yet, skip
        else:
            print(f"  warn: {key}: {resp.get('message', 'unknown error')}", file=sys.stderr)

    # Special endpoints
    for name, (get_path, _, _) in SPECIAL.items():
        resp = request("GET", get_path, token=token)
        if resp.get("success") and resp.get("result"):
            backup_data["special"][name] = resp["result"]
        else:
            print(f"  warn: {name}: {resp.get('message', 'no result')}", file=sys.stderr)

    with open(out_path, "w", encoding="utf-8") as f:
        json.dump(backup_data, f, indent=2, ensure_ascii=False)

    total = len(backup_data["settings"]) + len(backup_data["special"])
    print(f"Saved {total} settings → {out_path}")


def restore(in_path, dry_run=False):
    with open(in_path, encoding="utf-8") as f:
        backup_data = json.load(f)

    token = login()
    ok = 0
    skipped = 0
    failed = 0

    # Individual keys
    for key, result in backup_data.get("settings", {}).items():
        if key in SKIP_PATCH or key in GROUP_ONLY:
            print(f"  skip  {key} (protected/group-only)")
            skipped += 1
            continue

        # result is now a plain string (simple key) or a dict (group setting)
        if isinstance(result, str):
            body = {"value": result}
        else:
            body = result

        if dry_run:
            print(f"  dry   PATCH /api/_/settings/{key}  {body}")
            ok += 1
            continue

        resp = request("PATCH", f"/api/_/settings/{key}", body=body, token=token)
        if resp.get("success"):
            print(f"  ok    {key}")
            ok += 1
        else:
            print(f"  FAIL  {key}: {resp.get('message', resp)}", file=sys.stderr)
            failed += 1

    # Special endpoints
    for name, value in backup_data.get("special", {}).items():
        _, patch_method, patch_path = SPECIAL.get(name, (None, None, None))
        if patch_method is None or patch_path is None:
            print(f"  skip  {name} (read-only)")
            skipped += 1
            continue

        if dry_run:
            print(f"  dry   {patch_method} {patch_path}")
            ok += 1
            continue

        resp = request(patch_method, patch_path, body=value, token=token)
        if resp.get("success"):
            print(f"  ok    {name}")
            ok += 1
        else:
            print(f"  FAIL  {name}: {resp.get('message', resp)}", file=sys.stderr)
            failed += 1

    print(f"\nDone: {ok} restored, {skipped} skipped, {failed} failed")
    if failed:
        sys.exit(1)


def main():
    args = sys.argv[1:]
    if not args:
        print(__doc__)
        sys.exit(0)

    cmd = args[0]
    if cmd == "backup":
        out = "settings-backup.json"
        for i, a in enumerate(args[1:]):
            if a == "--out" and i + 2 < len(args):
                out = args[i + 2]
        backup(out)

    elif cmd == "restore":
        in_path = None
        dry_run = "--dry-run" in args
        for i, a in enumerate(args[1:]):
            if a == "--in" and i + 2 < len(args):
                in_path = args[i + 2]
        if not in_path:
            print("--in <file> required", file=sys.stderr)
            sys.exit(1)
        restore(in_path, dry_run=dry_run)

    else:
        print(f"Unknown command: {cmd}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
