package config

import (
	"bytes"
	"encoding/json"

	"github.com/containerd/containerd/platforms"
	oci "github.com/opencontainers/image-spec/specs-go/v1"
)

// BaseConfig holds the base build context of a variant and the options to
// use when the context is resolved.
type BaseConfig struct {
	// Ref is the base build context. It can be a variant, a named context,
	// or an image reference.
	Ref string `json:"ref" validate:"omitempty,context"`

	// Platform is the platform to use when the base is resolved, e.g.
	// "linux/amd64". If it is empty, the target platform is used.
	Platform string `json:"platform" validate:"omitempty,platform"`
}

// UnmarshalJSON implements json.Unmarshaler to handle both shorthand and
// longhand base configuration.
//
// Shorthand: "an.example/image"
// Longhand: { "ref": "an.example/image", "platform": "linux/amd64" }
func (bc *BaseConfig) UnmarshalJSON(unmarshal []byte) error {
	var ref string
	err := json.Unmarshal(unmarshal, &ref)

	if err == nil {
		*bc = BaseConfig{Ref: ref}
		return nil
	}

	if !IsUnmarshalTypeError(err) {
		return err
	}

	// Shorthand failed. Try longhand. Use an alias type to prevent recursion.
	type baseConfig BaseConfig
	longhand := baseConfig{}

	dec := json.NewDecoder(bytes.NewReader(unmarshal))
	dec.DisallowUnknownFields()

	err = dec.Decode(&longhand)
	if err != nil {
		return err
	}

	*bc = BaseConfig(longhand)
	return nil
}

// Merge takes another BaseConfig and merges it into this one.
//
// If the other BaseConfig has a ref, it replaces this one as a whole. The
// platform does not go from one base to a different base. If the other
// BaseConfig has only a platform, the platform replaces this one's platform.
func (bc *BaseConfig) Merge(bc2 BaseConfig) {
	if bc2.Ref != "" {
		*bc = bc2
		return
	}

	if bc2.Platform != "" {
		bc.Platform = bc2.Platform
	}
}

// IsScratch returns whether no base ref is set.
func (bc BaseConfig) IsScratch() bool {
	return bc.Ref == ""
}

// OCIPlatform returns the parsed and normalized platform, or nil if no
// platform is set.
func (bc BaseConfig) OCIPlatform() (*oci.Platform, error) {
	if bc.Platform == "" {
		return nil, nil
	}

	platform, err := platforms.Parse(bc.Platform)
	if err != nil {
		return nil, err
	}

	return &platform, nil
}
