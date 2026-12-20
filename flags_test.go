package viper

import (
	"testing"
	"time"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBindFlagValueSet(t *testing.T) {
	Reset()
	flagSet := pflag.NewFlagSet("test", pflag.ContinueOnError)

	testValues := map[string]*string{
		"host":     nil,
		"port":     nil,
		"endpoint": nil,
	}

	mutatedTestValues := map[string]string{
		"host":     "localhost",
		"port":     "6060",
		"endpoint": "/public",
	}

	for name := range testValues {
		testValues[name] = flagSet.String(name, "", "test")
	}

	flagValueSet := pflagValueSet{flagSet}

	err := BindFlagValues(flagValueSet)
	require.NoError(t, err, "error binding flag set")

	flagSet.VisitAll(func(flag *pflag.Flag) {
		flag.Value.Set(mutatedTestValues[flag.Name])
		flag.Changed = true
	})

	for name, expected := range mutatedTestValues {
		assert.Equal(t, expected, Get(name))
	}
}

func TestBindFlagValue(t *testing.T) {
	testString := "testing"
	testValue := newStringValue(testString, &testString)

	flag := &pflag.Flag{
		Name:    "testflag",
		Value:   testValue,
		Changed: false,
	}

	flagValue := pflagValue{flag}
	BindFlagValue("testvalue", flagValue)

	assert.Equal(t, testString, Get("testvalue"))

	flag.Value.Set("testing_mutate")
	flag.Changed = true // hack for pflag usage

	assert.Equal(t, "testing_mutate", Get("testvalue"))
}

func TestDurationSliceFlag(t *testing.T) {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.DurationSlice("durs", []time.Duration{}, "durations")

	v := New()
	require.NoError(t, v.BindPFlags(fs))

	// Default empty durationSlice should return an empty non-nil slice, matching other slice flag types.
	assert.Equal(t, []time.Duration{}, v.Get("durs"))

	// Changed empty durationSlice (e.g. cleared via SliceValue.Replace) should also return an empty non-nil slice.
	f := fs.Lookup("durs")
	require.NoError(t, f.Value.(pflag.SliceValue).Replace([]string{}))
	f.Changed = true
	assert.Equal(t, []time.Duration{}, v.Get("durs"))

	// Non-empty durationSlice values continue to parse properly.
	require.NoError(t, fs.Parse([]string{"--durs=1s,2m"}))
	assert.Equal(t, []time.Duration{time.Second, 2 * time.Minute}, v.Get("durs"))
}
