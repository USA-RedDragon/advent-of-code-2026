package utils

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func ProcessLines(path string, process func([]byte, int) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 1<<20)
	filled, line := 0, 0
	for {
		n, rerr := f.Read(buf[filled:])
		filled += n
		data := buf[:filled]
		off := 0
		for {
			i := bytes.IndexByte(data[off:], '\n')
			if i < 0 {
				break
			}
			line++
			if err := process(data[off:off+i], line); err != nil {
				return fmt.Errorf("line %d: %w", line, err)
			}
			off += i + 1
		}
		filled = copy(buf, data[off:])

		if rerr == io.EOF {
			if filled > 0 {
				line++
				return process(buf[:filled], line)
			}
			return nil
		}
		if rerr != nil {
			return rerr
		}
		if filled == len(buf) {
			buf = append(buf, make([]byte, len(buf))...)
		}
	}
}
