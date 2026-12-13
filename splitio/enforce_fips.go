//go:build enforce_fips
// +build enforce_fips

package splitio

import "crypto/fips140"

func init() {
	if !fips140.Enabled() {
		panic("splitd FIPS build started without FIPS 140-3 mode")
	}
}
