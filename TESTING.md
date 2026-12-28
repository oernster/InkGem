# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a
   statement was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no network, no device and no clock |
| `internal/infrastructure` | none | read by its own tests over real and made-up sources |
| `internal/ui` | none | the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain`: each index agrees with its record's own values and says nothing outside
its range; no power is lost at a surface; the shares of the light in a cut stone add up; every
outline of a cut stone is whole; each of the 14 cuts closes, loses no light at any end of its settings and
gives the flat slice's own account when the slice is drawn out; Huygens' figures for calcite give his angle; diamond's cell holds eight atoms and a structure of the wrong
density is refused; each lattice has its points; a gemstone with a figure missing is never in
conflict over it; a thinned curve keeps its peaks; a record that disagrees is left out; a sentence that
holds a recipe is refused; a figure of the reader's own stone that cannot be is not taken.

`internal/infrastructure/collection` keeps stones in a real file: after a restart, with a file that
cannot be read, with nowhere to write. The web page it copies them to is read back.

`internal/infrastructure/packed` reads the data built in: every stone has its photograph or its
crystal, every sentence its article. A damaged file is refused.

`internal/infrastructure/sources` makes the data from small sources, whole and broken: every way
a box writes a figure; a contradiction with no ruling is refused; a photograph that is not the
one recorded is refused.

`internal/application`: ten subjects in the order of their tiles; each page has the word
for its kind of figure; a page of every subject is kept and shown again; a bookmark that
cannot be saved is said to be; About these figures has a part for every subject. Every page's
words and figures: whose a figure is, a range with both its ends, what was left out.

`internal/ui/layout`: the tiles stand where the drawings have them, apart from each other.

`internal/ui/theme`: every colour is a pure hue, black or white; no two parts of a
drawing share one.

`internal/ui/app` runs the real loop on a fake screen that taps, turns and closes: every
subject from its tile, turned; a bookmark after a restart; the menu; the search. What the
loop does for every atlas is tested in reMarkablePro-common.

`tests/fit` draws every gemstone and mineral with its figures, every ranking, every structure,
Light and Cut stones for every stone they take, every cut at the ends of its settings, the colours of
every stone that changes as it is turned, every spectrum, map, place, treatment, imitation and
inclusion, the pages of a stone of one's own and the lists of Identify, in both layouts:
nothing may be cut or lie on anything else. The font must hold every letter.

`cmd/screenshot` compares 96 screens in both layouts with their golden images.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Articles and pictures in them
are made up; grey stands for each photograph.

`cmd/packgem` does reach the network. It is run by hand when a source or a stone changes
([DEVELOPMENT.md](DEVELOPMENT.md#the-data)) and is not part of the gate. Run over unchanged
sources it writes the same files again, byte for byte.

How the colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept.

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times the slowest page of each kind over the real data. It holds no checks, so read
the times against the 2 seconds of NFR-SPEED-001. Close every other app first.
The tablet slows its processor to save power, so one page can take nearly three times as
long from one draw to the next: run it several times and read the slowest.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestBookmarks ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
