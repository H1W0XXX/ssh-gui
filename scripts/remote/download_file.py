import sys

target = sys.argv[1]
with open(target, "rb") as handler:
    while True:
        chunk = handler.read(1024 * 1024)
        if not chunk:
            break
        sys.stdout.buffer.write(chunk)
