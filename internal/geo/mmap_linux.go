//go:build linux

package geo

import (
	"errors"
	"log/slog"
	"os"

	"github.com/oschwald/maxminddb-golang/v2"
	"golang.org/x/sys/unix"
)

// openReader memory-maps the database and marks the mapping MADV_RANDOM.
// Lookups walk a search tree and hop around the file, so the default
// readahead would pull in neighbouring pages on every fault and keep most of
// the ~125 MB file resident; with random advice only the pages a lookup
// touches are read in.
func openReader(path string) (*reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if fi.Size() == 0 {
		return nil, errors.New("file is empty")
	}
	// Pages already cached (say, from writing the download) may sit in large
	// folios that a fault maps whole, which defeats MADV_RANDOM; evict them
	// so lookups read single pages back in.
	if err := unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED); err != nil {
		slog.Debug("geo: fadvise", "err", err)
	}
	data, err := unix.Mmap(int(f.Fd()), 0, int(fi.Size()), unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		return nil, os.NewSyscallError("mmap", err)
	}
	if err := unix.Madvise(data, unix.MADV_RANDOM); err != nil {
		slog.Debug("geo: madvise", "err", err)
	}
	r, err := maxminddb.OpenBytes(data)
	if err != nil {
		unix.Munmap(data)
		return nil, err
	}
	return &reader{Reader: r, unmap: func() error { return unix.Munmap(data) }}, nil
}

// dropCache flushes f and evicts its pages from the page cache, so a fresh
// download isn't left charged to the container's memory.
func dropCache(f *os.File) {
	if err := f.Sync(); err != nil {
		return
	}
	if err := unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED); err != nil {
		slog.Debug("geo: fadvise", "err", err)
	}
}
