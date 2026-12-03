package deploy

import (
	"path/filepath"
	"strings"

	"github.com/tevfik/fleet-router/internal/config"
	"github.com/tevfik/fleet-router/internal/store"
)

// Test seams: the Ollama manifest lookup and the store's hash record (both read-only).
var (
	ollamaNameOf = store.OllamaNameFor
	storeSHAOf   = func(path string) string {
		return store.Open(filepath.Join(filepath.Dir(config.StatsPath()), "store")).KnownSHA(path)
	}
)

// endpointSlug names an endpoint after its model: the Ollama name when the file is an Ollama blob a manifest names
// (gemma4:12b -> gemma4-12b), else, for a blob (sha256-<hex>, a name that says nothing), the GGUF's general.name, else
// the file name. general is the GGUF's own name ("" when unknown).
func endpointSlug(modelPath, general string) string {
	base := filepath.Base(modelPath)
	if n := ollamaNameOf(modelPath); n != "" {
		return config.Slug(n)
	}
	if store.OllamaBlobSHA(modelPath) != "" {
		if g := config.Slug(general); g != "" && !strings.HasPrefix(g, "sha256-") {
			return g
		}
		return "sha256-" + store.OllamaBlobSHA(modelPath)[:12]
	}
	return config.Slug(base)
}

// knownModelSHA is the content hash of the model file when it is already known without reading the file (an Ollama
// blob's name, or the store's record of it), else "". A big file is never hashed for this.
func knownModelSHA(path string) string {
	if h := store.OllamaBlobSHA(path); h != "" {
		return h
	}
	return storeSHAOf(path)
}

// MasterAlias is the name the master's llama-server answers to when its extra arguments give one (--alias NAME,
// --alias=NAME or -a NAME), else "". A deploy with an alias registers its endpoint under it: the file name changes
// with every new quantization, and whatever asks the router for the model by name (agents, editors) broke when a
// redeploy without --name registered the file name instead.
func MasterAlias(args []string) string {
	for i, a := range args {
		switch {
		case (a == "--alias" || a == "-a") && i+1 < len(args):
			return strings.TrimSpace(args[i+1])
		case strings.HasPrefix(a, "--alias="):
			return strings.TrimSpace(strings.TrimPrefix(a, "--alias="))
		}
	}
	return ""
}

// registeredModel is the model name an endpoint of this deploy is registered under: the alias, else the file name.
func registeredModel(modelPath string, masterArgs []string) string {
	if a := MasterAlias(masterArgs); a != "" {
		return a
	}
	return filepath.Base(modelPath)
}
