// Package channels models release channels (spec §17). Each channel has an
// independent manifest, patch chain, and version.
package channels

import (
	"fmt"
	"strings"
)

// Channel identifies a release track.
type Channel string

const (
	Stable       Channel = "stable"
	PTR          Channel = "ptr" // Public Test Realm
	Experimental Channel = "experimental"
	Internal     Channel = "internal"
)

// All returns every supported channel.
func All() []Channel {
	return []Channel{Stable, PTR, Experimental, Internal}
}

// Parse normalizes and validates a channel name.
func Parse(s string) (Channel, error) {
	c := Channel(strings.ToLower(strings.TrimSpace(s)))
	switch c {
	case Stable, PTR, Experimental, Internal:
		return c, nil
	default:
		return "", fmt.Errorf("unknown channel %q", s)
	}
}

// String implements fmt.Stringer.
func (c Channel) String() string { return string(c) }

// ManifestObject returns the S3 object key for this channel's manifest
// (spec §16: manifests/<channel>.json).
func (c Channel) ManifestObject() string {
	return "manifests/" + string(c) + ".json"
}

// PatchDir returns the S3 prefix holding patches for this channel
// (spec §16: patches/<from>_to_<to>/).
func (c Channel) PatchDir(from, to string) string {
	return fmt.Sprintf("patches/%s/%s_to_%s", string(c), from, to)
}

// BuildDir returns the S3 prefix for built files of this channel
// (spec §16: builds/<channel>/).
func (c Channel) BuildDir() string {
	return "builds/" + string(c) + "/"
}
