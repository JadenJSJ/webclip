package web

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
)

//go:embed dist
var dist embed.FS

func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

func Index() ([]byte, error) {
	return dist.ReadFile("dist/index.html")
}

func BuildID() string {
	data, err := Index()
	if err != nil {
		return "dev"
	}
	sum := sha256.Sum256(data)
	return fmt.Sprintf("%x", sum[:8])
}
