module github.com/nein-ar/ports.mice.nein.ar

go 1.26.1

require github.com/nein-ar/portsMaster/core v0.0.0-00010101000000-000000000000

require (
	github.com/klauspost/cpuid/v2 v2.0.9 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/nein-ar/dejot v0.0.0-20261223142010-5526e3c4c027 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	lukechampine.com/blake3 v1.4.1 // indirect
)

// until the core module is pushed
replace github.com/nein-ar/portsMaster/core => ../portsMaster/core
