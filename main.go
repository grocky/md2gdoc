package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	imgFormat  = flag.String("img", "png", "diagram image format: png|svg")
	pdfOnly    = flag.Bool("pdf-only", false, "only generate PDF")
	docxOnly   = flag.Bool("docx-only", false, "only generate DOCX")
	gdocOnly   = flag.Bool("gdoc-only", false, "only generate ODT for Google Docs")
	title      = flag.String("title", "", "override document title metadata")
	outDirFlag = flag.String("out", "build", "output directory")
	scale      = flag.Float64("scale", 1.2, "diagram scale for PNG via mmdc")
	bg         = flag.String("bg", "white", "background for PNG via mmdc")
	markdownIn string
	mermaidRe  = regexp.MustCompile("(?is)```(mermaid|mermaidjs)\\s*\\n(.*?)\\n```")
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <input.md> [flags]\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(2)
	}
	markdownIn = flag.Arg(0)

	if err := ensure("mmdc"); err != nil {
		fail("mmdc not found on PATH. Install with: npm i -g @mermaid-js/mermaid-cli")
	}
	if err := ensure("pandoc"); err != nil {
		fail("pandoc not found on PATH.")
	}
	if !*docxOnly && !*gdocOnly { // PDF path requires tectonic as the pdf-engine
		if err := ensure("tectonic"); err != nil {
			fail("tectonic not found on PATH (required for PDF).")
		}
	}

	inBytes, err := os.ReadFile(markdownIn)
	if err != nil {
		fail("read input: %v", err)
	}
	inBase := strings.TrimSuffix(filepath.Base(markdownIn), filepath.Ext(markdownIn))

	outDir := *outDirFlag
	assetsDir := filepath.Join(outDir, inBase+"_assets")
	must(os.MkdirAll(assetsDir, 0o755))

	// Replace mermaid fences with image links
	idx := 0
	newMD := mermaidRe.ReplaceAllStringFunc(string(inBytes), func(m string) string {
		idx++
		sub := mermaidRe.FindStringSubmatch(m)
		code := strings.TrimSpace(sub[2])
		name := fmt.Sprintf("diagram_%d.%s", idx, *imgFormat)
		imgPath := filepath.Join(assetsDir, name)
		must(renderMermaid(code, imgPath, *imgFormat, *scale, *bg))
		alt := fmt.Sprintf("Mermaid diagram %d", idx)
		return fmt.Sprintf("![%s](%s)", alt, pathForMD(imgPath))
	})

	// Write preprocessed markdown
	preMD := filepath.Join(outDir, inBase+".preprocessed.md")
	must(os.WriteFile(preMD, []byte(newMD), 0o644))

	// Run pandoc
	metaTitle := *title
	if metaTitle == "" {
		metaTitle = inBase
	}
	if !*docxOnly && !*gdocOnly {
		pdfOut := filepath.Join(outDir, inBase+".pdf")
		must(runCmd("pandoc",
			preMD,
			"-f", "gfm",
			"--pdf-engine", "tectonic",
			"--metadata", "title="+metaTitle,
			"-o", pdfOut,
		))
		fmt.Println("PDF :", pdfOut)
	}
	if !*pdfOnly && !*gdocOnly {
		docxOut := filepath.Join(outDir, inBase+".docx")
		must(runCmd("pandoc",
			preMD,
			"-f", "gfm",
			"-o", docxOut,
		))
		fmt.Println("DOCX:", docxOut)
	}
	if *gdocOnly || (!*pdfOnly && !*docxOnly) {
		odtOut := filepath.Join(outDir, inBase+".odt")
		must(runCmd("pandoc",
			preMD,
			"-f", "markdown",
			"-t", "odt",
			"-s",
			"-o", odtOut,
		))
		fmt.Println("ODT :", odtOut)
	}
	fmt.Println("Done.")
}

func renderMermaid(code, outPath, format string, scale float64, bg string) error {
	tmpDir := filepath.Dir(outPath)
	tmpMMD := filepath.Join(tmpDir, strings.TrimSuffix(filepath.Base(outPath), filepath.Ext(outPath))+".mmd")
	if err := os.WriteFile(tmpMMD, []byte(code), 0o644); err != nil {
		return err
	}
	args := []string{"-i", tmpMMD, "-o", outPath}
	// Tweak defaults: for PNG, set background & scale for legibility
	if strings.EqualFold(format, "png") {
		args = append(args, "-b", bg, "-s", fmt.Sprintf("%g", scale))
	}
	return runCmd("mmdc", args...)
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = os.Stdout
	cmd.Env = os.Environ()
	if err := cmd.Run(); err != nil {
		return errors.New(strings.TrimSpace(stderr.String()))
	}
	return nil
}

func ensure(bin string) error {
	_, err := exec.LookPath(bin)
	return err
}

func must(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", a...)
	os.Exit(1)
}

func pathForMD(p string) string {
	// Normalize to forward slashes for Markdown
	return filepath.ToSlash(p)
}
