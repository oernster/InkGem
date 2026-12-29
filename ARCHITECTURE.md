# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
What was chosen, what it costs and why is in [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |

## 2. Layers

```
internal/domain/
  gems                      a gemstone or a mineral, its figures and whose each is; the
                            families, the rankings
  optics                    an index from its published record; a ray at a flat surface
  cut                       a stone as a flat slice, the light followed through it
  space                     points and directions in three dimensions
  faceted                   14 cuts as closed solids, the light followed through every facet
  tworays                   one ray that becomes two, what crossed polarisers let through
  photo                     the photographs of light in a stone
  crystals                  the seven systems, the fourteen lattices, the structures measured
  identify                  what was measured, held against every gemstone
  spectra                   bands and curves, the thinning of a curve, which record disagrees;
                            the colours of a stone as it is turned
  origins                   places, ways of forming, marks that stand together on a map
  treatments                treatments, ways of growing, imitations, inclusions; refuses a recipe
  collection                a stone of the reader's own and what each figure may be
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared atlas's desk; a file for each subject
internal/infrastructure/
  collection                the reader's stones in a file; their copy as a web page
  packed                    the data built in and the format it is written and read in
  sources                   the published pages, tables and files made into that data
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the atlas's own pages, on the shared atlas's painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/inkgem                  the composition root
cmd/packgem                 makes the data from the published sources
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

`cmd/packgem` reads Wikipedia's box of figures and the sentences for each stone at the
revisions `gems.json` names. A figure that contradicts another of its source or a measured
record stops the command until `gems.json` holds a ruling that says which part stands and
why. The dispersions are read from the tables of one book. The records of the indices, the
book, the crystal files and the photographs are checked against their SHA-256. A crystal whose
density, worked out from its cell and atoms, lies more than 1.5% outside its mineral's is
refused.

| File | Holds | Size |
|---|---|---|
| `gems.json` | 149 gemstones and 105 minerals, 175 stones in all | 0.35 MB |
| `gems/` | 150 photographs, each at two sizes | 15.9 MB |
| `optics.json` | 36 records of an index, the 28 stones that use them, the 19 that split a ray in two | 0.04 MB |
| `structures.json` | 23 structures | 0.09 MB |
| `spectra.json` | 97 rows of bands, 42 Raman records, 59 curves of light sent back, 84 causes of a colour, the colours of 48 stones as they are turned | 0.39 MB |
| `origins.json` | 529 places and 149 gemstones | 0.49 MB |
| `countries.bin` | the borders of the map | 0.12 MB |
| `treatments.json` | 12 treatments, seven ways of growing, 60 imitations, 19 kinds of inclusion | 0.13 MB |
| `treatments/` | 71 photographs, each at two sizes | 16.6 MB |
| `photos.json`, `photos/` | two photographs of light in a stone, each at two sizes | 0.30 MB |

`packed` reads each at the start; one that is not this atlas's is refused.

### 3.2 A subject

Each of the ten has files that start with its own name in every layer: `gemstones`, `minerals`,
`light`, `cut`, `crystals`, `spectra`, `origins`, `treatments`, `identify` and `collection`. What joins them is `application/topics.go`,
`application/page.go`, `layout/layout.go`, `paint/acts.go`, `paint/front.go` and
`app/app.go`. A subject's topic says what the shared desk asks of it. `application/gemstones_links.go`
holds which subjects a gemstone's page leads to and the way back.

Light and Cut stones read `packed.Optics()`; `domain/optics`, `cut`, `faceted` and `tworays` work out
every figure when it is shown. The light in a solid is worked out in parts: the application hands
them out (`SolidLight`), `paint.Worked` shares them between the processor's cores, so neither the
domain nor the application starts a thread. The hue of a wavelength comes from the shared `domain/hues`.
`paint.DrawCrystal` is the one drawing of a mineral's crystal, on its own page and in place of
a photograph that is not held.

### 3.3 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.4 What is kept

| File | Holds |
|---|---|
| `~/.config/inkgem/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkgem/notes/` | one file for each thing written about |
| `~/.config/inkgem/collection.json` | the reader's stones, handwriting included |
| `~/inkgem-collection.html` | the collection's copy, when asked for |
| `~/.cache/inkgem/articles/` | one file an article, with an index |
| `~/.cache/inkgem/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes or a
collection that cannot be read are moved aside and kept. A stone's number is never given again,
so its notes can never turn up beside another.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every atlas has: bookmarks, notes, moves, the head and foot of a page, the lists, the search, every figure of a thing, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `domain/figures`, `hues`, `passage`, `solid`, `geography`, `ui/solids`, `ui/plot`, `ui/keys` | numbers as their sources write them, the colours of light, quoted sentences, the places of atoms and their drawing, maps, the keys figures are typed on |
| `infrastructure/wikibox`, `cif`, `pinned`, `answers`, `freepicture` | making the data: boxes of figures, crystal files, sources by SHA-256, answers kept between runs, credits |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an atlas under test, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | InkMatter's, moved into the shared module | a copy of it | one fix reaches both |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| What fits and what conflicts | a word in the box beside its colour | colour alone | nothing is told by colour alone |
| A figure of a variety | its own box first, then its mineral's with "of" beside it | the mineral's alone, unsaid | emerald and beryl are not the same measurement |
| A figure that contradicts another | the part that agrees, with what was left out told | the source's figure as it stands | two figures that cannot both hold teach neither |
| An index at a wavelength | the published equation or table worked out within its range | one index for every colour | the spread of colours is what the page is about |
| Light in a cut stone | a flat slice, 1,000 rays | a picture of a brilliant | a slice explains the angles and can be checked; a real brilliant needs every facet |
| A cut stone in three dimensions | closed sets of flat facets, checked for gaps and repeats before light is followed | a mesh from a file | the angles can be changed and a shape that cannot be is refused |
| A stone with three indices | its figures listed, no ray drawn | the rule for one optic axis stretched to it | in general neither ray keeps Snell's law there |
| A colour named in words | the nearest pure hue, in thin lines where it is called pale, crossed with black where dark | a mixed shade | muted shades read as grey on the panel; the words stand beside it |
| A structure that is too light or too heavy | refused | shown with a note | some files hold impossible atoms |
| Two kinds of spectrum | a chart each | both on one scale | light taken away and light shifted are different things measured in different units |
| A Raman record that disagrees | left out when the data is made | shown with a note | some files are of another mineral |
| A temperature, pressure or mixture | refused in the data | quoted as the article has it | the app teaches what was done to a stone, never how to do it |
| The reader's stones | saved at each change | a Save button | nothing written is lost when the tablet sleeps |
| What fits | every gemstone listed, the conflicts named | a name with a probability | these measurements cannot settle what a stone is |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
