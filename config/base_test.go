package config_test

import (
	"testing"

	oci "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.wikimedia.org/repos/releng/blubber/config"
)

func TestBaseConfigYAML(t *testing.T) {
	t.Run("shorthand", func(t *testing.T) {
		cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base: an.example/image
    variants:
      build: {}`))

		require.NoError(t, err)
		assert.Equal(t, config.BaseConfig{Ref: "an.example/image"}, cfg.Base)
	})

	t.Run("longhand", func(t *testing.T) {
		cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    variants:
      build:
        base:
          ref: an.example/image
          platform: linux/amd64`))

		require.NoError(t, err)
		assert.Equal(t,
			config.BaseConfig{Ref: "an.example/image", Platform: "linux/amd64"},
			cfg.Variants["build"].Base,
		)
	})

	t.Run("null", func(t *testing.T) {
		cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base: null
    variants:
      build: {}`))

		require.NoError(t, err)
		assert.True(t, cfg.Base.IsScratch())
	})

	t.Run("unknown field", func(t *testing.T) {
		_, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    variants:
      build:
        base:
          ref: an.example/image
          platfrom: linux/amd64`))

		assert.Error(t, err)
	})
}

func TestBaseConfigMerge(t *testing.T) {
	t.Run("ref and platform", func(t *testing.T) {
		base := config.BaseConfig{Ref: "foo", Platform: "linux/amd64"}
		base.Merge(config.BaseConfig{Ref: "bar", Platform: "linux/arm64"})

		assert.Equal(t, config.BaseConfig{Ref: "bar", Platform: "linux/arm64"}, base)
	})

	t.Run("ref only", func(t *testing.T) {
		base := config.BaseConfig{Ref: "foo", Platform: "linux/amd64"}
		base.Merge(config.BaseConfig{Ref: "bar"})

		assert.Equal(t, config.BaseConfig{Ref: "bar"}, base)
	})

	t.Run("platform only", func(t *testing.T) {
		base := config.BaseConfig{Ref: "foo"}
		base.Merge(config.BaseConfig{Platform: "linux/arm64"})

		assert.Equal(t, config.BaseConfig{Ref: "foo", Platform: "linux/arm64"}, base)
	})
}

func TestBaseConfigInheritance(t *testing.T) {
	cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base:
      ref: an.example/toolchain
      platform: linux/amd64
    variants:
      build: {}
      production:
        base: an.example/runtime
      emulated:
        base:
          platform: linux/arm64`))

	require.NoError(t, err)
	config.BuildIncludesDepGraph(cfg)

	t.Run("no base", func(t *testing.T) {
		variant, err := config.ExpandVariant(cfg, "build")

		require.NoError(t, err)
		assert.Equal(t,
			config.BaseConfig{Ref: "an.example/toolchain", Platform: "linux/amd64"},
			variant.Base,
		)
	})

	t.Run("ref replaces the inherited base", func(t *testing.T) {
		variant, err := config.ExpandVariant(cfg, "production")

		require.NoError(t, err)
		assert.Equal(t, config.BaseConfig{Ref: "an.example/runtime"}, variant.Base)
	})

	t.Run("platform only replaces the inherited platform", func(t *testing.T) {
		variant, err := config.ExpandVariant(cfg, "emulated")

		require.NoError(t, err)
		assert.Equal(t,
			config.BaseConfig{Ref: "an.example/toolchain", Platform: "linux/arm64"},
			variant.Base,
		)
	})
}

func TestBaseConfigOCIPlatform(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		platform, err := config.BaseConfig{Ref: "foo"}.OCIPlatform()

		require.NoError(t, err)
		assert.Nil(t, platform)
	})

	t.Run("valid", func(t *testing.T) {
		platform, err := config.BaseConfig{Ref: "foo", Platform: "linux/arm64/v8"}.OCIPlatform()

		require.NoError(t, err)
		assert.Equal(t, &oci.Platform{OS: "linux", Architecture: "arm64", Variant: "v8"}, platform)
	})

	t.Run("invalid", func(t *testing.T) {
		_, err := config.BaseConfig{Ref: "foo", Platform: "not a platform"}.OCIPlatform()

		assert.Error(t, err)
	})
}

func TestBaseConfigValidation(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		err := config.Validate(config.CommonConfig{
			Base: config.BaseConfig{Ref: "foo", Platform: "linux/amd64"},
		})

		assert.Nil(t, err)
	})

	t.Run("bad platform", func(t *testing.T) {
		err := config.Validate(config.CommonConfig{
			Base: config.BaseConfig{Ref: "foo", Platform: "not a platform"},
		})

		if assert.True(t, config.IsValidationError(err)) {
			msg := config.HumanizeValidationError(err)

			assert.Equal(t, `platform: "not a platform" is not a valid platform`, msg)
		}
	})
}
