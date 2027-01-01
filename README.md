# vitago

`vitago` builds and packages TinyGo applications for PlayStation Vita. It
orchestrates TinyGo and VitaSDK tools; it does not replace either one.

## Requirements

- TinyGo installed from a CI build that includes the Vita target
- VitaSDK, with `$VITASDK/bin` on `PATH`
- Go, to build or install `vitago`

### Install TinyGo from CI

In the TinyGo fork's GitHub Actions page, open a successful Linux workflow run
for the `vita` branch and download the Debian package for your machine's
architecture. Install it with:

```sh
sudo apt install ./tinygo_<version>_<architecture>.deb
```

Check that the package contains the Vita target and its conservative garbage
collector:

```sh
tinygo env TINYGOROOT
ls "$(tinygo env TINYGOROOT)/targets/vita.json"
tinygo info -target=vita
```

The target information should say `garbage collector: conservative`. If it says
`none`, install an artifact from a CI run that includes the Vita target's GC
configuration. VitaSDK is installed separately; setting `VITASDK` and adding
`$VITASDK/bin` to `PATH` makes its linker and packaging tools available.

Set the SDK path before building:

```sh
export VITASDK=/usr/local/vitasdk
export PATH="$VITASDK/bin:$PATH"
```

Build the tool from source:

```sh
go build -o vitago ./cmd/vitago
```

## Use in an application

From an application directory:

```sh
vitago init
```

Edit `vitago.json` with the app title, unique title ID, and VitaSDK libraries
used by its bindings. Then check the toolchain and build:

```sh
vitago doctor
vitago build
```

The build creates ELF, VELF, `eboot.bin`, `param.sfo`, and VPK outputs in the
configured build directory. The default is `build/vitago`.

`vitago.json` example:

```json
{
  "title": "My Vita App",
  "title_id": "TGOS00001",
  "version": "01.00",
  "output": "app",
  "package": ".",
  "build_dir": "build/vitago",
  "target": "vita",
  "libraries": ["SceDisplay_stub"],
  "files": [
    {"src": "sce_sys/icon0.png", "dst": "sce_sys/icon0.png"},
    {"src": "sce_sys/livearea/contents/bg.png", "dst": "sce_sys/livearea/contents/bg.png"},
    {"src": "sce_sys/livearea/contents/startup.png", "dst": "sce_sys/livearea/contents/startup.png"},
    {"src": "sce_sys/livearea/contents/template.xml", "dst": "sce_sys/livearea/contents/template.xml"}
  ]
}
```

The Vita target runtime symbols and core VitaSDK libraries are included by
default. Add each app API's stub library to `libraries`. `vitago` reads the
exported functions from those archives and adds them to the link automatically.
Library names omit the `-l` prefix and the `lib`/`.a` filename wrapper.

## Commands

```text
vitago init                         create a starter vitago.json
vitago doctor                      check TinyGo, VitaSDK, tools, and libraries
vitago build [-v] [package]         build and package a VPK
vitago clean                        remove the configured build directory
vitago version                      print the tool version
```

## Build pipeline

`vitago build` runs TinyGo for the `vita` target, then calls `vita-elf-create`,
`vita-make-fself`, `vita-mksfoex`, and `vita-pack-vpk`. VPK metadata and the
required VitaSDK libraries are read from `vitago.json`.

The project must list API stub libraries explicitly. VPK files are optional;
list each project-relative source path and its destination path in the archive
under `files`. `vitago` passes these mappings to `vita-pack-vpk -a`.
