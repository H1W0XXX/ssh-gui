import json
import os
import stat
import sys

target = sys.argv[1] if len(sys.argv) > 1 else "."
entries = []

for item in os.scandir(target):
    item_stat = item.stat(follow_symlinks=False)
    entries.append(
        {
            "name": item.name,
            "path": os.path.join(target, item.name),
            "isDir": item.is_dir(follow_symlinks=False),
            "size": item_stat.st_size,
            "modifiedUnix": int(item_stat.st_mtime),
            "mode": stat.filemode(item_stat.st_mode),
        }
    )

entries.sort(key=lambda entry: (not entry["isDir"], entry["name"]))
print(json.dumps({"path": target, "entries": entries}, ensure_ascii=False))
