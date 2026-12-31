//go:build !linux

package main

import "io"

func dimensions(io.Writer) (int, int, bool) { return 0, 0, false }
