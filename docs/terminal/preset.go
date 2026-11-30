// Package terminal holds PyxForge's terminal documents: the Starship prompt preset that
// Settings > Terminal > Install Prompt Preset writes (owner review F13, Phase 10).
package terminal

import _ "embed"

// StarshipPreset is docs/terminal/starship.toml.
//
//go:embed starship.toml
var StarshipPreset []byte
