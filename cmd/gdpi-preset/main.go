package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/goodbyedpiwin/gdpi-preset/internal/preset"
)

func main() {
	mode := flag.Int("mode", 9, "GoodbyeDPI preset mode (1..9)")
	sni := flag.Int("sni-split", 2, "HTTPS SNI fragmentation offset")
	dns := flag.String("dns", "77.88.8.8", "Custom DNS IPv4 address")
	bl := flag.String("blacklist", "russia-blacklist.txt", "Optional host list path")
	flag.Parse()

	out := preset.Build(*mode, *sni, *dns, *bl)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
		os.Exit(1)
	}
}
