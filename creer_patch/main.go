// Fabrique patch.bin : creer_patch <original.apk> <reference.apk> <version> <patch.bin>
// La référence doit avoir toutes ses entrées stockées (voir make_reference.py). Nécessite la commande zstd.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
)

type Op struct {
	K    string `json:"k"`
	N    int64  `json:"n,omitempty"`
	Name string `json:"f,omitempty"`
	Size int64  `json:"s,omitempty"`
	CRC  uint32 `json:"c,omitempty"`
}
type Header struct {
	Version string `json:"version"`
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
	LitLen  int64  `json:"litlen"`
	Ops     []Op   `json:"ops"`
}

func ck(e error) {
	if e != nil {
		panic(e)
	}
}
func read(f *zip.File) []byte {
	r, e := f.Open()
	ck(e)
	defer r.Close()
	b, e := io.ReadAll(r)
	ck(e)
	return b
}
func zst(tmp, name string, data, ref []byte) []byte {
	p := filepath.Join(tmp, name)
	ck(os.WriteFile(p, data, 0o600))
	args := []string{"-q", "-19", "--long=27", p, "-o", p + ".z"}
	if ref != nil {
		ck(os.WriteFile(p+".ref", ref, 0o600))
		args = append(args, "--patch-from", p+".ref")
	}
	o, e := exec.Command("zstd", args...).CombinedOutput()
	if e != nil {
		panic(string(o))
	}
	b, e := os.ReadFile(p + ".z")
	ck(e)
	return b
}

func main() {
	orig, e := zip.OpenReader(os.Args[1])
	ck(e)
	of := map[string]*zip.File{}
	for _, f := range orig.File {
		of[f.Name] = f
	}
	ref, e := os.Open(os.Args[2])
	ck(e)
	st, _ := ref.Stat()
	rz, e := zip.NewReader(ref, st.Size())
	ck(e)
	type ent struct {
		f   *zip.File
		off int64
	}
	var es []ent
	for _, f := range rz.File {
		o, e := f.DataOffset()
		ck(e)
		es = append(es, ent{f, o})
	}
	sort.Slice(es, func(i, j int) bool { return es[i].off < es[j].off })
	// Petits fichiers qui changent selon la façon dont l'APK a été emballé : toujours fournis par le patch.
	own := map[string]bool{"AndroidManifest.xml": true, "resources.arsc": true}
	var lit bytes.Buffer
	var ops []Op
	pos := int64(0)
	addLit := func(to int64) {
		if to > pos {
			_, e := io.Copy(&lit, io.NewSectionReader(ref, pos, to-pos))
			ck(e)
			if k := len(ops); k > 0 && ops[k-1].K == "L" {
				ops[k-1].N += to - pos
			} else {
				ops = append(ops, Op{K: "L", N: to - pos})
			}
			pos = to
		}
	}
	type job struct {
		op int
		f  *zip.File
	}
	var jobs []job
	for _, x := range es {
		o := of[x.f.Name]
		n := int64(x.f.UncompressedSize64)
		if o == nil || own[x.f.Name] || n == 0 || filepath.Dir(x.f.Name) == "META-INF" {
			if n > 0 {
				fmt.Println("fourni par le patch :", x.f.Name, n)
			}
			continue
		}
		if x.f.Method != zip.Store {
			panic("entrée compressée : " + x.f.Name)
		}
		addLit(x.off)
		op := Op{K: "C", Name: x.f.Name, Size: int64(o.UncompressedSize64), CRC: o.CRC32}
		if o.CRC32 != x.f.CRC32 || o.UncompressedSize64 != x.f.UncompressedSize64 {
			op.K = "D"
			jobs = append(jobs, job{len(ops), x.f})
		}
		ops = append(ops, op)
		pos += n
	}
	addLit(st.Size())
	tmp, e := os.MkdirTemp(os.Getenv("TMPDIR"), "patch")
	ck(e)
	defer os.RemoveAll(tmp)
	deltas := make([][]byte, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan int, runtime.NumCPU())
	for i, j := range jobs {
		wg.Add(1)
		sem <- 1
		go func() {
			defer func() { <-sem; wg.Done() }()
			deltas[i] = zst(tmp, fmt.Sprint(i), read(j.f), read(of[j.f.Name]))
			ops[j.op].N = int64(len(deltas[i]))
		}()
	}
	wg.Wait()
	h := sha256.New()
	_, e = io.Copy(h, io.NewSectionReader(ref, 0, st.Size()))
	ck(e)
	lz := zst(tmp, "lit", lit.Bytes(), nil)
	js, _ := json.Marshal(Header{os.Args[3], st.Size(), hex.EncodeToString(h.Sum(nil)), int64(len(lz)), ops})
	hz := zst(tmp, "hdr", js, nil)
	out := binary.LittleEndian.AppendUint32(nil, uint32(len(hz)))
	out = append(append(out, hz...), lz...)
	for _, d := range deltas {
		out = append(out, d...)
	}
	ck(os.WriteFile(os.Args[4], out, 0o644))
	fmt.Printf("%d opérations, %d deltas, littéraux %d (%d compressés), patch %d octets\nsha256 du résultat %s\n",
		len(ops), len(jobs), lit.Len(), len(lz), len(out), hex.EncodeToString(h.Sum(nil)))
}
