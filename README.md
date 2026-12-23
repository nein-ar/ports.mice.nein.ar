# ports.mice.nein.ar

The site of the MICE ports tree. The engine is portsMaster's `core` module.
This repository holds what is MICE's: `mice/` reads a port, `theme/` is the
look, `config.toml` the site.

## Build and deploy

    git clone https://github.com/xplshn/MICE checkout
    go run . --config config.toml
    npx wrangler@4 deploy

`--ports DIR` points it at another tree. Until portsMaster's `core` is on its
master branch, `go.mod` takes it from `../portsMaster/core`.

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
