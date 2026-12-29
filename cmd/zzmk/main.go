package main

import (
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

func main() {
	s, err := planetspec.Find(os.Args[1])
	if err != nil {
		panic(err)
	}
	s.Save(os.Args[2])
}
