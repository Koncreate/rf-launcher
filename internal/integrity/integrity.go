// Package integrity provides SHA256 verification of installed files
// (spec §14). No file is trusted without verification.
package integrity

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
)

// FileHash is the result of hashing a file on disk.
type FileHash struct {
	Path   string
	Size   int64
	SHA256 string
}

// HashFile computes the SHA256 (hex) and size of the file at path.
func HashFile(path string) (FileHash, error) {
	f, err := os.Open(path)
	if err != nil {
		return FileHash{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	var size int64
	buf := make([]byte, 1<<20) // 1 MiB
	for {
		n, rerr := f.Read(buf)
		if n > 0 {
			size += int64(n)
			h.Write(buf[:n])
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return FileHash{}, fmt.Errorf("read %s: %w", path, rerr)
		}
	}
	return FileHash{Path: path, Size: size, SHA256: hex.EncodeToString(h.Sum(nil))}, nil
}

// VerifyFile returns true when the file's SHA256 matches expected (hex,
// case-insensitive). An unreadable file is treated as a mismatch.
func VerifyFile(path, expected string) bool {
	fh, err := HashFile(path)
	if err != nil {
		return false
	}
	return EqualHex(fh.SHA256, expected)
}

// EqualHex compares two hex strings case-insensitively.
func EqualHex(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'F' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'F' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// VerifyStream hashes an in-memory stream and compares to expected. Used for
// downloaded bytes before they are committed to disk (§14 pipeline).
func VerifyStream(r io.Reader, expected string) (bool, error) {
	h := sha256.New()
	_, err := io.Copy(h, r)
	if err != nil {
		return false, fmt.Errorf("hash stream: %w", err)
	}
	got := hex.EncodeToString(h.Sum(nil))
	return EqualHex(got, expected), nil
}

// NewHasher returns a fresh SHA256 hasher and a closer that finalizes and
// compares the digest to expected, returning an error on mismatch.
func NewHasher(expected string) (hash.Hash, func() error) {
	h := sha256.New()
	return h, func() error {
		if !EqualHex(hex.EncodeToString(h.Sum(nil)), expected) {
			return fmt.Errorf("sha256 mismatch: expected %s", expected)
		}
		return nil
	}
}
