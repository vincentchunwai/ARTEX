package main

import (
	"os"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestMain(m *testing.M) {
	db.SuffixTestDatabase("bypass_experiments")
	os.Exit(m.Run())
}
