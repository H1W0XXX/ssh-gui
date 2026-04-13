import os
import sys
import tarfile

target = sys.argv[1]
arcname = os.path.basename(target.rstrip("/")) or "download"

with tarfile.open(fileobj=sys.stdout.buffer, mode="w:gz") as tar:
    tar.add(target, arcname=arcname)
