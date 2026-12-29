package presets

import _ "embed"

//go:embed standard.yaml
var standard []byte

//go:embed vague.yaml
var vague []byte

const Standard = "standard"

var Sources = map[string][]byte{
	Standard: standard,
	"vague":  vague,
}
