import json
import os
import shutil
import subprocess
import sys
import time
from collections import OrderedDict


def read_meminfo():
    info = {}
    with open("/proc/meminfo", "r", encoding="utf-8") as handler:
        for line in handler:
            key, value = line.split(":", 1)
            info[key] = int(value.strip().split()[0]) * 1024
    total = info.get("MemTotal", 0)
    available = info.get("MemAvailable", 0)
    return total - available, total


def read_cpu_times():
    with open("/proc/stat", "r", encoding="utf-8") as handler:
        first = handler.readline().split()
    values = [int(item) for item in first[1:]]
    idle = values[3] + (values[4] if len(values) > 4 else 0)
    total = sum(values)
    return idle, total


def read_cpu_percent():
    idle1, total1 = read_cpu_times()
    time.sleep(0.2)
    idle2, total2 = read_cpu_times()
    total_delta = total2 - total1
    idle_delta = idle2 - idle1
    if total_delta <= 0:
        return 0.0
    busy = total_delta - idle_delta
    return round(max(0.0, min(100.0, busy * 100.0 / total_delta)), 2)


SKIP_IFACE_PREFIXES = (
    "lo",
    "veth",
    "cni",
    "flannel",
    "cali",
    "kube-",
    "docker",
    "br-",
    "virbr",
    "tunl",
    "vxlan",
)

SKIP_MOUNT_PREFIXES = (
    "/proc",
    "/sys",
    "/dev",
    "/run",
    "/var/lib/docker",
    "/var/lib/containerd",
    "/var/lib/kubelet",
    "/var/lib/rancher",
    "/snap",
)

SKIP_MOUNT_KEYWORDS = ("kube", "docker", "containerd", "pods", "overlay")
SKIP_FS_TYPES = {
    "overlay",
    "tmpfs",
    "devtmpfs",
    "proc",
    "sysfs",
    "cgroup",
    "cgroup2",
    "pstore",
    "securityfs",
    "debugfs",
    "mqueue",
    "hugetlbfs",
    "fusectl",
    "tracefs",
    "configfs",
    "autofs",
    "bpf",
    "binfmt_misc",
    "nsfs",
    "squashfs",
    "ramfs",
    "rpc_pipefs",
    "nfsd",
}


def should_skip_iface(name):
    return any(name.startswith(prefix) for prefix in SKIP_IFACE_PREFIXES)


def read_netdev():
    stats = OrderedDict()
    with open("/proc/net/dev", "r", encoding="utf-8") as handler:
        lines = handler.readlines()[2:]
    for line in lines:
        iface, payload = line.split(":", 1)
        iface = iface.strip()
        if should_skip_iface(iface):
            continue
        cols = payload.split()
        stats[iface] = {
            "rx": int(cols[0]),
            "tx": int(cols[8]),
        }
    return stats


def should_skip_mount(path, fs_type):
    if fs_type in SKIP_FS_TYPES:
        return True
    if any(path.startswith(prefix) for prefix in SKIP_MOUNT_PREFIXES):
        return True
    lowered = path.lower()
    return any(keyword in lowered for keyword in SKIP_MOUNT_KEYWORDS)


def read_mounts():
    mounts = []
    seen = set()
    with open("/proc/mounts", "r", encoding="utf-8") as handler:
        for line in handler:
            parts = line.split()
            if len(parts) < 3:
                continue
            path = parts[1]
            fs_type = parts[2]
            if should_skip_mount(path, fs_type):
                continue
            if path in seen:
                continue
            seen.add(path)
            mounts.append(path)
    mounts.sort()
    if "/" not in mounts:
        mounts.insert(0, "/")
    return mounts


def read_nvidia_gpus():
    if not shutil.which("nvidia-smi"):
        return []
    try:
        result = subprocess.run(
            [
                "nvidia-smi",
                "--query-gpu=name,memory.total,memory.used,utilization.gpu",
                "--format=csv,noheader,nounits",
            ],
            check=False,
            capture_output=True,
            text=True,
            timeout=3,
        )
    except Exception:
        return []

    if result.returncode != 0:
        return []

    gpus = []
    for line in result.stdout.splitlines():
        parts = [part.strip() for part in line.split(",")]
        if len(parts) < 4:
            continue
        try:
            memory_total = int(float(parts[1])) * 1024 * 1024
            memory_used = int(float(parts[2])) * 1024 * 1024
            utilization = float(parts[3])
        except ValueError:
            continue
        gpus.append(
            {
                "name": parts[0],
                "memoryTotal": memory_total,
                "memoryUsed": memory_used,
                "utilizationGpu": utilization,
            }
        )
    return gpus


mount_path = sys.argv[1] if len(sys.argv) > 1 else "/"
iface_arg = sys.argv[2] if len(sys.argv) > 2 else ""
memory_used, memory_total = read_meminfo()
disk = shutil.disk_usage(mount_path)
netdev = read_netdev()
interfaces = list(netdev.keys())
selected_iface = iface_arg if iface_arg in netdev else (interfaces[0] if interfaces else "")
rx_total = netdev[selected_iface]["rx"] if selected_iface else 0
tx_total = netdev[selected_iface]["tx"] if selected_iface else 0
mounts = read_mounts()
load_average = " ".join(str(v) for v in os.getloadavg())
gpus = read_nvidia_gpus()
cpu_percent = read_cpu_percent()

print(
    json.dumps(
        {
            "mountPath": mount_path,
            "availableMountPaths": mounts,
            "netInterface": selected_iface,
            "availableInterfaces": interfaces,
            "cpuPercent": cpu_percent,
            "memoryUsed": memory_used,
            "memoryTotal": memory_total,
            "diskUsed": disk.used,
            "diskTotal": disk.total,
            "netRxBytes": rx_total,
            "netTxBytes": tx_total,
            "loadAverage": load_average,
            "users": [],
            "gpus": gpus,
        },
        ensure_ascii=False,
    )
)
