package entity

import (
	"errors"
	"testing"
)

func TestValidateOriginalURL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "https URL", value: "https://example.com/path?query=value"},
		{name: "http URL", value: "http://example.com"},
		{name: "missing scheme", value: "example.com", wantErr: true},
		{name: "unsupported scheme", value: "ftp://example.com/file", wantErr: true},
		{name: "missing host", value: "https:///path", wantErr: true},
		{name: "empty URL", value: "", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateOriginalURL(test.value)
			if test.wantErr {
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("ValidateOriginalURL() error = %v, want ErrValidation", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateOriginalURL() error = %v", err)
			}
		})
	}
}
