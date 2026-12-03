package heap

import "io"

type SortStats struct {
	BytesRead, BytesWritten int64
	TempFiles, MergePasses  int
}

// ExternalSort uses tempDir for temporary runs. Define the on-disk record
// format and what counts toward memoryBytes before implementing it.
func ExternalSort(input io.Reader, output io.Writer, tempDir string, memoryBytes int64) (SortStats, error) {
	panic("TODO: sort the stream within its configured memory budget")
}
