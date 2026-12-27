package main

import (
	"bytes"
	"context"
	_ "embed" // the places, the ways and what says so
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/rings"
	"remarkablepro-common/infrastructure/webjson"
	"remarkablepro-common/infrastructure/wikibox"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkgem/internal/infrastructure/packed"
	"inkgem/internal/infrastructure/sources"
)

// originsList is the places, each gemstone's sentences and facts and the file of the map.
//
//go:embed origins.json
var originsList []byte

const (
	wikidataAPI = "https://www.wikidata.org/w/api.php"
	// atOnce is how many pages or items one request asks for, mostAnswer how large the answer
	// may be: an item on a country says much.
	atOnce     = 50
	mostAnswer = 32 << 20
	// aside parts what one request asks for.
	aside = "|"
)

func writtenOrigins() (in sources.WrittenOrigins, err error) {
	return in, json.Unmarshal(originsList, &in)
}

// origins makes where the gemstones are found and how they form from origins.json once every
// sentence stands in its article, every place where its source has it and every fact in its
// item (FR-081, FR-103).
func (m maker) origins(ctx context.Context) error {
	in, err := writtenOrigins()
	if err != nil {
		return err
	}
	body, err := had(ctx, in.Borders, 0)
	if err != nil {
		return err
	}
	on, items, err := sources.Borders(rings.File{Name: in.Borders.Name, Sum: in.Borders.Sum, Body: body})
	if err != nil {
		return err
	}
	given := sources.Given{Countries: items}
	if given.Positions, err = m.positions(ctx, in.Pages()); err != nil {
		return err
	}
	if given.Items, err = m.items(ctx, in.Items()); err != nil {
		return err
	}
	words := *m.client
	words.Transport = unpictured{unhidden{m.client.Transport}}
	said := wikibox.Check(ctx, wikipedia.New(&words, wikipedia.API, log.Default()), in.Passages())
	if err := errors.Join(in.Held(given), said); err != nil {
		return err
	}
	raw, borders, err := packed.EncodeOrigins(in.Places, in.Stones, on)
	if err != nil {
		return err
	}
	fmt.Println(len(in.Places), "places of", len(in.Stones), "gemstones in", len(raw), "bytes; the map in", len(borders))
	return errors.Join(os.WriteFile(filepath.Join(target, packed.OriginsFile), raw, readable),
		os.WriteFile(filepath.Join(target, packed.BordersFile), borders, readable))
}

// unpictured asks nothing of the pictures in an article, which are no part of its sentences.
type unpictured struct{ next http.RoundTripper }

func (u unpictured) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Query().Get("prop") != "imageinfo" {
		return u.next.RoundTrip(req)
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {wikipedia.Kind}}, Body: io.NopCloser(strings.NewReader("{}")), Request: req}, nil
}

// unhidden shows the reader the part of an article called Sources, which it takes for a list of
// books and leaves out: that of opal tells where opal is found.
type unhidden struct{ next http.RoundTripper }

func (u unhidden) RoundTrip(req *http.Request) (*http.Response, error) {
	const hidden, shown = ">Sources</h2>", ">Its sources</h2>"
	res, err := u.next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, mostAnswer))
	if err := errors.Join(err, res.Body.Close()); err != nil {
		return nil, err
	}
	body = bytes.ReplaceAll(body, []byte(hidden), []byte(shown))
	res.Body, res.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	res.Header.Del("Content-Length")
	return res, nil
}

// positions are where Wikipedia's articles have their subjects, by the titles asked for.
func (m maker) positions(ctx context.Context, titles []string) (sources.Positions, error) {
	out := sources.Positions{}
	for some := range slices.Chunk(titles, atOnce) {
		var got sources.Located
		if err := m.ask(ctx, wikipedia.API, url.Values{"action": {"query"}, "prop": {"coordinates"}, "colimit": {"max"}, "redirects": {"1"}, "titles": {strings.Join(some, aside)}}, &got); err != nil {
			return nil, err
		}
		got.Into(out, some)
	}
	return out, nil
}

// items are what Wikidata claims of some of its items, by their numbers.
func (m maker) items(ctx context.Context, ids []string) (map[string]sources.Entity, error) {
	out := map[string]sources.Entity{}
	for some := range slices.Chunk(ids, atOnce) {
		var got struct {
			Entities map[string]sources.Entity
		}
		if err := m.ask(ctx, wikidataAPI, url.Values{"action": {"wbgetentities"}, "props": {"claims"}, "ids": {strings.Join(some, aside)}}, &got); err != nil {
			return nil, err
		}
		for id, e := range got.Entities {
			out[id] = e
		}
	}
	return out, nil
}

func (m maker) ask(ctx context.Context, api string, what url.Values, into any) error {
	what.Set("format", "json")
	what.Set("formatversion", "2")
	return webjson.GetWithin(ctx, m.client, api, api+"?"+what.Encode(), nil, mostAnswer, into)
}
