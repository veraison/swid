// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package swid

import (
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type codeType interface {
	String() string
	MarshalCBOR() ([]byte, error)
	UnmarshalCBOR([]byte) error
	MarshalJSON() ([]byte, error)
	UnmarshalJSON([]byte) error
	MarshalXMLAttr(xml.Name) (xml.Attr, error)
	UnmarshalXMLAttr(xml.Attr) error
}

func TestCodeTypes(t *testing.T) {
	tests := []struct {
		name  string
		new   func() codeType
		known string
	}{
		{"use", func() codeType { return &Use{} }, "required"},
		{"rel", func() codeType { return &Rel{} }, "requires"},
		{"ownership", func() codeType { return &Ownership{} }, "private"},
		{"version-scheme", func() codeType { return &VersionScheme{} }, "semver"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, s := range []string{tt.known, "custom"} {
				v := tt.new()
				require.NoError(t, v.UnmarshalJSON([]byte(`"`+s+`"`)))
				assert.Equal(t, s, v.String())

				j, err := v.MarshalJSON()
				require.NoError(t, err)
				assert.JSONEq(t, `"`+s+`"`, string(j))

				c, err := v.MarshalCBOR()
				require.NoError(t, err)
				fromCBOR := tt.new()
				require.NoError(t, fromCBOR.UnmarshalCBOR(c))
				assert.Equal(t, v, fromCBOR)

				x, err := v.MarshalXMLAttr(xml.Name{Local: tt.name})
				require.NoError(t, err)
				assert.Equal(t, s, x.Value)
				fromXML := tt.new()
				require.NoError(t, fromXML.UnmarshalXMLAttr(x))
				assert.Equal(t, v, fromXML)

				assert.Error(t, v.UnmarshalJSON([]byte(`true`)))
				assert.Equal(t, s, v.String(), "changed by failed JSON decode")
				assert.Error(t, v.UnmarshalCBOR([]byte{0xf5}))
				assert.Equal(t, s, v.String(), "changed by failed CBOR decode")
			}
		})
	}
}
