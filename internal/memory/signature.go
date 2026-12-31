package memory

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
)

// A lossy trigram signature can rule a note out but never count as a hit.
// Set one bit per overlapping three bytes of normalized text. Short terms and
// scripts with word fragments take the unrestricted path.
type signature [8]uint64

func (s *signature) add(text string) {
	for i := 2; i < len(text); i++ {
		gram := uint32(text[i-2])<<16 | uint32(text[i-1])<<8 | uint32(text[i])
		bit := (gram * 2654435761) >> 23
		s[bit/64] |= 1 << (bit % 64)
	}
}

func noteSignature(n Note) signature {
	var s signature
	s.add(fold(n.Content))
	if m := n.Metadata; m != nil {
		s.add(m.text)
		for _, h := range m.hints {
			s.add(h)
		}
		s.add(strings.ToLower(n.Title))
	}
	return s
}

func querySignatures(task taskQuery) []signature {
	if len(task.runs) > 0 {
		return nil
	}
	var probes []signature
	for _, term := range task.terms {
		if len(term) < 3 {
			return nil
		}
		var s signature
		s.add(term)
		probes = append(probes, s)
		for _, pair := range task.pairs[term] {
			var part signature
			part.add(pair)
			probes = append(probes, part)
		}
	}
	return probes
}

func (d *searchDocument) matches(probes []signature) bool {
	if len(probes) == 0 {
		return true
	}
	s := d.filter
	s.add(fold(d.note.Path))
next:
	for _, p := range probes {
		for i, b := range p {
			if s[i]&b != b {
				continue next
			}
		}
		return true
	}
	return false
}

// Keep only content digests and membership bits between CLI runs. No names,
// passages, queries or links. Changing the tokenizer requires a new file name.
func signaturePath(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return ""
	}
	dir := filepath.Join(config.CacheDir(), "memory")
	if !filepath.IsAbs(dir) {
		return ""
	}
	// A cache parent can be a symlink or a junction into the notebook.
	// Compare directory identity too, including on case-insensitive volumes.
	info, err := os.Stat(abs)
	if err != nil {
		return ""
	}
	for p := sourcewalk.Canonical(dir); ; p = filepath.Dir(p) {
		if parent, err := os.Stat(p); err == nil && os.SameFile(info, parent) {
			return ""
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	hash := sha256.Sum256([]byte(abs))
	return filepath.Join(dir, "v1-"+hex.EncodeToString(hash[:])+".bin")
}

const signatureBytes = sha256.Size + 8*len(signature{})
const maxSignatures = 50000

func loadSignatures(root string) map[string]signature {
	out := map[string]signature{}
	p := signaturePath(root)
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > int64(maxSignatures*signatureBytes+sha256.Size) {
		return out
	}
	f, err := os.Open(p)
	if err != nil {
		return out
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, fi.Size()+1))
	if err != nil || int64(len(data)) != fi.Size() || len(data) < sha256.Size {
		return out
	}
	records := data[sha256.Size:]
	if len(records)%signatureBytes != 0 || sha256.Sum256(records) != [sha256.Size]byte(data[:sha256.Size]) {
		return out
	}
	for len(records) > 0 {
		var s signature
		for i := range s {
			s[i] = binary.LittleEndian.Uint64(records[sha256.Size+8*i:])
		}
		out[hex.EncodeToString(records[:sha256.Size])] = s
		records = records[signatureBytes:]
	}
	return out
}

func saveSignatures(root string, old map[string]signature, docs map[string]*searchDocument) {
	if len(docs) > maxSignatures {
		return
	}
	entries := make(map[string]signature, len(docs))
	for _, d := range docs {
		if !d.note.Sensitive {
			entries[d.note.Version] = d.filter
		}
	}
	if maps.Equal(entries, old) {
		return
	}
	data := make([]byte, sha256.Size, sha256.Size+len(entries)*signatureBytes)
	for digest, s := range entries {
		data, _ = hex.AppendDecode(data, []byte(digest))
		for _, b := range s {
			data = binary.LittleEndian.AppendUint64(data, b)
		}
	}
	sum := sha256.Sum256(data[sha256.Size:])
	copy(data, sum[:])
	p := signaturePath(root)
	if !filepath.IsAbs(p) {
		return
	}
	cache, err := sourcefs.Create(filepath.Dir(p))
	if err != nil {
		return
	}
	defer cache.Close()
	_ = cache.WriteFileAtomic(filepath.Base(p), data, 0600)
}
