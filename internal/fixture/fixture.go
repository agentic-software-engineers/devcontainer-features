// Package fixture holds the example values the tests use, one for each part a value plays, so every
// test reads the same and a value changes in one place. The values live in fixture.env, which the
// shell tests source too.
package fixture

import (
	_ "embed"
	"strings"
)

//go:embed fixture.env
var env string

// values maps each name in fixture.env to its value.
var values = parse(env)

// The example values, named as in fixture.env.
var (
	Host             = values["HOST"]
	OtherHost        = values["OTHER_HOST"]
	AptHost          = values["APT_HOST"]
	SecurityHost     = values["SECURITY_HOST"]
	LastHost         = values["LAST_HOST"]
	MirrorHost       = values["MIRROR_HOST"]
	TelemetryHost    = values["TELEMETRY_HOST"]
	GiteaHost        = values["GITEA_HOST"]
	Secret           = values["SECRET"]
	Header           = values["HEADER"]
	Key              = values["KEY"]
	Signin           = values["SIGNIN"]
	TokenURL         = values["TOKEN_URL"]
	RevokeURL        = values["REVOKE_URL"]
	KeyURL           = values["KEY_URL"]
	KeyField         = values["KEY_FIELD"]
	Owner            = values["OWNER"]
	Email            = values["EMAIL"]
	Icon             = values["ICON"]
	Extension        = values["EXTENSION"]
	OtherExtension   = values["OTHER_EXTENSION"]
	BuiltinExtension = values["BUILTIN_EXTENSION"]
)

// parse reads NAME=value lines, passing over comments and blank lines.
func parse(text string) map[string]string {
	parsed := map[string]string{}
	// Read each line of the file
	for _, line := range strings.Split(text, "\n") {
		name, value, found := strings.Cut(line, "=")
		// Take each assignment
		if found && !strings.HasPrefix(line, "#") {
			parsed[name] = value
		}
	}
	return parsed
}
