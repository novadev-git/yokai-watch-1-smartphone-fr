// Applique la traduction française à l'APK japonais d'origine de Yo-kai Watch 1 (smartphone).
package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed data/patch.bin
var patch []byte

const outName = "yokai-watch-1-fr.apk"

var stdin = bufio.NewReader(os.Stdin)

func ask(q string) string {
	fmt.Print(q)
	s, _ := stdin.ReadString('\n')
	return strings.Trim(strings.TrimSpace(s), `"'`)
}

func run() error {
	fmt.Println("Yo-kai Watch 1 smartphone : traduction française (patch amateur, non officiel)")
	in := os.Args[1:]
	if len(in) == 0 {
		p := ask("\nGlisse ici l'APK japonais d'origine (ou tape son chemin), puis appuie sur Entrée :\n> ")
		if p == "" {
			return fmt.Errorf("aucun fichier donné")
		}
		in = []string{p}
	}
	out := filepath.Join(filepath.Dir(in[0]), outName)
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s existe déjà : déplace-le ou renomme-le, puis recommence", out)
	}
	fmt.Println("\nVérification puis création de l'APK (prévois 2,2 Go libres)...")
	last := int64(-1)
	err := applyPatch(patch, in, out, func(d, t int64) {
		if p := d * 100 / t; p != last {
			last = p
			fmt.Printf("\r%3d %%", p)
		}
	})
	fmt.Println()
	if err != nil {
		return err
	}
	fmt.Println("Terminé, résultat vérifié :", out)
	fmt.Println("Copie ce fichier sur ton téléphone Android et ouvre-le pour l'installer.")
	return nil
}

func main() {
	err := run()
	if err != nil {
		fmt.Println("\nERREUR :", err)
	}
	if fi, e := os.Stdin.Stat(); e == nil && fi.Mode()&os.ModeCharDevice != 0 {
		ask("\nAppuie sur Entrée pour fermer.")
	}
	if err != nil {
		os.Exit(1)
	}
}
