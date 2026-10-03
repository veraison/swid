// Copyright 2020-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package swid

import (
	"encoding/xml"
	"fmt"
)

// VersionScheme models the version-scheme type.
type VersionScheme struct {
	val interface{}
}

/*
  $version-scheme /= multipartnumeric
  $version-scheme /= multipartnumeric-suffix
  $version-scheme /= alphanumeric
  $version-scheme /= decimal
  $version-scheme /= semver
  $version-scheme /= int / text
  multipartnumeric = 1
  multipartnumeric-suffix = 2
  alphanumeric = 3
  decimal = 4
  semver = 16384
*/

// VersionScheme constants
const (
	VersionSchemeMultipartNumeric = int64(iota + 1)
	VersionSchemeMultipartNumericSuffix
	VersionSchemeAlphaNumeric
	VersionSchemeDecimal
	VersionSchemeBinary
	VersionSchemeSemVer  = 16384
	VersionSchemeUnknown = ^int64(0)
)

var (
	versionSchemeToString = map[int64]string{
		VersionSchemeMultipartNumeric:       "multipartnumeric",
		VersionSchemeMultipartNumericSuffix: "multipartnumeric+suffix",
		VersionSchemeAlphaNumeric:           "alphanumeric",
		VersionSchemeDecimal:                "decimal",
		VersionSchemeBinary:                 "binary",
		VersionSchemeSemVer:                 "semver",
	}

	stringToVersionScheme = map[string]int64{
		"multipartnumeric":        VersionSchemeMultipartNumeric,
		"multipartnumeric+suffix": VersionSchemeMultipartNumericSuffix,
		"alphanumeric":            VersionSchemeAlphaNumeric,
		"decimal":                 VersionSchemeDecimal,
		"binary":                  VersionSchemeBinary,
		"semver":                  VersionSchemeSemVer,
	}
)

// String returns the value of the VersionScheme receiver as a string
func (vs VersionScheme) String() string {
	return codeStringer(vs.val, versionSchemeToString, "version-scheme")
}

// Check returns nil if the VersionScheme receiver is of type string or code-point
// (i.e., int)
func (vs VersionScheme) Check() error {
	return isStringOrCode(vs.val, "version-scheme")
}

// MarshalCBOR encodes the VersionScheme receiver as code-point if possible,
// otherwise as string
func (vs VersionScheme) MarshalCBOR() ([]byte, error) {
	return codeToCBOR(vs.val, stringToVersionScheme)
}

// UnmarshalCBOR decodes the supplied data into a VersionScheme code-point if
// possible, otherwise as string
func (vs *VersionScheme) UnmarshalCBOR(data []byte) error {
	v, err := cborToCode(data, stringToVersionScheme)
	if err != nil {
		return err
	}

	vs.val = v

	return nil
}

// MarshalJSON encodes the VersionScheme receiver as string
func (vs VersionScheme) MarshalJSON() ([]byte, error) {
	return codeToJSON(vs.val, versionSchemeToString)
}

// UnmarshalJSON decodes the supplied data into an VersionScheme code-point if
// possible, otherwise as string
func (vs *VersionScheme) UnmarshalJSON(data []byte) error {
	v, err := jsonToCode(data, stringToVersionScheme)
	if err != nil {
		return err
	}

	vs.val = v

	return nil
}

// MarshalXMLAttr encodes the VersionScheme receiver as XML attribute
func (vs VersionScheme) MarshalXMLAttr(name xml.Name) (xml.Attr, error) {
	return codeToXMLAttr(name, vs.val, versionSchemeToString)
}

// UnmarshalXMLAttr decodes the supplied XML attribute into a VersionScheme
// code-point if possible, otherwise as string
func (vs *VersionScheme) UnmarshalXMLAttr(attr xml.Attr) error {
	v, err := xmlAttrToCode(attr, stringToVersionScheme)
	if err != nil {
		return err
	}

	vs.val = v

	return nil
}

// SetCode sets the version scheme code if it is a known value
func (vs *VersionScheme) SetCode(v int64) error {
	if _, ok := versionSchemeToString[v]; ok {
		vs.val = v
		return nil
	}

	return fmt.Errorf("unknown version scheme %d", v)
}
