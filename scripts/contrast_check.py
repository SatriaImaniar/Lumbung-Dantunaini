#!/usr/bin/env python3
"""
WCAG 2.1 AA contrast verifier for Lumbung CSS design tokens.

Reads CSS custom properties directly from the stylesheet so token drift is
caught immediately. Verifies:
  - Normal text pairs >= 4.5:1
  - UI controls / informative borders & icons >= 3.0:1
  - Theme parity between :root (system default), @media prefers-color-scheme: dark,
    [data-theme="light"], and [data-theme="dark"]
  - Zero forbidden --color-text-tertiary usage in text rules
  - Zero inline style="..." or <script> blocks in static mockup HTML files
"""

from __future__ import annotations

import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
DEFAULT_CSS = (
    ROOT / "web" / "static" / "css" / "app.css"
    if (ROOT / "web" / "static" / "css" / "app.css").exists()
    else pathlib.Path(
        r"C:\Users\Satria imaniar\.gemini\antigravity\brain\20d8f3e8-e28a-4b2e-b214-ee5e571e2a38\scratch\mockups\style.css"
    )
)


def srgb_channel(c: int) -> float:
    v = c / 255.0
    return v / 12.92 if v <= 0.04045 else ((v + 0.055) / 1.055) ** 2.4


def relative_luminance(hex_color: str) -> float:
    h = hex_color.strip().lstrip("#")
    if len(h) == 3:
        h = "".join(ch * 2 for ch in h)
    if len(h) != 6:
        raise ValueError(f"Unsupported hex color: {hex_color}")
    r, g, b = int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16)
    return 0.2126 * srgb_channel(r) + 0.7152 * srgb_channel(g) + 0.0722 * srgb_channel(b)


def contrast_ratio(fg: str, bg: str) -> float:
    l1 = relative_luminance(fg)
    l2 = relative_luminance(bg)
    return (max(l1, l2) + 0.05) / (min(l1, l2) + 0.05)


def extract_vars(block: str) -> dict[str, str]:
    pairs = re.findall(r"(--color-[a-z0-9-]+)\s*:\s*(#[0-9a-fA-F]{3,6})\s*;", block)
    return {k: v.upper() for k, v in pairs}


def extract_block(css: str, selector_pattern: str) -> str:
    m = re.search(selector_pattern + r"\s*\{([^}]*)\}", css, re.MULTILINE | re.DOTALL)
    if not m:
        raise ValueError(f"Could not locate CSS block matching: {selector_pattern}")
    return m.group(1)


def check_theme(name: str, tokens: dict[str, str]) -> list[str]:
    required_tokens = [
        "--color-bg",
        "--color-surface",
        "--color-surface-alt",
        "--color-text",
        "--color-text-secondary",
        "--color-text-tertiary",
        "--color-primary",
        "--color-primary-hover",
        "--color-on-primary",
        "--color-primary-light",
        "--color-accent",
        "--color-accent-hover",
        "--color-on-accent",
        "--color-accent-light",
        "--color-accent-text",
        "--color-danger",
        "--color-danger-hover",
        "--color-on-danger",
        "--color-danger-light",
        "--color-warning",
        "--color-warning-text",
        "--color-warning-light",
        "--color-success",
        "--color-success-light",
        "--color-info",
        "--color-on-info",
        "--color-info-light",
        "--color-border",
        "--color-border-light",
        "--color-border-input",
    ]
    failures: list[str] = []
    for tok in required_tokens:
        if tok not in tokens:
            failures.append(f"[{name}] Missing token: {tok}")
    if failures:
        return failures

    checks: list[tuple[str, str, str, float]] = [
        # Main text
        ("text on bg", "--color-text", "--color-bg", 4.5),
        ("text on surface", "--color-text", "--color-surface", 4.5),
        ("text on surface-alt", "--color-text", "--color-surface-alt", 4.5),
        ("text on primary-light", "--color-text", "--color-primary-light", 4.5),
        ("text on accent-light", "--color-text", "--color-accent-light", 4.5),
        ("text on warning-light", "--color-text", "--color-warning-light", 4.5),
        ("text on danger-light", "--color-text", "--color-danger-light", 4.5),
        ("text on info-light", "--color-text", "--color-info-light", 4.5),
        # Secondary text (placeholders, helpers, captions, inactive nav)
        ("text-secondary on bg", "--color-text-secondary", "--color-bg", 4.5),
        ("text-secondary on surface", "--color-text-secondary", "--color-surface", 4.5),
        ("text-secondary on surface-alt", "--color-text-secondary", "--color-surface-alt", 4.5),
        # Button / badge text-on-fill
        ("on-primary on primary", "--color-on-primary", "--color-primary", 4.5),
        ("on-primary on primary-hover", "--color-on-primary", "--color-primary-hover", 4.5),
        ("on-accent on accent", "--color-on-accent", "--color-accent", 4.5),
        ("on-accent on accent-hover", "--color-on-accent", "--color-accent-hover", 4.5),
        ("on-danger on danger", "--color-on-danger", "--color-danger", 4.5),
        ("on-danger on danger-hover", "--color-on-danger", "--color-danger-hover", 4.5),
        ("on-info on info", "--color-on-info", "--color-info", 4.5),
        # Links & semantic text
        ("primary on bg", "--color-primary", "--color-bg", 4.5),
        ("primary on surface", "--color-primary", "--color-surface", 4.5),
        ("primary on surface-alt", "--color-primary", "--color-surface-alt", 4.5),
        ("primary on primary-light", "--color-primary", "--color-primary-light", 4.5),
        ("success on success-light", "--color-success", "--color-success-light", 4.5),
        ("danger on bg", "--color-danger", "--color-bg", 4.5),
        ("danger on surface", "--color-danger", "--color-surface", 4.5),
        ("danger on danger-light", "--color-danger", "--color-danger-light", 4.5),
        ("warning-text on bg", "--color-warning-text", "--color-bg", 4.5),
        ("warning-text on surface", "--color-warning-text", "--color-surface", 4.5),
        ("warning-text on warning-light", "--color-warning-text", "--color-warning-light", 4.5),
        ("info on bg", "--color-info", "--color-bg", 4.5),
        ("info on surface", "--color-info", "--color-surface", 4.5),
        ("info on info-light", "--color-info", "--color-info-light", 4.5),
        ("accent-text on bg", "--color-accent-text", "--color-bg", 4.5),
        ("accent-text on surface", "--color-accent-text", "--color-surface", 4.5),
        ("accent-text on accent-light", "--color-accent-text", "--color-accent-light", 4.5),
        # Non-text UI controls & borders (WCAG 1.4.11 >= 3.0:1)
        ("border-input on bg", "--color-border-input", "--color-bg", 3.0),
        ("border-input on surface", "--color-border-input", "--color-surface", 3.0),
        ("border-input on surface-alt", "--color-border-input", "--color-surface-alt", 3.0),
        ("primary UI on bg", "--color-primary", "--color-bg", 3.0),
        ("primary UI on surface", "--color-primary", "--color-surface", 3.0),
        ("danger UI on surface", "--color-danger", "--color-surface", 3.0),
        ("warning UI on warning-light", "--color-warning", "--color-warning-light", 3.0),
        ("warning UI on surface", "--color-warning", "--color-surface", 3.0),
        ("accent UI on surface", "--color-accent", "--color-surface", 3.0),
    ]

    print(f"\n=== {name} ===")
    for label, fg_tok, bg_tok, req in checks:
        fg, bg = tokens[fg_tok], tokens[bg_tok]
        ratio = contrast_ratio(fg, bg)
        status = "PASS" if ratio >= req else "FAIL"
        print(f"  [{status}] {ratio:5.2f}:1 (min {req:.1f}:1) | {label:<30} ({fg} on {bg})")
        if ratio < req:
            failures.append(f"[{name}] {label}: {ratio:.2f}:1 < {req:.1f}:1 ({fg} on {bg})")

    return failures


def check_css_rules(css: str) -> list[str]:
    failures: list[str] = []
    # Check that --color-text-tertiary is never used in a text color rule
    for i, line in enumerate(css.splitlines(), start=1):
        stripped = line.strip()
        if stripped.startswith("/*") or stripped.startswith("*"):
            continue
        if "--color-text-tertiary" in stripped and not stripped.startswith("--color-text-tertiary"):
            if re.search(r"(^|[^-])color\s*:\s*var\(--color-text-tertiary\)", stripped):
                failures.append(
                    f"[CSS line {i}] --color-text-tertiary forbidden for text color: {stripped}"
                )
    return failures


def check_html_csp(html_dir: pathlib.Path) -> list[str]:
    failures: list[str] = []
    if not html_dir.exists():
        return failures
    for html_file in sorted(html_dir.glob("*.html")):
        content = html_file.read_text(encoding="utf-8")
        if re.search(r'\sstyle\s*=\s*["\']', content, re.IGNORECASE):
            failures.append(f"[{html_file.name}] Forbidden inline style=\"...\" attribute found")
        if re.search(r"<script(?![^>]*\bsrc=)[^>]*>", content, re.IGNORECASE):
            failures.append(f"[{html_file.name}] Forbidden inline <script> tag found")
        if re.search(r"\son[a-z]+\s*=", content, re.IGNORECASE):
            failures.append(f"[{html_file.name}] Forbidden inline event handler attribute found")
    return failures


def main() -> int:
    css_path = pathlib.Path(sys.argv[1]) if len(sys.argv) > 1 else DEFAULT_CSS
    if not css_path.exists():
        print(f"ERROR: CSS file not found: {css_path}", file=sys.stderr)
        return 2

    css = css_path.read_text(encoding="utf-8")

    light_root = extract_vars(extract_block(css, r":root,\s*\[data-theme=\"light\"\]"))
    dark_explicit = extract_vars(extract_block(css, r"\[data-theme=\"dark\"\]"))
    dark_media_match = re.search(
        r"@media\s*\(prefers-color-scheme:\s*dark\)\s*\{\s*:root:not\(\[data-theme\]\)\s*\{([^}]*)\}",
        css,
        re.MULTILINE | re.DOTALL,
    )
    if not dark_media_match:
        print("ERROR: Missing @media (prefers-color-scheme: dark) :root:not([data-theme]) block", file=sys.stderr)
        return 2
    dark_system = extract_vars(dark_media_match.group(1))

    failures: list[str] = []
    if dark_explicit != dark_system:
        failures.append("[DARK PARITY] [data-theme=\"dark\"] tokens do not match @media prefers-color-scheme: dark")

    failures.extend(check_theme("LIGHT THEME", light_root))
    failures.extend(check_theme("DARK THEME", dark_explicit))
    failures.extend(check_css_rules(css))
    failures.extend(check_html_csp(css_path.parent))

    print("\n=== SUMMARY ===")
    if failures:
        print(f"FAILED ({len(failures)} issues):")
        for f in failures:
            print(f"  - {f}")
        return 1

    print("ALL CHECKS PASSED: WCAG AA contrast (>=4.5:1 text, >=3.0:1 UI), theme parity, and CSP HTML/CSS rules.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
