#!/usr/bin/env python3
"""Turn the fun-fact library's fun-facts.json into Montessori's built-in fact list.

Usage: python3 scripts/import-fact-library.py path/to/fun-facts.json

Writes backend/internal/server/library_facts.json, which the server embeds next
to the 40 starter facts. Run it again whenever a new library zip arrives; fact
ids come from the library and don't change, so hidden facts and lesson steps
keep working.

Only facts that have been checked against a source go in: status PENDING_IMAGE
or APPROVED in the library (pictures are added by parents in the app). Facts
still waiting on verification or an edit stay out, and so do facts with a
content-warning tag, because the app has no filter for those yet.
"""
import difflib
import json
import pathlib
import re
import sys
from urllib.parse import urlparse

ROOT = pathlib.Path(__file__).resolve().parent.parent
SERVER = ROOT / "backend" / "internal" / "server"
OUT = SERVER / "library_facts.json"

SUBJECTS = {
    "animals": "Animals", "marine-biology": "Ocean life", "dinosaurs": "Dinosaurs", "insects": "Insects",
    "plants": "Plants", "space": "Space", "physics": "Science", "chemistry": "Chemistry",
    "earth-science": "Earth", "weather": "Weather", "geography": "Geography", "world-cultures": "World cultures",
    "history": "History", "archaeology": "Archaeology", "inventions": "Inventions", "engineering": "Engineering",
    "human-body": "Human body", "mathematics": "Math", "music": "Music", "art": "Art",
    "everyday-objects": "Everyday things", "food": "Food", "environment": "Environment",
    "life-skills": "Life skills", "language": "Words", "transportation": "Transportation", "sports": "Sports",
}
DATASET_SOURCES = {
    "mledoze/countries": "mledoze/countries world data",
    "Periodic-Table-JSON": "Periodic-Table-JSON (from Wikipedia)",
    "python-us": "python-us state data",
    "NASA Planetary Fact Sheet": "NASA Planetary Fact Sheet",
    "World Bank population": "World Bank population data",
}
SITE_NAMES = {
    "wikipedia.org": "Wikipedia", "science.nasa.gov": "NASA Science", "nasa.gov": "NASA",
    "exoplanetarchive.ipac.caltech.edu": "NASA Exoplanet Archive", "fisheries.noaa.gov": "NOAA Fisheries",
    "nps.gov": "US National Park Service", "guinnessworldrecords.com": "Guinness World Records",
    "worldwildlife.org": "World Wildlife Fund", "olympics.com": "Olympics.com", "swissinfo.ch": "Swissinfo",
    "nippon.com": "Nippon.com", "cbsnews.com": "CBS News", "howstuffworks.com": "HowStuffWorks",
    "nautil.us": "Nautilus",
}


def grade(age):
    """Library ages run 2 to 12. Montessori grades run K (0) to 12."""
    return max(0, min(12, age - 5))


def site_name(url):
    host = urlparse(url).netloc.lower().removeprefix("www.")
    for key, name in SITE_NAMES.items():
        if host == key or host.endswith("." + key):
            return name
    return host


def norm(text):
    return re.sub(r"[^a-z0-9]+", " ", text.lower()).strip()


def main(path):
    library = json.loads(pathlib.Path(path).read_text(encoding="utf-8"))
    if library.get("format") != "familytv-fun-facts" or library.get("format_version") != 1:
        sys.exit("This isn't a version 1 fun-fact library file.")
    starters = [norm(f["text"]) for f in json.loads((SERVER / "facts.json").read_text())]
    out, skipped = [], {"not verified": 0, "content warning": 0, "repeats a starter fact": 0, "too long": 0}
    for f in library["facts"]:
        if f["status"] not in ("PENDING_IMAGE", "APPROVED"):
            skipped["not verified"] += 1
            continue
        if f["content_warnings"]:
            skipped["content warning"] += 1
            continue
        text = f["text"].strip()
        if len(text) > 280:
            skipped["too long"] += 1
            continue
        n = norm(text)
        if any(difflib.SequenceMatcher(None, n, s).ratio() > 0.85 for s in starters):
            skipped["repeats a starter fact"] += 1
            continue
        if f["source_type"] == "dataset":
            title = f["source_publication_title"] or ""
            source = next((v for k, v in DATASET_SOURCES.items() if title.startswith(k)), title)
            url = f["source_reference"]
        else:
            url = f["verification_url"]
            source = site_name(url)
        if not url or not url.startswith("https://"):
            skipped["not verified"] += 1
            continue
        out.append({
            "id": f["id"], "text": text, "subject": SUBJECTS[f["primary_category"]],
            "grade_min": grade(f["min_age"]), "grade_max": 12 if f["max_age"] >= 12 else grade(f["max_age"]),
            "source": source[:120], "url": url,
        })
    out.sort(key=lambda x: (x["subject"], x["id"]))
    OUT.write_text(json.dumps(out, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    print(f"wrote {len(out)} facts to {OUT.relative_to(ROOT)}")
    for reason, count in skipped.items():
        print(f"  left out, {reason}: {count}")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    main(sys.argv[1])
