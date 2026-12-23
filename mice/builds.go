package mice

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"time"

	"github.com/nein-ar/portsMaster/core/model"
)

// the fields of a line of scripts/builds.sh, "-" where it knows nothing
const (
	fieldPort = iota
	fieldVersion
	fieldTarget
	fieldMachine
	fieldSeconds
	fieldSize
	fieldFiles
	fields
)

func builds(data []byte) (map[string][]*model.Build, error) {
	out := make(map[string][]*model.Build)
	lines := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; lines.Scan(); n++ {
		f := bytes.Fields(lines.Bytes())
		if len(f) != fields {
			return nil, fmt.Errorf("line %d: %d fields, not %d", n, len(f), fields)
		}
		number := func(i int) (int64, error) {
			if string(f[i]) == "-" {
				return 0, nil
			}
			return strconv.ParseInt(string(f[i]), 10, 64)
		}
		secs, err1 := number(fieldSeconds)
		size, err2 := number(fieldSize)
		files, err3 := number(fieldFiles)
		for _, err := range []error{err1, err2, err3} {
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", n, err)
			}
		}
		b := &model.Build{
			Status:        model.Succeeded,
			Version:       string(f[fieldVersion]),
			Target:        string(f[fieldTarget]),
			Duration:      time.Duration(secs) * time.Second,
			InstalledSize: size,
			Files:         int(files),
		}
		if secs > 0 {
			b.Builder = string(f[fieldMachine])
		}
		name := string(f[fieldPort])
		out[name] = append(out[name], b)
	}
	return out, lines.Err()
}
