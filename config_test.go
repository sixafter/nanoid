// Copyright (c) 2024-2026 Six After, Inc
//
// This source code is licensed under the Apache 2.0 License found in the
// LICENSE file in the root directory of this source tree.

package nanoid

import (
	"crypto/fips140"
	"io"
	"math/bits"
	"testing"

	ctrdrbg "github.com/sixafter/aes-ctr-drbg"
	"github.com/sixafter/prng-chacha"
	"github.com/stretchr/testify/assert"
)

// Test_Config tests the Config() method of the generator.
func Test_Config(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	gen, err := NewGenerator()
	is.NoError(err, "NewGenerator() should not return an error with the default alphabet")

	config := gen.Config()

	is.Equal(DefaultAlphabet, string(config.RuneAlphabet()), "Config.RuneAlphabet should match the default alphabet")
	is.Equal(uint16(len([]rune(DefaultAlphabet))), config.AlphabetLen(), "Config.AlphabetLen should match the default alphabet length")

	// Update expectedMask calculation based on RuntimeConfig
	expectedMask := uint((1 << bits.Len(uint(config.AlphabetLen()-1))) - 1)
	is.Equal(expectedMask, config.Mask(), "Config.Mask should be correctly calculated")

	is.Equal((config.AlphabetLen()&(config.AlphabetLen()-1)) == 0, config.IsPowerOfTwo(), "Config.IsPowerOfTwo should be correct")
	is.Positive(config.BaseMultiplier(), "Config.BaseMultiplier should be a positive integer")
	is.Positive(config.BitsNeeded(), "Config.BitsNeeded should be a positive integer")
	is.Positive(config.BufferMultiplier(), "Config.BufferMultiplier should be a positive integer")
	is.Positive(config.BufferSize(), "Config.BufferSize should be a positive integer")
	is.NotNil(config.ByteAlphabet(), "Config.ByteAlphabet should not be nil")
	is.Positive(config.BytesNeeded(), "Config.BytesNeeded should be a positive integer")
	is.Equal(true, config.IsASCII(), "Config.IsASCII should be true by default")
	is.Equal(true, config.IsPowerOfTwo(), "Config.IsPowerOfTwo should be true by default")
	is.Positive(config.LengthHint(), "Config.LengthHint should be a positive integer")
	is.Equal(1, config.MaxBytesPerRune(), "Config.MaxBytesPerRune should be 1 by default")
	is.Equal(expectedDefaultReader(), config.RandReader(), "Config.RandReader should follow the FIPS mode by default")
	is.NotNil(config.RuneAlphabet(), "Config.RuneAlphabet should not be nil")
	is.Positive(config.ScalingFactor(), "Config.ScalingFactor should be a positive integer")
}

// This test is functional and environment-aware:
// - By default (non-FIPS), we expect the ChaCha20 PRNG.
// - When run with FIPS enabled (e.g., GODEBUG=fips140=on), we expect AES-CTR-DRBG.
//
// Example:
//
//	go test -v -run TestWithAutoRandReader_SelectsReader
//	GODEBUG=fips140=on go test -v -run TestWithAutoRandReader_SelectsReader
func TestWithAutoRandReader_SelectsReader(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	var cfg ConfigOptions
	opt := WithAutoRandReader()
	opt(&cfg)

	if fips140.Enabled() {
		is.Equal(ctrdrbg.Reader, cfg.RandReader, "when FIPS is enabled, AES-CTR-DRBG must be selected")
		is.NotEqual(prng.Reader, cfg.RandReader, "when FIPS is enabled, ChaCha20 DRBG must NOT be selected")
	} else {
		is.Equal(prng.Reader, cfg.RandReader, "when FIPS is disabled, ChaCha20 DRBG must be selected")
		is.NotEqual(ctrdrbg.Reader, cfg.RandReader, "when FIPS is disabled, AES-CTR-DRBG must NOT be selected")
	}
}

// expectedDefaultReader returns the random source that must be used by default
// for the FIPS mode the test binary is running under.
func expectedDefaultReader() io.Reader {
	if fips140.Enabled() {
		return ctrdrbg.Reader
	}
	return prng.Reader
}

// TestNewGenerator_DefaultReaderFollowsFIPSMode verifies that generators created without
// WithAutoRandReader or WithRandReader select the same random source as the package-level
// Generator. The FIPS half of this test is exercised by GODEBUG=fips140=on (see `make test`).
func TestNewGenerator_DefaultReaderFollowsFIPSMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		options []Option
	}{
		{name: "no options"},
		{name: "custom alphabet", options: []Option{WithAlphabet("abc123")}},
		{name: "custom length hint", options: []Option{WithLengthHint(64)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			is := assert.New(t)

			gen, err := NewGenerator(tt.options...)
			is.NoError(err)
			// Compare identity, not contents: both sources are package-level singletons.
			is.True(expectedDefaultReader() == gen.Config().RandReader(), "default reader must follow the FIPS mode")
			is.True(Generator.Config().RandReader() == gen.Config().RandReader(), "default reader must match the package-level Generator")
		})
	}
}

// TestNewGenerator_ReaderOverridesTakePrecedence verifies that an explicitly supplied reader,
// or a reassigned package-level RandReader, still wins over the FIPS-aware default.
//
// This test reassigns a package-level variable, so it must not call t.Parallel: serial tests
// complete before any parallel test body resumes.
func TestNewGenerator_ReaderOverridesTakePrecedence(t *testing.T) {
	is := assert.New(t)

	original := RandReader
	defer func() { RandReader = original }()

	custom := &cyclicReader{data: []byte{1}}
	RandReader = custom

	gen, err := NewGenerator()
	is.NoError(err)
	is.True(gen.Config().RandReader() == io.Reader(custom), "a reassigned RandReader must be used")

	explicit := &cyclicReader{data: []byte{2}}
	gen, err = NewGenerator(WithRandReader(explicit))
	is.NoError(err)
	is.True(gen.Config().RandReader() == io.Reader(explicit), "WithRandReader must take precedence")
}
