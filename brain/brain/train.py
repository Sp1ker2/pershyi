"""Trains a small recurrent network to write "definition => word", letter by letter: python -m brain.train

The network never sees the game's questions. It learns how Ukrainian words and
definitions look, and then makes up its own. The result, server/internal/brain/brain.bin,
is read by Go: a line of JSON, then the weights, one signed byte for each.
"""

import json
import math
import random
import time
from pathlib import Path

import numpy as np
import torch
from torch import nn

from .lexicon import load

OUT = Path(__file__).parents[2] / "server/internal/brain/brain.bin"
EDGE, ARROW = "\n", ">"
SMALL, WIDE, LENGTH, BATCH = 48, 384, 96, 96
DULL = (
    "прислівник до", "іменник до",
    "за значенням", "зменшен", "збільшен", "дія за", "те саме", "стан за", "властивість за",
    "дієприкметник", "жіноч", "прикметник до", "стосується", "стосовний", "пестлив", "жін. до", "абстрактний", "див",
)  # fmt: skip


class Net(nn.Module):
    def __init__(self, letters: int):
        super().__init__()
        self.letters = nn.Embedding(letters, SMALL)
        self.memory = nn.GRU(SMALL, WIDE, 2, batch_first=True, dropout=0.35)
        self.out = nn.Linear(WIDE, letters)
        self.drop = nn.Dropout(0.35)

    def forward(self, x, h=None):
        y, h = self.memory(self.letters(x), h)
        return self.out(self.drop(y)), h


def texts() -> list[str]:
    return [f"{text}{ARROW}{word}{EDGE}" for text, word in load() if not any(d in text for d in DULL)]


def write(net: Net, letters: str) -> None:
    """Every matrix is kept as bytes with one common scale."""
    parts, about = [], []
    for name, tensor in net.state_dict().items():
        a = tensor.cpu().numpy().astype(np.float32)
        scale = float(np.abs(a).max()) / 127
        about.append({"name": name, "shape": list(a.shape), "scale": scale})
        parts.append(np.clip(np.round(a / scale), -127, 127).astype(np.int8).tobytes())
    OUT.parent.mkdir(parents=True, exist_ok=True)
    head = json.dumps({"letters": letters, "tensors": about}, ensure_ascii=False)
    OUT.write_bytes(head.encode() + b"\n" + b"".join(parts))


def main(minutes: float = 8) -> None:
    random.seed(1)
    torch.manual_seed(1)
    device = "mps" if torch.backends.mps.is_available() else "cpu"
    all_ = texts()
    random.shuffle(all_)
    letters = "".join(sorted(set("".join(all_))))
    number = {c: i for i, c in enumerate(letters)}
    held = all_[:600]
    print(len(all_), "examples,", len(letters), "letters,", device, flush=True)

    def stream(some: list[str]) -> torch.Tensor:
        return torch.tensor([number[c] for c in EDGE + "".join(some)], dtype=torch.long)

    check = stream(held)
    check = check[: len(check) // LENGTH * LENGTH + 1].to(device)
    net = Net(len(letters)).to(device)
    best, start = math.inf, time.monotonic()
    optimizer = torch.optim.AdamW(net.parameters(), lr=3e-3, weight_decay=0.02)
    epoch = 0
    while (passed := (time.monotonic() - start) / 60 / minutes) < 1:
        for group in optimizer.param_groups:
            group["lr"] = 3e-3 * max(0.03, math.cos(passed * math.pi / 2) ** 2)
        train = all_[600:]
        random.shuffle(train)
        data = stream(train)
        steps = (len(data) - 1) // BATCH // LENGTH
        rows = data[: steps * BATCH * LENGTH].view(BATCH, -1).to(device)
        next_ = data[1 : steps * BATCH * LENGTH + 1].view(BATCH, -1).to(device)
        net.train()
        h = None
        for i in range(0, steps * LENGTH, LENGTH):
            h = None if h is None else h.detach()
            y, h = net(rows[:, i : i + LENGTH], h)
            loss = nn.functional.cross_entropy(y.flatten(0, 1), next_[:, i : i + LENGTH].flatten())
            optimizer.zero_grad()
            loss.backward()
            nn.utils.clip_grad_norm_(net.parameters(), 1)
            optimizer.step()
        net.eval()
        with torch.no_grad():
            y, _ = net(check[None, :-1])
            miss = nn.functional.cross_entropy(y[0], check[1:]).item()
        if miss < best:
            best = miss
            write(net, letters)
        epoch += 1
        print(f"{epoch}: training {loss.item():.3f}, new texts {miss:.3f}", flush=True)
    print("best", round(best, 3), OUT.stat().st_size, "bytes")


if __name__ == "__main__":
    main()
