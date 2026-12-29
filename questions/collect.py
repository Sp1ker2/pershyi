"""Collects questions about countries, elements, books and paintings from Wikidata: python3 collect.py"""

import json
import re
import time
import urllib.parse
import urllib.request
from pathlib import Path

LABEL = 'SERVICE wikibase:label{bd:serviceParam wikibase:language "uk"}'
QUERIES = {
    "countries": f"""SELECT ?a ?aLabel ?bLabel ?c ?n WHERE{{?a wdt:P31 wd:Q3624078; wdt:P36 ?b; wdt:P297 ?c;
      wikibase:sitelinks ?n. FILTER NOT EXISTS{{?a wdt:P576 ?end}} {LABEL}}}""",
    "elements": f"""SELECT ?a ?aLabel ?c ?n WHERE{{?a wdt:P31 wd:Q11344; wdt:P246 ?c; wdt:P1086 ?n.
      FILTER(?n<=92) {LABEL}}}""",
    "books": f"""SELECT ?a ?aLabel ?bLabel ?n WHERE{{?a wdt:P31 wd:Q7725634; wdt:P50 ?b; wikibase:sitelinks ?n.
      FILTER(?n>45) {LABEL}}}""",
    "paintings": f"""SELECT ?a ?aLabel ?bLabel ?n WHERE{{?a wdt:P31 wd:Q3305213; wdt:P170 ?b; wikibase:sitelinks ?n.
      FILTER(?n>22) {LABEL}}}""",
}

# Not for a family evening, or not a fair question.
SKIP = re.compile(
    r"ослання до|посланн|вангеліє|Книга |книга |Апостолів|Тора$|Моя боротьба|комуністичної|Лоліта|Походження світу|"
    r"оголена|Венера|дівиці|насолод|Королівство Нідерланди|різні автори|Булгаков|Достоєвськ|Толстой|Рєпін|[а-я]ич$"
)


def ask(query: str) -> list[dict[str, str]]:
    url = "https://query.wikidata.org/sparql?" + urllib.parse.urlencode({"query": query, "format": "json"})
    request = urllib.request.Request(url, headers={"User-Agent": "quiz-builder/1.0"})
    with urllib.request.urlopen(request, timeout=70) as answer:
        rows = json.load(answer)["results"]["bindings"]
    return [{k: v["value"].replace("'", "’") for k, v in row.items()} for row in rows]


def ukrainian(text: str) -> bool:
    return bool(re.fullmatch(r"[А-ЩЬЮЯЄІЇҐа-щьюяєіїґ’ .,\-–—!?«»()0-9]+", text)) and not re.fullmatch(r"Q\d+", text)


def main() -> None:
    found = {}
    for name, query in QUERIES.items():
        rows, seen = [], set()
        for row in ask(query):
            if row["a"] in seen or not all(ukrainian(row[k]) for k in ("aLabel", "bLabel") if k in row):
                continue
            seen.add(row["a"])
            if row.get("c") == "RU" or any(SKIP.search(row.get(k, "")) for k in ("aLabel", "bLabel")):
                continue
            title = re.sub(r"\s*\(.*?\)", "", row["aLabel"])
            author = row.get("bLabel", "")
            if name in ("books", "paintings") and author.split()[-1] in title:
                continue
            rows.append([title, author, row.get("c", ""), int(row["n"])])
        rows.sort(key=lambda r: (r[3] if name == "elements" else -r[3], r[0]))
        found[name] = rows
        print(name, len(rows), rows[:4], rows[-2:])
        time.sleep(2)
    text = json.dumps(found, ensure_ascii=False, separators=(",", ":")).replace("],[", "],\n[")
    (Path(__file__).parents[1] / "server/internal/pack/facts.json").write_text(text + "\n")


if __name__ == "__main__":
    main()
