package tests

import (
	"github.com/goravel/framework/testing"

	"sociomile/bootstrap"
)

func init() {
	bootstrap.Boot()
}

type TestCase struct {
	testing.TestCase
}
