package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"
	"remarkablepro-common/testkit"

	"inkgem/internal/infrastructure/sources"
)

// otherwise is what an article calls a place that has another name.
var otherwise = map[string]string{
	"blue-john-cavern": "Blue John", "hpakant": "Jade Tract", "minas-de-riotinto": "Rio Tinto", "murzinka": "Mursinka", "mutorashanga": "Mtoroshanga",
	"potucky": "Breitenbach", "yun-county": "Yunxian", "zabargad-island": "St. John's Island",
}

// FR-081, FR-103: every sentence has its revision, every fact its item and the map its sum.
func TestTheListOfOriginsIsWhole(t *testing.T) {
	t.Parallel()
	in, err := writtenOrigins()
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Borders.Sum) != len(pinned.Sum(nil)) || len(in.Places) == 0 || len(in.Stones) == 0 {
		t.Errorf("%+v, %d places, %d gemstones", in.Borders, len(in.Places), len(in.Stones))
	}
	for _, told := range in.Told() {
		if told.Text == "" || told.Fact() == (told.Revision > 0) {
			t.Errorf("%+v", told)
		}
	}
}

// FR-081: a sentence from an article on something else puts a stone at a place only if it names
// the place; one on Colorado says nothing of a town in Madagascar.
func TestEverySentenceNamesItsPlace(t *testing.T) {
	t.Parallel()
	in, err := writtenOrigins()
	if err != nil {
		t.Fatal(err)
	}
	type names struct{ page, name string }
	of := map[string]names{}
	for _, p := range in.Places {
		of[p.Key] = names{p.Page, p.Name}
	}
	for _, s := range in.Stones {
		for _, f := range s.Found {
			p := of[f.Place]
			for _, told := range f.Told {
				if told.Fact() || strings.HasPrefix(told.Article, p.name) || told.Article == p.page || saysOf(told.Text, p.page+" "+p.name, otherwise[f.Place]) {
					continue
				}
				t.Errorf("%s at %s, from %s: %q", s.ID, p.name, told.Article, told.Text)
			}
		}
	}
}

// saysOf says that a sentence has the beginning of a word of a place's names or what it
// is called otherwise.
func saysOf(text, names, other string) bool {
	const letters = 3 // Mir and Gavà have no more; endings differ
	if other != "" && strings.Contains(text, other) {
		return true
	}
	for _, word := range strings.FieldsFunc(names, func(r rune) bool { return strings.ContainsRune(" ,()-'", r) }) {
		switch word {
		case "Mine", "mine", "Mount", "Lake", "County", "District", "Province", "Island", "River", "Valley", "Mountains", "diamond", "Diamond":
			continue
		}
		if utf8.RuneCountInString(word) >= letters && strings.Contains(text, string([]rune(word)[:letters])) {
			return true
		}
	}
	return false
}

// FR-081: a sentence in the part of an article called Sources is held to its article too.
func TestThePartCalledSourcesIsRead(t *testing.T) {
	t.Parallel()
	const found = "Opal is found there."
	page := `{"parse": {"title": "Opal", "revid": 7, "text": "<p>Opal is a stone.</p><h2 id=\"Sources\">Sources</h2><p>` + found + `</p><h2>References</h2><p>A book.</p>"}}`
	server, _ := testkit.Serve(t, http.StatusOK, page)
	for name, c := range map[string]struct {
		through http.RoundTripper
		text    string
		held    bool
	}{
		"shown":        {unhidden{http.DefaultTransport}, found, true},
		"as it was":    {http.DefaultTransport, found, false},
		"no such word": {unhidden{http.DefaultTransport}, "Opal is found here.", false},
	} {
		from := wikipedia.New(&http.Client{Transport: c.through}, server.URL, log.New(io.Discard, "", 0))
		var in sources.WrittenOrigins
		if err := json.Unmarshal([]byte(`{"Stones": [{"ID": "opal", "Forms": [{"Text": "`+c.text+`", "Article": "Opal", "Revision": 7}]}]}`), &in); err != nil {
			t.Fatal(err)
		}
		err := wikibox.Check(t.Context(), from, in.Passages())
		if (err == nil) != c.held {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// C-7: a sentence is checked without a request for the pictures of its article.
func TestNoPictureIsAskedFor(t *testing.T) {
	t.Parallel()
	server, asked := testkit.Serve(t, http.StatusOK, `{"query": {}}`)
	client := http.Client{Transport: unpictured{http.DefaultTransport}}
	for prop, sent := range map[string]bool{"imageinfo": false, "revisions": true} {
		asked.RawQuery = ""
		answer, err := client.Get(server.URL + "/?prop=" + prop)
		if err != nil {
			t.Fatal(err)
		}
		_ = answer.Body.Close()
		if (asked.RawQuery != "") != sent || answer.StatusCode != http.StatusOK {
			t.Errorf("%s: %q, %s", prop, asked.RawQuery, answer.Status)
		}
	}
}
