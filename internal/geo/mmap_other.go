//go:build !linux

package geo

import (
	"os"

	"github.com/oschwald/maxminddb-golang/v2"
)

func openReader(path string) (*reader, error) {
	r, err := maxminddb.Open(path)
	if err != nil {
		return nil, err
	}
	return &reader{Reader: r}, nil
}

func dropCache(*os.File) {}
