package helper

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// facts are what every run reads from its host: only what is in small files
// and takes no time. One that cannot be read is empty, and never missing.
func facts() map[string]string {
	out := map[string]string{"os": "", "os_version": "", "kernel": "", "arch": runtime.GOARCH,
		"cpus": strconv.Itoa(runtime.NumCPU()), "memory_mb": "", "disk_mb": "", "disk_free_mb": ""}
	about := pairs("/etc/os-release", "=")
	out["os"], out["os_version"] = about["ID"], about["VERSION_ID"]
	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		out["kernel"] = strings.TrimSpace(string(b))
	}
	if kb, err := strconv.Atoi(strings.TrimSuffix(pairs("/proc/meminfo", ":")["MemTotal"], " kB")); err == nil {
		out["memory_mb"] = strconv.Itoa(kb / 1024)
	}
	var disk syscall.Statfs_t
	if syscall.Statfs("/", &disk) == nil {
		mb := func(blocks uint64) string { return strconv.FormatUint(blocks*uint64(disk.Bsize)>>20, 10) }
		out["disk_mb"], out["disk_free_mb"] = mb(disk.Blocks), mb(disk.Bavail)
	}
	return out
}

// pairs reads a file with a name and a value in each line.
func pairs(path, between string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	for lines := bufio.NewScanner(f); lines.Scan(); {
		if k, v, ok := strings.Cut(lines.Text(), between); ok {
			out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return out
}
