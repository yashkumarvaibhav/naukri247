#!/usr/bin/env python3
"""CI-only independent model of the backup retention rule (docs/BACKUP.md "Retention").

stdin: object names in the remote. argv: keep_daily keep_weekly tz now_epoch. stdout: names that must remain.
Rule: complete backups (manifest + data) keep the newest overall, the newest of each of the `daily` most
recent local days and of each of the `weekly` most recent local Sundays. Manifests without data stay.
Data without a manifest stays until it is more than two days old.
"""
import datetime as dt
import re
import sys
from zoneinfo import ZoneInfo

daily, weekly, tz, now = int(sys.argv[1]), int(sys.argv[2]), ZoneInfo(sys.argv[3]), int(sys.argv[4])
names = [line.strip() for line in sys.stdin if line.strip()]
pattern = re.compile(r"^naukri247-app-(\d{8}T\d{6}Z)\.(sql\.gz\.age|manifest\.json)$")
data, manifests, other = set(), set(), []
for name in names:
    m = pattern.match(name)
    if not m:
        other.append(name)
    elif m.group(2) == "manifest.json":
        manifests.add(m.group(1))
    else:
        data.add(m.group(1))


def when(backup_id):
    return dt.datetime.strptime(backup_id, "%Y%m%dT%H%M%SZ").replace(tzinfo=dt.timezone.utc)


complete = sorted(data & manifests, reverse=True)
keep, days, sundays = set(), [], []
for i, backup_id in enumerate(complete):
    local = when(backup_id).astimezone(tz).date()
    if i == 0:
        keep.add(backup_id)
    if local not in days and len(days) < daily:
        days.append(local)
        keep.add(backup_id)
    if local.isoweekday() == 7 and local not in sundays and len(sundays) < weekly:
        sundays.append(local)
        keep.add(backup_id)

remain = list(other)
for backup_id in keep:
    remain += [f"naukri247-app-{backup_id}.manifest.json", f"naukri247-app-{backup_id}.sql.gz.age"]
for backup_id in manifests - data:
    remain.append(f"naukri247-app-{backup_id}.manifest.json")
for backup_id in data - manifests:
    if now - when(backup_id).timestamp() <= 172800:
        remain.append(f"naukri247-app-{backup_id}.sql.gz.age")
print("\n".join(sorted(remain)))
