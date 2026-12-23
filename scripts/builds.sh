#!/bin/sh
# usage: scripts/builds.sh POOL TIMES... > builds.txt
#
# one line for every port and target that was built: what the packages in POOL
# install, and how long the builds timed in the TIMES files of dtr took
#
set -eu

[ $# -ge 2 ] || { echo "usage: $0 pool times..." >&2; exit 1; }
pool=$1
shift

tmp=$(mktemp -d)
trap 'rm -rf "${tmp:?}"' EXIT

# the newest package of a port and target wins, ls -t lists it first
ls -t "$pool"/*.spc.tzst | while IFS= read -r pkg; do
	zstd -dcq "$pkg" | tar -xOf - .manifest > "$tmp/manifest"
	sizes=$(zstd -dcq "$pkg" | tar -tvf - | awk '/^-/ && $NF != ".manifest" { bytes += $3; files++ } END { printf "%.0f %d", bytes, files }')
	awk -v sizes="$sizes" -F': ' -v OFS='\t' '
		$1 == "name" || $1 == "version" || $1 == "release" || $1 == "target-id" || $1 == "target" { v[$1] = $2 }
		END {
			sub(/-(pc|unknown)-/, "-", v["target"])
			split(sizes, size, " ")
			print v["name"], v["target-id"], v["target"], v["version"] "-" v["release"], size[1], size[2]
		}
	' "$tmp/manifest" >> "$tmp/packages"
done
# a package for any machine names no triple, the others of its target id do
awk -F'\t' -v OFS='\t' '
	NR == FNR { if ($3 != "") triple[$2] = $3; next }
	$3 == "" { $3 = triple[$2] }
	$3 != "" && !seen[$1, $3]++
' "$tmp/packages" "$tmp/packages" > "$tmp/newest"

# a build that was resumed or came from a cache records next to nothing, so the
# sample that used the most processor stands for a whole build
cat "$@" | awk -v newest="$tmp/newest" '
	BEGIN {
		while ((getline line < newest) > 0) {
			split(line, f, "\t")
			key = f[1] SUBSEP f[3]
			triple[f[2]] = f[3]
			version[key] = f[4]
			bytes[key] = f[5]
			files[key] = f[6]
			seen[key] = 1
		}
	}
	NF == 9 && $5 != "-" && ($3 in triple) {
		key = $1 SUBSEP triple[$3]
		if ($2 == "build" && $7 + 0 >= most[key] + 0) {
			most[key] = $7
			wall[key] = $6
			machine[key] = $5
			seen[key] = 1
		}
		# what was built last may not be what took longest, nor be in the pool
		if ($2 == "build" && $9 >= newestday[key]) {
			newestday[key] = $9
			built[key] = $4
		}
		if ($2 == "package" && $9 >= day[key]) {
			day[key] = $9
			packing[key] = $6
		}
	}
	END {
		for (key in seen) {
			split(key, k, SUBSEP)
			v = key in built ? built[key] : version[key]
			time = key in wall ? sprintf("%.0f", wall[key] + packing[key]) : "-"
			on = key in machine ? machine[key] : "-"
			size = key in bytes ? bytes[key] : "-"
			count = key in files ? files[key] : "-"
			print k[1], v, k[2], on, time, size, count
		}
	}
' | sort
