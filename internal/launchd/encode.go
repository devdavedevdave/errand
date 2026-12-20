package launchd

// Plist ⇄ bytes: a thin wrapper around howett.net/plist. Pure, no disk access.

import (
	"fmt"

	"howett.net/plist"
)

// Encode turns a Plist into the XML bytes launchd reads, indented with tabs
// like Apple's own plists.
func Encode(p Plist) ([]byte, error) {
	data, err := plist.MarshalIndent(p, plist.XMLFormat, "\t")
	if err != nil {
		return nil, fmt.Errorf("encode %q: %w", p.Label, err)
	}
	return data, nil
}
