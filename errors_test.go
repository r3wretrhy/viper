package viper

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFileNotFoundErrorUnwrap(t *testing.T) {
	v := New()
	v.SetConfigFile("nonexistent_config_file.yaml")

	err := v.ReadInConfig()
	assert.ErrorAs(t, err, &FileNotFoundError{})
	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestConfigMarshalErrorUnwrap(t *testing.T) {
	cause := errors.New("marshal boom")
	err := ConfigMarshalError{err: cause}

	assert.ErrorIs(t, err, cause)
}
