import json
import os
import stat
import sys

target = sys.argv[1]
st = os.stat(target, follow_symlinks=False)

print(
    json.dumps(
        {
            "name": os.path.basename(target.rstrip("/")) or target,
            "path": target,
            "isDir": stat.S_ISDIR(st.st_mode),
            "size": st.st_size,
            "modifiedUnix": int(st.st_mtime),
            "mode": stat.filemode(st.st_mode),
        },
        ensure_ascii=False,
    )
)
