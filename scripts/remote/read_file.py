import json
import sys

target = sys.argv[1]
with open(target, "r", encoding="utf-8", errors="replace") as handler:
    print(json.dumps({"path": target, "content": handler.read()}, ensure_ascii=False))
