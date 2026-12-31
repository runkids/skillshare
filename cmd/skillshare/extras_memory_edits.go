package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"skillshare/internal/memory"
)

func readMemoryInput(from string) (string, error) {
	input := os.Stdin
	if from != "-" {
		file, err := os.Open(from)
		if err != nil {
			return "", err
		}
		defer file.Close()
		input = file
	}
	data, err := io.ReadAll(io.LimitReader(input, memory.MaxNoteBytes+1))
	return string(data), err
}

func runMemoryWrite(root string, opts memoryOptions) (any, error) {
	content, err := readMemoryInput(opts.from)
	if err != nil {
		return nil, err
	}
	if opts.lines != nil {
		if len(content) > memory.MaxNoteBytes || !utf8.ValidString(content) {
			return nil, fmt.Errorf("replacement must be UTF-8 text of at most 1 MiB")
		}
		n, err := memory.Read(root, opts.path)
		if err != nil {
			return nil, err
		}
		if n.Version != opts.version {
			return nil, memory.ErrConflict
		}
		content, err = opts.lines.Replace(n, content)
		if err != nil {
			return nil, err
		}
	}
	if opts.preview {
		return memory.PreviewWrite(root, opts.path, content, opts.version)
	}
	note, err := memory.Write(root, opts.path, content, opts.version)
	if opts.lines != nil {
		note.Content = ""
	}
	return note, err
}
