package zimbraMail_test

import (
	"testing"

	"github.com/RaoH37/gosoap/v2/zimbraMail"
)

func TestModifiedSinceQuery(t *testing.T) {
	if got := zimbraMail.ModifiedSinceQuery(12345); got != "modseq:>12345" {
		t.Errorf("ModifiedSinceQuery(12345) = %q", got)
	}

	got := "(" + zimbraMail.InFolderQuery("2", "5") + ") " + zimbraMail.ModifiedSinceQuery(3769)
	if want := `(inid:"2" OR inid:"5") modseq:>3769`; got != want {
		t.Errorf("combined query = %q, want %q", got, want)
	}
}
