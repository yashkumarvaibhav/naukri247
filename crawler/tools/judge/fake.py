"""Synthetic pipe peer only, never imported by the real model."""
import json
import os
import runpy
import sys
import time

mode = sys.argv[-1]
assert not any(k in os.environ for k in ("DATABASE_URL", "PGPASSWORD", "NAUKRI247_DATABASE_URL"))
assert "TitleCanary" not in str(sys.argv) and "Skills:" not in str(sys.argv)
if mode == "start":
    time.sleep(60)
version = runpy.run_path(os.path.join(os.path.dirname(__file__), "model.py"))["VERSION"]
print("old" if mode == "version" else version, flush=True)
for line in sys.stdin:
    data = json.loads(line)
    for row in data["Inputs"]:
        assert set(row) == {"facts", "title", "experience_min", "experience_max", "locations", "work_mode", "text"}
        for forbidden in ("Private Name", "@example.test", "9876543210", "https://", "EmployerCanary",
                          "CollegeCanary", "FreeTextCanary", "ResumeCanary", "123456789", "CustomCanary",
                          "PlaceCanary", "token", "user_id", "job_id"):
            assert forbidden not in line
    if mode == "batch":
        time.sleep(60)
    if mode == "sequence":
        print(json.dumps({"Batch": 0, "Grades": [1.99]}), flush=True)
    elif mode == "ok":
        print(json.dumps({"Batch": data["Batch"], "Grades": [1.99] * len(data["Inputs"])}), flush=True)
    else:
        print({"junk": "nonsense", "large": "x" * 8200}.get(mode, '{"Batch":1,"Grades":[' + mode + ']}'), flush=True)
