# Development

How to work on InkGem from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkGem.git
```

```powershell
Set-Location InkGem
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkgem`.
4. Builds `cmd/inkgem` for `linux/arm64` with no C code into
   `build\inkgem\inkgem`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkGem first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkgem/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkgem\inkgem).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkgem/inkgem"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/inkgem/` |
| The log | `/home/root/.cache/inkgem/inkgem.log` |
| The bookmarks | `/home/root/.config/inkgem/state.json` |
| The reader's own stones | `/home/root/.config/inkgem/collection.json` |
| Their copy as a web page, when asked for | `/home/root/inkgem-collection.html` |
| The notes, one file for each thing written about | `/home/root/.config/inkgem/notes/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkgem/inkgem.log"
```

Its screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

## The data

`internal/infrastructure/packed/data` and `SOURCES.md` are made by a command, never by hand.
It reads Wikipedia's articles at the revisions of `cmd/packgem/gems.json` and
`cmd/packgem/structures.json`, those of `origins.json`, `treatments.json` and `colours.json` beside them, downloads the photographs, the refractive index database, the
book of dispersions, the crystal files, the spectra and the borders of the map, checks each against the SHA-256 written down for it,
then checks every sentence against its article's revision:

```powershell
go run ./cmd/packgem
```

Every answer is kept in `build\sources`, so a second run asks for nothing twice. The first
asks slowly, as the sites wish, so it takes several minutes. One part can be made alone:
`structures`, `optics`, `gems`, `spectra`, `origins`, `treatments` or `photos`:

```powershell
go run ./cmd/packgem -only gems
```

To add a stone, write it into `cmd/packgem/gems.json` with its article, that article's revision
and a photograph that may be passed on. The command prints every figure it could not read. It
stops at a sentence its article does not hold and at two figures that contradict each other;
the ruling that settles one is written into the same file with its reason.

## Removing it

These delete the app, then everything it kept, your own stones, bookmarks and notes included. They cannot
be undone. A copy you asked for stays at `/home/root/inkgem-collection.html`.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkgem"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkgem /home/root/.cache/inkgem"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read about it" again; the log says why |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the rest of the app is not affected |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkGem, deploy again |
| "The old pages are unreadable; they are kept." | a file of notes is damaged | the old file is in `notes`, its name ending in `.unread` |
| "Not saved yet. Done twice leaves it unsaved." | a file of notes could not be written | the log says why; it is tried again at each change |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- A figure the source does not have is "not known"; nothing is filled in from its
  neighbours.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
