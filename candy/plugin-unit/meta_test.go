package unit

import (
	"context"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// The release a plugin advertises over Describe is DERIVED (sdk version.go), never a hand-kept
// literal; a plugin returning a literal fails this test.
func TestDescribeAdvertisesTheDerivedRelease(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	got := caps.GetCalver()
	t.Logf("advertised=%q", got)
	if got == "2026.240.1900" {
		t.Fatalf("Describe advertises a literal %q", got)
	}
	want := sdk.PluginVersion
	if want == "" {
		want = "(devel)"
	}
	if got != want {
		t.Fatalf("advertised %q, want %q", got, want)
	}
}
