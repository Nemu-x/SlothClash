#!/usr/bin/env python3
"""Generates the SlothClash landing page (GitHub Pages) in English, Russian and Chinese.

Run by .github/workflows/package-repos.yml next to the apt and dnf repositories.
Pulls the recent releases via `gh` (GH_TOKEN provided by the workflow) so the page
always shows the latest version, download links and release notes.

  texts.py    every text of the page, per language
  style.css   styles, inlined into each page
  script.js   download button, eyes, copy buttons; the page also works without it
  sloth.webp  the sloth of docs/appicon-main.png without its background
  fonts/      Nunito (OFL, see fonts/OFL.txt)

Usage: python3 packaging/site/generate.py --out site
Needs: gh, Pillow (screenshots, share image)
"""

import argparse
import html
import json
import re
import shutil
import subprocess
from datetime import datetime
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

from texts import LANGS, TEXTS

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
REPO = "Nemu-x/SlothClash"
GITHUB = f"https://github.com/{REPO}"
SITE = "https://slothclash.nemux.dev/"
# Address of the apt and dnf repositories. People have it in their package manager's
# settings: change it only together with package-repos.yml, and keep the old one working.
REPOS = "https://nemu-x.github.io/SlothClash"
DL = f"{GITHUB}/releases/latest/download"
SCREENSHOTS = {  # name on the page: (file, part of the picture)
    "proxies": ("proxies.png", (112, 44, 1512, 910)),
    "rules": ("edit_rules.png", (20, 38, 1066, 684)),
    "connections": ("connections.png", (104, 60, 1050, 645)),
}
# Stable asset names, version-free: (file, label key in texts.py or the label itself, extension).
DOWNLOADS = {
    "windows": [
        ("SlothClash-windows-amd64-installer.exe", "win", "exe"),
        ("SlothClash-windows-arm64-installer.exe", "win-arm", "exe"),
    ],
    "mac": [
        ("SlothClash-macOS-arm64.dmg", "mac-arm", "dmg"),
        ("SlothClash-macOS-x64.dmg", "mac-intel", "dmg"),
    ],
    "linux": [
        ("SlothClash-x86_64.AppImage", "AppImage", ""),
        ("sloth-clash-linux-amd64.deb", "Debian, Ubuntu", "deb"),
        ("sloth-clash-linux-amd64.rpm", "Fedora, openSUSE", "rpm"),
        ("sloth-clash-linux-amd64.pkg.tar.zst", "Arch", "pkg"),
        ("sloth-clash-linux-amd64.tar.gz", "tar.gz", ""),
    ],
}
LINUX_ARM = [
    ("SlothClash-aarch64.AppImage", "AppImage"),
    ("sloth-clash-linux-arm64.deb", "deb"),
    ("sloth-clash-linux-arm64.rpm", "rpm"),
    ("sloth-clash-linux-arm64.pkg.tar.zst", "Arch"),
    ("sloth-clash-linux-arm64.tar.gz", "tar.gz"),
]
COMMANDS = {
    "apt": f"""curl -fsSL {REPOS}/apt/key.gpg | sudo tee /usr/share/keyrings/slothclash.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/slothclash.gpg] {REPOS}/apt ./" | sudo tee /etc/apt/sources.list.d/slothclash.list
sudo apt update && sudo apt install sloth-clash""",
    "dnf": f"""sudo dnf config-manager --add-repo {REPOS}/rpm/slothclash.repo
sudo dnf install sloth-clash""",
    "aur": "yay -S sloth-clash-bin",
}
MONTHS = {
    "en": "Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split(),
    "ru": "января февраля марта апреля мая июня июля августа сентября октября ноября декабря".split(),
}

esc = html.escape


# ---------- data ----------

def gh_json(*args):
    out = subprocess.run(["gh", *args], capture_output=True, text=True, check=True,
                         encoding="utf-8", errors="replace").stdout
    return json.loads(out)


def gh_releases(limit=6):
    try:
        rels = gh_json("release", "list", "--repo", REPO, "--limit", "50",
                       "--exclude-pre-releases", "--exclude-drafts",
                       "--json", "tagName,publishedAt")
    except Exception as error:
        print(f"::warning::release feed unavailable: {error}")
        return []
    # core-v* releases (patched mihomo builds) share this repo but are not app versions.
    rels = [r for r in rels if r["tagName"].startswith("v")][:limit]
    for r in rels:
        # One broken release must not blank the whole feed.
        try:
            r.update(gh_json("release", "view", r["tagName"], "--repo", REPO, "--json", "body,assets"))
        except Exception:
            r.update(body="", assets=[])
    return rels


# ---------- text ----------

def fmt_date(iso, lang):
    try:
        d = datetime.fromisoformat(iso.replace("Z", "+00:00"))
    except ValueError:
        return ""
    if lang == "zh":
        return f"{d.year}年{d.month}月{d.day}日"
    return f"{d.day} {MONTHS[lang][d.month - 1]} {d.year}"


def fmt_size(size, lang):
    return f"{size / 1_000_000:.0f} {'МБ' if lang == 'ru' else 'MB'}"


def inline(text):
    """Inline Markdown to HTML. Code spans and links are set aside so nothing else touches them."""
    kept = []

    def keep(fragment):
        kept.append(fragment)
        return f"\0{len(kept) - 1}\0"

    def link(m):
        return keep(f'<a href="{m[2]}">{inline_marks(m[1])}</a>')

    def bare(m):
        url = m[0]
        short = re.sub(rf"^https://github\.com/{REPO}/(pull|issues)/(\d+)$", r"#\2", url)
        short = re.sub(rf"^https://github\.com/{REPO}/compare/", "", short)
        return keep(f'<a href="{url}">{short}</a>')

    def inline_marks(s):
        s = re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", s)
        return re.sub(r"(?<![\w*])\*([^*\s][^*]*?)\*(?![\w*])", r"<em>\1</em>", s)

    s = esc(text, quote=False).replace('"', "&quot;")
    s = re.sub(r"`([^`]+)`", lambda m: keep(f"<code>{m[1]}</code>"), s)
    s = re.sub(r"\[([^\]]+)\]\((https?://[^)\s]+)\)", link, s)
    s = re.sub(r"https?://[^\s<)]+[^\s<).,;:]", bare, s)
    s = re.sub(r"(?<![\w/&])#(\d{2,5})\b", rf'<a href="{GITHUB}/issues/\1">#\1</a>', s)
    s = inline_marks(s)
    while "\0" in s:
        s = re.sub(r"\0(\d+)\0", lambda m: kept[int(m[1])], s)
    return s


def markdown(text):
    """Small, safe Markdown subset for release notes: headings, lists, quotes, code, rules, paragraphs."""
    out = []
    block = []  # lines of the paragraph, list item or quote being collected
    kind = None

    def flush():
        nonlocal block, kind
        if block:
            body = inline(" ".join(block))
            out.append({"li": f"<li>{body}</li>", "quote": f"<blockquote>{body}</blockquote>"}.get(kind, f"<p>{body}</p>"))
        block, kind = [], None

    lines = iter(re.sub(r"<!--.*?-->", "", text, flags=re.S).splitlines())
    for raw in lines:
        line = raw.strip()
        if line.startswith("```"):
            flush()
            code = []
            for raw in lines:
                if raw.strip().startswith("```"):
                    break
                code.append(raw)
            out.append(f"<pre>{esc(chr(10).join(code))}</pre>")
        elif not line:
            flush()
        elif re.fullmatch(r"([-*_])\1{2,}", line):
            flush()
            out.append("<hr>")
        elif m := re.match(r"#{1,6} +(.+)", line):
            flush()
            out.append(f"<h4>{inline(m[1])}</h4>")
        elif m := re.match(r"(?:[-*+]|\d+\.) +(.+)", line):
            flush()
            kind, block = "li", [m[1]]
        elif line.startswith(">"):
            if kind != "quote":
                flush()
            kind = "quote"
            block.append(line.lstrip("> "))
        else:
            block.append(line)  # a wrapped line continues the block it is in
    flush()
    joined = "\n".join(out)
    return re.sub(r"(?:<li>.*?</li>\n?)+", lambda m: f"<ul>{m[0]}</ul>", joined, flags=re.S)


def teaser(body):
    """First sentences of the notes, or the names of the first sections."""
    body = re.sub(r"\A\s*# .*\n", "", re.sub(r"<!--.*?-->", "", body, flags=re.S)).strip()
    first = re.split(r"\n\s*\n", body)[0]
    if first and not re.match(r"[#>\-*`|<]|\d+\. ", first):
        plain = re.sub(r"[*`]", "", re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", " ".join(first.split())))
        short = ""
        for sentence in re.split(r"(?<=[.!?]) +", plain):
            if short and len(short) + len(sentence) > 260:
                break
            short = f"{short} {sentence}".strip()
        return short.rstrip(":")
    # Sections are "## Name" or a line in bold.
    heads = re.findall(r"^(?:#{2,4} +(.+)|\*\*([^*]+)\*\*)\s*$", body, flags=re.M)
    heads = [re.sub(r"[*`]", "", a or b) for a, b in heads]
    heads = [re.sub(r"^\W+", "", h).strip() for h in heads]
    return ", ".join([h for h in heads if h not in ("What's Changed", "Highlights")][:3])


# ---------- images ----------

def build_images(out):
    img = out / "img"
    img.mkdir(parents=True, exist_ok=True)
    sizes = {}
    for name, (file, box) in SCREENSHOTS.items():
        with Image.open(ROOT / "docs" / "screenshots" / file) as im:
            part = im.convert("RGB").crop(box)
        part.thumbnail((1100, 1100), Image.LANCZOS)
        part.save(img / f"{name}.webp", quality=88, method=6)
        sizes[name] = part.size
    shutil.copy(HERE / "sloth.webp", img / "sloth.webp")
    with Image.open(HERE / "sloth.webp") as im:
        sloth = im.convert("RGBA")
        sizes["sloth"] = sloth.size
    with Image.open(ROOT / "docs/appicon-main.png") as im:
        im.convert("RGBA").resize((256, 256), Image.LANCZOS).save(out / "logo.png", optimize=True)

    # Picture for link previews in chats.
    def font(size, weight):
        f = ImageFont.truetype(str(HERE / "fonts/nunito-latin-wght-normal.woff2"), size)
        f.set_variation_by_axes([weight])
        return f

    card = Image.new("RGB", (1200, 630), "#171512")
    glow = Image.new("L", card.size, 0)
    ImageDraw.Draw(glow).ellipse((520, 60, 1180, 640), fill=110)
    card.paste("#a9803f", mask=glow.filter(ImageFilter.GaussianBlur(110)))
    big = sloth.resize((660, 443), Image.LANCZOS)
    draw = ImageDraw.Draw(card)
    draw.rectangle((0, 535, 1200, 630), fill="#26221d")
    card.paste(big, (520, 128), big)
    draw.text((66, 178), "SlothClash", font=font(92, 800), fill="#f2efe8")
    draw.multiline_text((72, 312), "A calm Mihomo client\nfor your computer", font=font(40, 600), fill="#dcbd84", spacing=10)
    card.save(out / "og.png", optimize=True)
    return sizes


# ---------- page ----------

# Centers of the closed eyes in sloth.webp. The ellipse hides the painted lashes.
EYES = (
    '<defs><clipPath id="ball"><circle r="46.5" cy="-6"/></clipPath>'
    '<filter id="soft" x="-20%" y="-30%" width="140%" height="160%"><feGaussianBlur stdDeviation="5"/></filter></defs>'
    + "".join(
        f'<g transform="translate({x} 306)"><ellipse rx="64" ry="31" cy="4" fill="#523c30" filter="url(#soft)"/>'
        '<g class="eye"><g clip-path="url(#ball)"><circle r="46" cy="-6" fill="#f6ead8"/><g class="pupil"><circle r="33" cy="-4" fill="#6b3f1d"/>'
        '<circle r="20" cy="-4" fill="#120c09"/><circle r="9" cx="12" cy="-17" fill="#fff"/></g>'
        '<path d="M-52-20Q0-46 52-20V-62H-52Z" fill="#574134"/></g>'
        '<path d="M-46-20Q0-46 46-20" fill="none" stroke="#16100d" stroke-width="9" stroke-linecap="round"/></g></g>'
        for x in (352, 622)
    )
)


def render_demo(d, base, size):
    """The app's home screen as a working form. CSS only, see "demo" in style.css."""
    def choice(name, first, second):
        return (f'<fieldset class="choice"><legend>{esc(d[name])}</legend>'
                + "".join(f'<label><input type="radio" name="{name}" id="s-{key}" autocomplete="off"{" checked" if key in ("rule", "tun") else ""}><span>{esc(d[key])}</span></label>'
                          for key in (first, second)) + "</fieldset>")

    route = {key: f'<b class="{key}">{esc(d[key])}</b>' for key in ("direct", "node", "skip")}
    rows = "".join(f'<li class="{name}"><span>{esc(title)}</span><span class="to">{"".join(route[k] for k in keys)}</span></li>'
                   for name, title, keys in zip(("abroad", "bank", "game"), d["rows"],
                                                (("direct", "node"), ("direct", "node"), ("direct", "node", "skip")), strict=True))
    w, h = size
    return f"""<div class="demo">
<label class="sloth" for="s-on" aria-hidden="true"><img src="{base}img/sloth.webp" width="{w}" height="{h}" alt=""><svg class="eyes" viewBox="0 0 {w} {h}">{EYES}</svg><span class="zzz"><i>z</i><i>z</i><i>z</i></span></label>
<div class="app" role="group" aria-label="{esc(d["label"])}">
<div class="controls">{choice("mode", "rule", "global")}
<label class="power"><input type="checkbox" role="switch" id="s-on" aria-label="{esc(d["connect"])}" autocomplete="off"><span class="if-off">{esc(d["connect"])}</span><span class="if-on">{esc(d["disconnect"])}</span></label>
{choice("traffic", "proxy", "tun")}</div>
<p class="state"><span class="if-off">{esc(d["off"])}</span><span class="if-on">{esc(d["on"])}</span></p>
<ul class="routes">{rows}</ul></div>
<p class="hint">{esc(d["hint"])}</p></div>"""


def render(lang, rels, sizes):
    t = TEXTS[lang]
    base = "" if lang == "en" else "../"
    suffix = "" if lang == "en" else f"-{lang}"
    path = {code: "" if code == "en" else f"{code}/" for code in LANGS}
    latest = rels[0] if rels else None
    assets = {a["name"]: a["size"] for a in latest["assets"]} if latest else {}

    def wiki(page):
        return f"{GITHUB}/wiki/{page}{suffix}"

    def img(name, alt):
        w, h = sizes[name]
        return f'<img src="{base}img/{name}.webp" width="{w}" height="{h}" alt="{esc(alt)}" loading="lazy">'

    def exists(file):
        # Asset sets change between versions. Without a list of files, show every link.
        return not assets or file in assets

    langs = "".join(
        f'<a href="{base}{path[code] or "./"}" lang="{tag}" hreflang="{tag}" title="{name}"'
        + (' aria-current="true"' if code == lang else "") + f'>{ {"en": "EN", "ru": "RU", "zh": "中文"}[code] }</a>'
        for code, (name, tag) in LANGS.items()
    )
    alternates = "".join(
        f'<link rel="alternate" hreflang="{tag}" href="{SITE}{path[code]}">' for code, (_, tag) in LANGS.items()
    ) + f'<link rel="alternate" hreflang="x-default" href="{SITE}">'

    shots = "".join(
        f"<figure>{img(name, alt)}<figcaption><h3>{esc(title)}</h3><p>{esc(text)}</p></figcaption></figure>"
        for name, (title, text, alt) in zip(("proxies", "rules", "connections"), t["shots"], strict=True)
    )
    features = "".join(
        "<div><dt>" + (f'<a href="{wiki(page)}">{esc(title)}</a>') + f"</dt><dd>{esc(text)}</dd></div>"
        for title, text, page in t["features"]
    )
    checks = "".join(f"<div><dt>{esc(name)}</dt><dd>{esc(what)}</dd></div>" for name, what in t["checks"])
    commands = "".join(
        f'<div><h3>{esc(t["repo_names"][key])}</h3><div class="cmd"><pre tabindex="0">{esc(text, quote=False)}</pre>'
        f'<button type="button" data-done="{esc(t["copied"])}">{esc(t["copy"])}</button></div></div>'
        for key, text in COMMANDS.items()
    )
    signing = esc(t["signing"]).format(io='<a href="https://about.signpath.io">SignPath.io</a>',
                                       foundation='<a href="https://signpath.org">SignPath Foundation</a>')

    systems = ""
    for system, files in DOWNLOADS.items():
        title, note = t["os"][system]
        rows = "".join(
            f'<li><a href="{DL}/{file}"><b>{esc(t["files"].get(label, label))}</b>'
            f'<small>{" · ".join(filter(None, [kind, fmt_size(assets[file], lang) if file in assets else ""]))}</small></a></li>'
            for file, label, kind in files if exists(file)
        )
        if system == "linux":
            arm = "".join(f'<a href="{DL}/{file}">{label}</a>' for file, label in LINUX_ARM if exists(file))
            if arm:
                rows += f'<li class="arm"><b>{esc(t["files"]["arm"])}</b><span>{arm}</span></li>'
        systems += f'<div><h3>{title}</h3><ul>{rows}</ul><p>{esc(note)}</p></div>'

    start = "".join(
        f'<li><h3>{esc(title)}</h3><p>{esc(text)}</p><a href="{wiki(page)}">{esc(link)}</a></li>'
        for title, text, page, link in t["start"]
    )

    def version(rel):
        return esc(rel["tagName"].lstrip("v"))

    def notes(rel):
        # The page already shows the version, so the title of the notes is a repeat.
        return markdown(re.sub(r"\A\s*# .*\n", "", rel["body"]))

    if latest:
        news = (f'<article class="latest"><h3>SlothClash {version(latest)}<span class="date">{fmt_date(latest["publishedAt"], lang)}</span></h3>'
                f'<p class="teaser" lang="en">{esc(teaser(latest["body"]))}</p>'
                f'<details><summary>{esc(t["rel_full"])}</summary><div class="notes" lang="en">{notes(latest)}</div></details></article>')
        news += "".join(
            f'<details class="old"><summary><b>{version(r)}</b><span class="teaser" lang="en">{esc(teaser(r["body"]))}</span>'
            f'<span class="date">{fmt_date(r["publishedAt"], lang)}</span></summary>'
            f'<div class="notes" lang="en">{notes(r)}</div></details>' for r in rels[1:]
        )
        release_fact = f'<a href="#news">{version(latest)}</a>, {fmt_date(latest["publishedAt"], lang)} · '
    else:
        news = f'<p class="muted">{esc(t["rel_none"])}</p>'
        release_fact = ""

    # The big button follows the visitor's system; without scripts it stays on Windows.
    main_files = {"windows": DOWNLOADS["windows"][0][0], "mac": DOWNLOADS["mac"][0][0], "linux": DOWNLOADS["linux"][0][0]}
    choices = {key: [t["download"][key], f"{DL}/{file}"] for key, file in main_files.items() if exists(file)}
    choices["any"] = [t["download"]["any"], "#download"]
    first = choices.get("windows", choices["any"])
    data = json.dumps({"downloads": choices}, ensure_ascii=False, separators=(",", ":")).replace("<", "\\u003c")
    script = (HERE / "script.js").read_text(encoding="utf-8").replace("DATA", data, 1)

    css = (HERE / "style.css").read_text(encoding="utf-8").replace("BASE", base)
    preload = "cyrillic" if lang == "ru" else "latin"
    return f"""<!doctype html>
<html lang="{LANGS[lang][1]}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{esc(t["title"])}</title>
<meta name="description" content="{esc(t["description"])}">
<meta name="theme-color" content="#171512">
<link rel="canonical" href="{SITE}{path[lang]}">
{alternates}
<link rel="icon" href="{base}logo.png">
<link rel="preload" href="{base}fonts/nunito-{preload}-wght-normal.woff2" as="font" type="font/woff2" crossorigin>
<meta property="og:type" content="website">
<meta property="og:title" content="{esc(t["title"])}">
<meta property="og:description" content="{esc(t["description"])}">
<meta property="og:url" content="{SITE}{path[lang]}">
<meta property="og:image" content="{SITE}og.png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image">
<style>{css}</style>
</head>
<body>
<header class="wrap top">
<a class="name" href="./"><img src="{base}logo.png" width="34" height="34" alt="">SlothClash</a>
<a class="ext" href="{wiki("Home")}">{esc(t["wiki"])}</a>
<a class="ext" href="{GITHUB}">GitHub</a>
<a class="ext" href="https://t.me/nemux_dev">Telegram</a>
<nav class="langs" aria-label="{esc(t["language"])}">{langs}</nav>
</header>
<main>
<div class="wrap hero">
<div><h1>{esc(t["h1"])}</h1>
<p class="lead">{esc(t["lead"])}</p>
<div class="actions"><a class="btn" id="get" href="{first[1]}">{esc(first[0])}</a><a href="#download">{esc(t["other"])}</a></div>
<p class="facts">{release_fact}{esc(t["min"])}</p></div>
{render_demo(t["demo"], base, sizes["sloth"])}
</div>
<section><div class="wrap desync"><div><h2>{esc(t["desync_title"])}</h2><p>{esc(t["desync"])}</p><p>{esc(t["desync_note"])}</p>
<p class="links"><a href="https://nemux.dev/{path[lang]}desync/">{esc(t["desync_link"])}</a><a href="{wiki("Desync")}">{esc(t["desync_guide"])}</a></p></div>
<div><h3>{esc(t["check_title"])}</h3><dl class="checks">{checks}</dl></div></div></section>
<section><div class="wrap"><h2>{esc(t["tour"])}</h2><div class="shots">{shots}</div></div></section>
<section><div class="wrap"><h2>{esc(t["more"])}</h2><dl class="features">{features}</dl></div></section>
<section id="download"><div class="wrap"><h2>{esc(t["dl_title"])}</h2><p class="sub">{esc(t["dl_lead"])}</p>
<div class="systems">{systems}</div>
<p class="sub">{esc(t["verify"])} <a href="{DL}/SHA256SUMS">SHA256SUMS</a>, <a href="{DL}/SHA256SUMS.minisig">.minisig</a>. {signing}</p>
<div class="repos" id="linux"><div><h2>{esc(t["repo_title"])}</h2><p class="sub">{esc(t["repo_lead"])}</p></div>{commands}</div></div></section>
<section><div class="wrap"><h2>{esc(t["start_title"])}</h2><ol class="start">{start}</ol></div></section>
<section id="news"><div class="wrap"><h2>{esc(t["rel_title"])}</h2>{f'<p class="sub">{esc(t["rel_note"])}</p>' if t["rel_note"] else ""}
{news}
<p class="all"><a href="{GITHUB}/releases">{esc(t["rel_all"])}</a></p></div></section>
</main>
<footer><div class="wrap">
<a href="{wiki("Subscription-Headers")}">{esc(t["providers"])}</a>
<a href="{GITHUB}/blob/HEAD/docs/CODE_SIGNING.md">{esc(t["signing_policy"])}</a>
<a href="{GITHUB}/blob/HEAD/docs/PRIVACY.md">{esc(t["privacy"])}</a>
<a href="{GITHUB}#support-the-project">{esc(t["support"])}</a>
<a href="https://t.me/nemux_dev">Telegram</a>
<a href="{GITHUB}">GitHub</a>
<span>GPL-3.0</span>
<a class="by" href="https://nemux.dev/{path[lang]}">{esc(t["by"])}</a>
</div></footer>
<script>{script}</script>
</body>
</html>
"""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default="site")
    out = Path(ap.parse_args().out)
    out.mkdir(parents=True, exist_ok=True)

    def shape(value):
        return {k: shape(v) for k, v in value.items()} if isinstance(value, dict) else len(value) if isinstance(value, list) else None

    for lang, texts in TEXTS.items():
        if shape(texts) != shape(TEXTS["en"]):
            raise SystemExit(f"texts.py: '{lang}' does not have the same keys and list lengths as 'en'")

    sizes = build_images(out)
    shutil.copytree(HERE / "fonts", out / "fonts", dirs_exist_ok=True)
    rels = gh_releases()
    for lang in LANGS:
        folder = out if lang == "en" else out / lang
        folder.mkdir(exist_ok=True)
        (folder / "index.html").write_text(render(lang, rels, sizes), encoding="utf-8")
    (out / ".nojekyll").write_text("", encoding="utf-8")
    print(f"wrote {len(LANGS)} pages to {out} ({len(rels)} releases)")


if __name__ == "__main__":
    main()
