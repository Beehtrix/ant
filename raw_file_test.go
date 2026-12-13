package ant_test

import (
	"context"
	"strings"
	"testing"

	"github.com/skudra-go/ant"
)

// RawFile dereferences its fs.FS, so a nil one used to panic here instead of
// returning the error its doc comment promises (#503).
func TestRawFileWithNilFSReturnsAnError(t *testing.T) {
	// A value type suits the target, because the read fails before the
	// statement is sent and nothing decodes the result.
	_, err := ant.RawFile[int](nil, nil, "x.sql").All(context.Background())

	if err == nil || !strings.Contains(err.Error(), "no file system") {
		t.Fatalf("expected a no-file-system error, got %v", err)
	}
}
