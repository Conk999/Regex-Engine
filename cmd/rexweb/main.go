// Command rexweb builds the offline Rex visualizer from the repository root.
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return string(b)
}

func build() (string, error) {
	dir, err := os.MkdirTemp("", "rexweb-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "rex.wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", path, "./web/wasm")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	gw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := gw.Write(b); err != nil {
		return "", err
	}
	if err := gw.Close(); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func main() {
	out := flag.String("o", "dist/index.html", "output HTML file")
	flag.Parse()
	wasm, err := build()
	if err != nil {
		log.Fatal(err)
	}
	worker, _ := json.Marshal(read(filepath.Join(runtime.GOROOT(), "lib", "wasm", "wasm_exec.js")) + "\n" + read("web/worker.js"))
	html := strings.NewReplacer("/*STYLE*/", read("web/style.css"), "/*SCRIPT*/", read("web/graph.js")+"\n"+read("web/app.js"), "__WORKER__", string(worker), "__WASM__", wasm).Replace(read("web/index.html"))
	if err := os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, []byte(html), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Built %s (%d bytes)\n", *out, len(html))
}
