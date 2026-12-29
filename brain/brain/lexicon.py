"""Takes "definition => word" pairs out of a dump of the Ukrainian Wiktionary: python -m brain.lexicon"""

import bz2
import re
import urllib.request
from collections.abc import Iterator
from pathlib import Path

DUMP = "https://dumps.wikimedia.org/ukwiktionary/latest/ukwiktionary-latest-pages-articles.xml.bz2"
CACHE = Path(__file__).parents[1] / "cache"
WORD = re.compile(r"[а-щьюяєіїґ][а-щьюяєіїґ’-]{2,17}")
LETTERS = re.compile(r"[а-щьюяєіїґА-ЩЬЮЯЄІЇҐ’ ,:;().«»–\-0-9]+")


def clean(line: str) -> str:
    """Wiki markup of one definition as plain text."""
    line = re.sub(r"&lt;ref.*?(&lt;/ref&gt;|$)|&lt;!--.*?--&gt;", "", line)
    for _ in range(5):
        line = re.sub(r"\{\{[^{}]*\}\}", "", line)
    line = re.sub(r"\[\[(?:[^\[\]|]*\|)?([^\[\]|]*)\]\]", r"\1", line)
    line = re.sub(r"&lt;.*?&gt;|'{2,}|[\[\]{}]", "", line.replace("&quot;", '"').replace("&amp;nbsp;", " "))
    line = re.sub(r"[\u0300\u0301]", "", line)
    line = re.sub(r"(?<=\w)['`ʼ](?=\w)", "’", line)
    line = re.sub(r"\((?:[^()]*)\)", "", line)  # remarks
    line = re.sub(r"\s+", " ", line).strip(" #*:;,.–—-")
    return re.sub(r" ([,.;:])", r"\1", line)


def pairs(lines: Iterator[str]) -> Iterator[tuple[str, str]]:
    title, inside, ukrainian = "", False, False
    for line in lines:
        if found := re.search(r"<title>(.*?)</title>", line):
            title, inside, ukrainian = found[1].replace("'", "’"), False, False
        if "{{=uk=}}" in line:
            ukrainian = True
        elif re.search(r"\{\{=[a-z-]+=\}\}", line):
            ukrainian = False
        if re.match(r"=+\s*[^=]+=", line):
            inside = "Значення" in line
        elif inside and ukrainian and line.startswith("#") and WORD.fullmatch(title):
            text = clean(line).split(";")[0]
            if 12 <= len(text) <= 110 and LETTERS.fullmatch(text) and title not in text.lower():
                yield text[0].lower() + text[1:], title


def load() -> list[tuple[str, str]]:
    CACHE.mkdir(exist_ok=True)
    file = CACHE / "wikt.bz2"
    if not file.exists():
        urllib.request.urlretrieve(DUMP, file)
    with bz2.open(file, "rt", encoding="utf-8") as lines:
        return sorted(set(pairs(lines)))


if __name__ == "__main__":
    import random

    found = load()
    print(len(found), "definitions of", len({w for _, w in found}), "words")
    for text, word in random.Random(1).sample(found, 25):
        print(f"{text} => {word}")
