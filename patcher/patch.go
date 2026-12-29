package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/klauspost/compress/zstd"
)

// Op décrit un morceau du fichier final.
type Op struct {
	K    string `json:"k"`           // L littéral, C copie d'origine, D delta
	N    int64  `json:"n,omitempty"` // L : taille ; D : taille du delta
	Name string `json:"f,omitempty"`
	Size int64  `json:"s,omitempty"` // taille du fichier d'origine
	CRC  uint32 `json:"c,omitempty"` // CRC-32 du fichier d'origine
}

// Header est l'en-tête du patch.
type Header struct {
	Version string `json:"version"`
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
	LitLen  int64  `json:"litlen"`
	Ops     []Op   `json:"ops"`
}

func parsePatch(p []byte) (*Header, []byte, []byte, error) {
	if len(p) < 4 {
		return nil, nil, nil, errors.New("patch vide")
	}
	n := int64(binary.LittleEndian.Uint32(p))
	dec, err := zstd.NewReader(nil, zstd.WithDecoderMaxWindow(1<<30))
	if err != nil {
		return nil, nil, nil, err
	}
	defer dec.Close()
	js, err := dec.DecodeAll(p[4:4+n], nil)
	if err != nil {
		return nil, nil, nil, err
	}
	var h Header
	if err = json.Unmarshal(js, &h); err != nil {
		return nil, nil, nil, err
	}
	rest := p[4+n:]
	lit, err := dec.DecodeAll(rest[:h.LitLen], nil)
	if err != nil {
		return nil, nil, nil, err
	}
	return &h, lit, rest[h.LitLen:], nil
}

type source struct {
	files   map[string][]*zip.File
	closers []io.Closer
}

func (s *source) Close() {
	for _, c := range s.closers {
		c.Close()
	}
}

func (s *source) index(r *zip.Reader, base io.ReaderAt) error {
	for _, f := range r.File {
		if strings.HasSuffix(strings.ToLower(f.Name), ".apk") && !strings.HasPrefix(f.Name, "assets/") {
			// .xapk / .apks : APK rangés dans une archive
			if f.Method != zip.Store {
				return fmt.Errorf("décompresse d'abord l'archive, puis donne les fichiers .apk qu'elle contient (%s)", f.Name)
			}
			off, err := f.DataOffset()
			if err != nil {
				return err
			}
			sec := io.NewSectionReader(base, off, int64(f.UncompressedSize64))
			in, err := zip.NewReader(sec, sec.Size())
			if err != nil {
				return err
			}
			if err = s.index(in, sec); err != nil {
				return err
			}
			continue
		}
		s.files[f.Name] = append(s.files[f.Name], f)
	}
	return nil
}

func openSource(paths []string) (*source, error) {
	s := &source{files: map[string][]*zip.File{}}
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			s.Close()
			return nil, err
		}
		s.closers = append(s.closers, f)
		st, err := f.Stat()
		if err != nil {
			s.Close()
			return nil, err
		}
		z, err := zip.NewReader(f, st.Size())
		if err != nil {
			s.Close()
			return nil, fmt.Errorf("%s n'est pas un APK lisible : %w", filepath.Base(p), err)
		}
		if err = s.index(z, f); err != nil {
			s.Close()
			return nil, err
		}
	}
	return s, nil
}

func (s *source) find(o Op) *zip.File {
	for _, f := range s.files[o.Name] {
		if f.CRC32 == o.CRC && int64(f.UncompressedSize64) == o.Size {
			return f
		}
	}
	return nil
}

func applyPatch(patch []byte, inputs []string, out string, progress func(done, total int64)) (err error) {
	h, lit, deltas, err := parsePatch(patch)
	if err != nil {
		return err
	}
	src, err := openSource(inputs)
	if err != nil {
		return err
	}
	defer src.Close()

	var missing, different []string
	for _, o := range h.Ops {
		if o.K != "L" && src.find(o) == nil {
			if len(src.files[o.Name]) > 0 {
				different = append(different, o.Name)
			} else {
				missing = append(missing, o.Name)
			}
		}
	}
	if len(missing)+len(different) > 0 {
		ex := append(append([]string{}, different...), missing...)
		if len(ex) > 5 {
			ex = ex[:5]
		}
		return fmt.Errorf("ce n'est pas le bon jeu d'origine (il faut la version japonaise 1.0.05, non modifiée).\n%d fichiers différents, %d fichiers absents, par exemple :\n  %s",
			len(different), len(missing), strings.Join(ex, "\n  "))
	}

	tmp := out + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("supprime d'abord le fichier incomplet %s", tmp)
		}
		return err
	}
	defer func() {
		f.Close()
		if err != nil {
			os.Remove(tmp)
		}
	}()
	sum := sha256.New()
	bw := bufio.NewWriterSize(f, 1<<20)
	w := io.MultiWriter(bw, sum)
	var done int64
	for _, o := range h.Ops {
		var n int64
		switch o.K {
		case "L":
			if _, err = w.Write(lit[:o.N]); err != nil {
				return err
			}
			lit, n = lit[o.N:], o.N
		case "C", "D":
			r, e := src.find(o).Open()
			if e != nil {
				return e
			}
			if o.K == "C" {
				n, err = io.Copy(w, r)
			} else {
				var old, cur []byte
				if old, err = io.ReadAll(r); err == nil {
					cur, err = undelta(old, deltas[:o.N])
				}
				if err == nil {
					_, err = w.Write(cur)
				}
				deltas, n = deltas[o.N:], int64(len(cur))
			}
			r.Close()
			if err != nil {
				return fmt.Errorf("%s : %w", o.Name, err)
			}
		default:
			return fmt.Errorf("opération inconnue %q", o.K)
		}
		done += n
		if progress != nil {
			progress(done, h.Size)
		}
	}
	if err = bw.Flush(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != h.SHA256 || done != h.Size {
		return fmt.Errorf("le résultat est incorrect (empreinte %s)", got)
	}
	return os.Rename(tmp, out)
}

func undelta(old, delta []byte) ([]byte, error) {
	d, err := zstd.NewReader(bytes.NewReader(delta), zstd.WithDecoderDictRaw(0, old),
		zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(1<<30))
	if err != nil {
		return nil, err
	}
	defer d.Close()
	return io.ReadAll(d)
}
