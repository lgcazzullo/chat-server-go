package e2e_test

import (
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e"
)

func TestMain(m *testing.M) {
	e2e.Run(m)
}
