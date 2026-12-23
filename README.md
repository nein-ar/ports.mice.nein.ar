# ports.mice.nein.ar

The site of the MICE ports tree. The engine is portsMaster's `core` module.
This repository holds what is MICE's: `mice/` reads a port, `theme/` is the
look, `config.toml` the site.

## Build and deploy

    git clone --recurse-submodules https://github.com/nein-ar/ports.mice.nein.ar
    git clone https://github.com/xplshn/MICE checkout
    go run . --config config.toml
    npx wrangler@4 deploy

`--ports DIR` points it at another tree. The engine is the `portsMaster`
submodule: `go.mod` builds `portsMaster/core` from it.

GitHub Actions does the same on every push to master. It needs two secrets:
`MICE_TOKEN`, a token that reads xplshn/MICE, and `CLOUDFLARE_API_TOKEN`, which
may deploy the worker of this site.

## Build data

`builds.txt` says what was built, how long it took and what it installs. It is
taken from a build machine and committed here:

    sh scripts/builds.sh POOL TIMES... > builds.txt

POOL is a directory of packages (`result/pool` of MICE), TIMES are the files
`dtr` keeps (`var/pkg/dtr/times` of a root). Times are the longest measured, so
a resumed or cached build does not pass for a whole one. `targets` in
`config.toml` are the columns of the matrix.

## Open

- Failed builds are not shown: `dtr` records only the ones that went well.
- aarch64 and riscv64 have no builds yet.
- A logo of MICE. The nein.ar one stands in.
