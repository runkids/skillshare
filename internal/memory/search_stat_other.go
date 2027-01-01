//go:build !linux && !darwin

package memory

// Without a reliable change time, use the content version on each read.
func stamp(string) fileStamp { return fileStamp{} }
