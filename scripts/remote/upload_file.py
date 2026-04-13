import os
import sys

dst_dir = sys.argv[1]
relative_path = sys.argv[2]
target = os.path.normpath(os.path.join(dst_dir, relative_path))
os.makedirs(os.path.dirname(target), exist_ok=True)

with open(target, "wb") as handler:
    while True:
        chunk = sys.stdin.buffer.read(1024 * 1024)
        if not chunk:
            break
        handler.write(chunk)
