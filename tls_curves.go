package janus

import (
	"crypto/tls"

	"github.com/caddyserver/caddy/v2/modules/caddytls"
)

// pqHybridCurves are post-quantum hybrid key exchanges that crypto/tls
// implements but caddytls does not yet name. Registering them lets the
// stock `tls { curves … }` directive (and the JSON `curves` list) select
// them; the names match caddyserver/caddy#8497, so once Caddy ships them
// the registration below finds them present and changes nothing.
var pqHybridCurves = map[string]tls.CurveID{
	"secp256r1mlkem768":  tls.SecP256r1MLKEM768,
	"secp384r1mlkem1024": tls.SecP384r1MLKEM1024,
}

func init() {
	// caddytls initializes SupportedCurves before this package's init
	// runs (Go orders a package's dependencies first), and Caddy reads it
	// only while adapting and provisioning config, after all inits.
	for name, id := range pqHybridCurves {
		if _, ok := caddytls.SupportedCurves[name]; !ok {
			caddytls.SupportedCurves[name] = id
		}
	}
}
