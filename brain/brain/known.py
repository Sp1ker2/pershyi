"""Writes the list of real words, so that the network's words are really new: python -m brain.known"""

import bz2
import gzip
import re
from pathlib import Path

from .lexicon import CACHE, WORD, load

OUT = Path(__file__).parents[2] / "server/internal/brain/words.gz"


def main() -> None:
    known = {w for _, w in load()}
    with bz2.open(CACHE / "wikt.bz2", "rt", encoding="utf-8") as lines:
        for line in lines:
            if (found := re.search(r"<title>(.*?)</title>", line)) and WORD.fullmatch(found[1].replace("'", "’")):
                known.add(found[1].replace("'", "’"))
    OUT.write_bytes(gzip.compress("\n".join(sorted(known)).encode(), mtime=0))
    print(len(known), "words,", OUT.stat().st_size, "bytes")


if __name__ == "__main__":
    main()
