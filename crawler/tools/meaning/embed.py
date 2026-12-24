"""Turns job texts into vectors for `naukri247 job-vectors`. No database, no network.

First line out: {"model", "recipe", "size"}. Then one answer line per question line:
{"jobs": [{"title", "text"}, ...]} -> {"vectors": ["base64", ...]} in the same order.
"""

import argparse
import base64
import glob
import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import recipe


class Embedder:
    """The model as its makers describe it: first token, unit length, at most 512 tokens."""

    def __init__(self, device):
        os.environ.update(HF_HUB_OFFLINE="1", TRANSFORMERS_OFFLINE="1", CUDA_DEVICE_ORDER="PCI_BUS_ID",
                          CUDA_VISIBLE_DEVICES="0" if device == "cuda" else "")
        import torch
        from transformers import AutoModel, AutoTokenizer

        cache = os.environ.get("HUGGINGFACE_HUB_CACHE") or os.path.join(os.environ["HF_HOME"], "hub")
        found = glob.glob(os.path.join(cache, "models--" + recipe.MODEL.replace("/", "--"), "snapshots", "*"))
        if len(found) != 1:
            raise SystemExit(f"expected one local copy of {recipe.MODEL}, found {len(found)}")
        if device == "cuda":
            torch.cuda.set_per_process_memory_fraction(0.18)
        else:
            torch.set_num_threads(min(8, len(os.sched_getaffinity(0))))
        self.torch, self.device = torch, device
        self.tokenizer = AutoTokenizer.from_pretrained(found[0])
        dtype = torch.float16 if device == "cuda" else torch.float32
        self.model = AutoModel.from_pretrained(found[0], dtype=dtype).to(device).eval()

    def __call__(self, texts, batch=64):
        """A tensor with one row per text, on the CPU."""
        torch = self.torch
        distinct = list(dict.fromkeys(texts))
        order = sorted(range(len(distinct)), key=lambda i: len(distinct[i]))
        out = torch.zeros(len(distinct), recipe.SIZE)
        with torch.inference_mode():
            for start in range(0, len(order), batch):
                part = order[start : start + batch]
                tokens = self.tokenizer([distinct[i] for i in part], padding=True, truncation=True,
                                        max_length=512, return_tensors="pt").to(self.device)
                first = self.model(**tokens).last_hidden_state[:, 0].float()
                out[part] = torch.nn.functional.normalize(first, dim=1).cpu()
        place = {text: i for i, text in enumerate(distinct)}
        return out[[place[text] for text in texts]]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--device", choices=("cpu", "cuda"), default="cpu")
    embed = Embedder(parser.parse_args().device)
    print(json.dumps({"model": recipe.MODEL, "recipe": recipe.RECIPE, "size": recipe.SIZE}), flush=True)
    for line in sys.stdin:
        texts = [recipe.job_text(job["title"], job["text"]) for job in json.loads(line)["jobs"]]
        answers = [base64.b64encode(recipe.pack(row)).decode() for row in embed(texts).tolist()] if texts else []
        print(json.dumps({"vectors": answers}), flush=True)


if __name__ == "__main__":
    main()
