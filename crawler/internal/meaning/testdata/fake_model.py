"""Stands in for tools/meaning/embed.py: same lines in and out, made-up numbers, no packages."""

import argparse
import base64
import hashlib
import json
import os
import sys
import time

parser = argparse.ArgumentParser()
parser.add_argument("--device")
# The tests choose what goes wrong through the only argument the real script has.
mode = parser.parse_args().device

if mode == "environment":
    # Python itself may add LC_CTYPE.
    allowed = {"PATH", "HOME", "LANG", "LC_ALL", "LC_CTYPE", "TMPDIR", "XDG_CACHE_HOME", "LD_LIBRARY_PATH", "OMP_NUM_THREADS",
               "HF_HOME", "HUGGINGFACE_HUB_CACHE", "TORCH_HOME", "CUDA_CACHE_PATH"}
    if set(os.environ) - allowed or os.environ.get("HF_HOME") != "/models":
        sys.exit("wrong environment: " + " ".join(sorted(os.environ)))
if mode == "crash":
    sys.exit("model files are missing")
if mode == "hangs-at-start":
    time.sleep(600)
if mode == "babbles":
    while True:
        sys.stdout.write("x" * 65536)
print(json.dumps({"model": "BAAI/bge-small-en-v1.5", "recipe": "old" if mode == "recipe" else "r1", "size": 384}), flush=True)
for number, line in enumerate(sys.stdin):
    jobs = json.loads(line)["jobs"]
    if mode == "dies-later" and number == 1:
        sys.exit(3)
    if mode == "hangs-later" and number == 1:
        time.sleep(600)
    if mode.startswith("hangs:"):
        with open(mode[len("hangs:"):], "w") as file:
            print(os.getpid(), file=file)
        time.sleep(600)
    vectors = [hashlib.sha256((job["title"] + "|" + job["text"]).encode()).digest() * 12 for job in jobs]
    if mode == "short":
        vectors = vectors[:-1]
    if mode == "size":
        vectors = [vector[:100] for vector in vectors]
    if mode == "zero":
        vectors = [bytes(384) for _ in vectors]
    print(json.dumps({"vectors": [base64.b64encode(vector).decode() for vector in vectors]}), flush=True)
