package web

import (
	"embed"
	"io/fs"
)

//go:embed static/*
var files embed.FS

var Static fs.FS

func init() {
	var err error
	Static, err = fs.Sub(files, "static")
	if err != nil {
		panic(err)
	}
}
