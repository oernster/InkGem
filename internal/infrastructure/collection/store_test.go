package collection

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"inkgem/internal/domain/collection"
	"inkgem/testkit"
)

func store(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "collection.json")
	return At(path), path
}

func write(t *testing.T, path, words string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(words), 0o600); err != nil {
		t.Fatal(err)
	}
}

// kept fails the test unless what is at path has words.
func kept(t *testing.T, path, words string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != words {
		t.Errorf("%s has %q, %v", filepath.Base(path), got, err)
	}
}

// FR-083, FR-085: each stone is as entered after a restart, handwriting included. The
// number of one removed is not given again.
func TestStonesAfterARestart(t *testing.T) {
	t.Parallel()
	s, path := store(t)
	if none, err := s.Read(); none != nil || err != nil {
		t.Fatalf("before the first: %v, %v", none, err)
	}
	all := []collection.Stone{testkit.Emerald(3), {ID: 2, Shape: collection.Rough}, testkit.Emerald(1)}
	if err := s.Write(all); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(all[1:]); err != nil {
		t.Fatal(err)
	}
	after := At(path)
	got, err := after.Read()
	if err != nil || !reflect.DeepEqual(got, all[1:]) {
		t.Errorf("after a restart: %+v, %v", got, err)
	}
	if after.Highest() != 3 {
		t.Errorf("the highest number was %d", after.Highest())
	}
}

// FR-094: a file that is damaged, from a later version or of what cannot be is still there
// under its new name and a new one stands beside it.
func TestAFileThatCannotBeRead(t *testing.T) {
	t.Parallel()
	for name, words := range map[string]string{
		"cut short":         `{"Format":1,"State":{"Highest":1,"Stones":[{"Num`,
		"a later version":   `{"Format":2,"State":{"Highest":1,"Stones":[{"Number":1}]}}`,
		"not a file of it":  `what`,
		"of another kind":   `{"Format":1,"State":[1]}`,
		"a mass of nothing": `{"Format":1,"State":{"Highest":1,"Stones":[{"Number":1,"Mass":{"Digits":0}}]}}`,
		"two of one number": `{"Format":1,"State":{"Highest":1,"Stones":[{"Number":1},{"Number":1}]}}`,
		"above the highest": `{"Format":1,"State":{"Highest":1,"Stones":[{"Number":2}]}}`,
	} {
		s, path := store(t)
		write(t, path, words)
		if _, err := s.Read(); err == nil {
			t.Errorf("%s: read", name)
		}
		if err := s.Write([]collection.Stone{{ID: 1}}); err != nil {
			t.Errorf("%s: a new file: %v", name, err)
		}
		kept(t, path+".unread", words)
	}
}

// FR-094: one that can be neither read nor moved aside is never written over.
func TestAFileInTheWay(t *testing.T) {
	t.Parallel()
	const longest = 255 // letters a name may have; with the end put to it, it has more
	path := filepath.Join(t.TempDir(), strings.Repeat("c", longest-len(".unread")+1))
	write(t, path, "damaged")
	s := At(path)
	if _, err := s.Read(); err == nil {
		t.Fatal("it is read")
	}
	if err := s.Write([]collection.Stone{{ID: 1}}); !errors.Is(err, ErrInTheWay) {
		t.Errorf("writing over it: %v", err)
	}
	kept(t, path, "damaged")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := s.Write([]collection.Stone{{ID: 1}}); errors.Is(err, ErrInTheWay) {
		t.Errorf("once it is gone: %v", err)
	}
}

// FR-094: one that could not be read for a while is moved aside whole and not written over,
// although it could be read by the time of the next save.
func TestAFileUnreadForAWhile(t *testing.T) {
	t.Parallel()
	s, path := store(t)
	if err := s.Write([]collection.Stone{testkit.Emerald(1)}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	late := At(path)
	late.unread = true // as a read that failed leaves it where the file could not be moved
	if err := late.Write([]collection.Stone{{ID: 2}}); err != nil {
		t.Fatal(err)
	}
	kept(t, path+".unread", string(before))
}

// FR-094: a save that fails, as on a full disk, leaves what was kept before whole: the new
// file takes its place only once it is written to its end. The power lost between two writes
// leaves a part of one beside it, which is not read.
func TestASaveThatFails(t *testing.T) {
	t.Parallel()
	s, path := store(t)
	first := []collection.Stone{testkit.Emerald(1)}
	if err := s.Write(first); err != nil {
		t.Fatal(err)
	}
	write(t, path+".123.tmp", `{"Format":1,"State":{"High`) // as the power left it
	full := filepath.Join(filepath.Dir(path), "full")
	write(t, full, "")
	if err := At(filepath.Join(full, "collection.json")).Write(first); err == nil {
		t.Error("a file is written where there is no room")
	}
	got, err := At(path).Read()
	if err != nil || !reflect.DeepEqual(got, first) {
		t.Errorf("after the power was lost: %+v, %v", got, err)
	}
	if left, _ := filepath.Glob(path + ".unread*"); len(left) != 0 {
		t.Errorf("set aside: %v", left)
	}
}
