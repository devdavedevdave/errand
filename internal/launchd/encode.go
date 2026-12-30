package launchd

import (
	"fmt"

	"howett.net/plist"
)

func Encode(p Plist) ([]byte, error) {
	data, err := plist.MarshalIndent(p, plist.XMLFormat, "\t")
	if err != nil {
		return nil, fmt.Errorf("encode %q: %w", p.Label, err)
	}
	return data, nil
}
