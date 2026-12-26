package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/testkit"
)

// C-7: a source is fetched whole and once, kept and then read from where it is kept; one of another
// version is refused, fetched or kept.
func TestASourceIsFetchedOnce(t *testing.T) {
	t.Chdir(t.TempDir())
	const words = "an archive"
	server, asked := testkit.Serve(t, http.StatusOK, words)
	s := pinned.Source{Name: "a.zip", Address: server.URL + "/a.zip", Sum: pinned.Sum(nil)}
	at := filepath.Join(kept, s.Name)
	if _, err := had(t.Context(), s, 0); err == nil {
		t.Error("another version is taken")
	}
	if _, err := os.Stat(at); err == nil {
		t.Error("another version is kept")
	}
	s.Sum = pinned.Sum([]byte(words))
	for range 2 {
		if body, err := had(t.Context(), s, 0); err != nil || string(body) != words {
			t.Fatalf("%q, %v", body, err)
		}
		server.Close() // the second time there is nobody to ask
	}
	if asked.Path != "/a.zip" || asked.Fragment != "" {
		t.Errorf("asked for %v", asked)
	}
	if err := os.WriteFile(at, []byte("changed"), readable); err != nil {
		t.Fatal(err)
	}
	if _, err := had(t.Context(), s, 0); err == nil {
		t.Error("a kept file that was changed is taken")
	}
	ended, end := context.WithCancel(t.Context())
	end()
	if _, err := had(ended, pinned.Source{Name: "8.cif"}, time.Hour); err == nil {
		t.Error("it waits when told to end")
	}
}
