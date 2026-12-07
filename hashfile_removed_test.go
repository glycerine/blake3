package blake3

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A file removed while HashFile2 hashes it must give the file's correct
// hash (every worker reads the descriptor opened at the start) or an
// error, never a panic in a worker goroutine that takes the whole
// process down.
func TestHashFile2_FileRemovedMidway(t *testing.T) {
	dir := t.TempDir()
	r := rand.New(rand.NewSource(1))
	data := make([]byte, 8<<20)
	r.Read(data)
	want := Sum512(data)
	for i := 0; i < 40; i++ {
		path := filepath.Join(dir, "big")
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			time.Sleep(time.Duration(r.Intn(3000)) * time.Microsecond)
			os.Remove(path)
		}()
		sum, _, err := HashFile2(path, nil, 0, 4)
		<-done
		if err == nil && !bytes.Equal(sum, want[:]) {
			t.Fatalf("round %d: wrong hash for a file removed mid-hash", i)
		}
	}
}
