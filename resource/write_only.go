// SPDX-License-Identifier: MPL-2.0

package resource

import (
	"fmt"

	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
)

type attributeSettings struct {
	writeOnly     bool
	computability schema.ComputedOptionalRequired
	hasDefault    bool
}

func settings(flag *bool, mode schema.ComputedOptionalRequired, hasDefault bool) attributeSettings {
	return attributeSettings{flag != nil && *flag, mode, hasDefault}
}

func (a Attribute) settings() attributeSettings {
	switch {
	case a.Bool != nil:
		return settings(a.Bool.WriteOnly, a.Bool.ComputedOptionalRequired, a.Bool.Default != nil)
	case a.Dynamic != nil:
		return settings(a.Dynamic.WriteOnly, a.Dynamic.ComputedOptionalRequired, a.Dynamic.Default != nil)
	case a.Float64 != nil:
		return settings(a.Float64.WriteOnly, a.Float64.ComputedOptionalRequired, a.Float64.Default != nil)
	case a.Int64 != nil:
		return settings(a.Int64.WriteOnly, a.Int64.ComputedOptionalRequired, a.Int64.Default != nil)
	case a.List != nil:
		return settings(a.List.WriteOnly, a.List.ComputedOptionalRequired, a.List.Default != nil)
	case a.ListNested != nil:
		return settings(a.ListNested.WriteOnly, a.ListNested.ComputedOptionalRequired, a.ListNested.Default != nil)
	case a.Map != nil:
		return settings(a.Map.WriteOnly, a.Map.ComputedOptionalRequired, a.Map.Default != nil)
	case a.MapNested != nil:
		return settings(a.MapNested.WriteOnly, a.MapNested.ComputedOptionalRequired, a.MapNested.Default != nil)
	case a.Number != nil:
		return settings(a.Number.WriteOnly, a.Number.ComputedOptionalRequired, a.Number.Default != nil)
	case a.Object != nil:
		return settings(a.Object.WriteOnly, a.Object.ComputedOptionalRequired, a.Object.Default != nil)
	case a.SingleNested != nil:
		return settings(a.SingleNested.WriteOnly, a.SingleNested.ComputedOptionalRequired, a.SingleNested.Default != nil)
	case a.String != nil:
		return settings(a.String.WriteOnly, a.String.ComputedOptionalRequired, a.String.Default != nil)
	case a.Set != nil:
		return settings(nil, a.Set.ComputedOptionalRequired, a.Set.Default != nil)
	case a.SetNested != nil:
		return settings(nil, a.SetNested.ComputedOptionalRequired, a.SetNested.Default != nil)
	default:
		return attributeSettings{}
	}
}

// IsWriteOnly reports whether this attribute is available only in configuration.
func (a Attribute) IsWriteOnly() bool {
	return a.settings().writeOnly
}

// Computability returns the required, optional and computed classification.
func (a Attribute) Computability() schema.ComputedOptionalRequired {
	return a.settings().computability
}

// NestedAttributes returns the children of a nested attribute, or nil for other kinds.
func (a Attribute) NestedAttributes() *Attributes {
	switch {
	case a.ListNested != nil:
		return &a.ListNested.NestedObject.Attributes
	case a.MapNested != nil:
		return &a.MapNested.NestedObject.Attributes
	case a.SetNested != nil:
		return &a.SetNested.NestedObject.Attributes
	case a.SingleNested != nil:
		return &a.SingleNested.Attributes
	default:
		return nil
	}
}

// A set or computed ancestor forbids write-only attributes at any depth.
// A write-only parent requires every child to be write-only in turn.
type writeOnlyRules struct {
	insideSet      bool
	insideComputed bool
	required       bool
}

func (r writeOnlyRules) children(a Attribute, s attributeSettings) writeOnlyRules {
	return writeOnlyRules{
		insideSet:      r.insideSet || a.SetNested != nil,
		insideComputed: r.insideComputed || s.computability == schema.Computed || s.computability == schema.ComputedOptional,
		required:       s.writeOnly,
	}
}

func (r writeOnlyRules) validate(path string, s attributeSettings) error {
	if !s.writeOnly {
		if r.required {
			return fmt.Errorf("%s must be write-only because its parent is write-only", path)
		}
		return nil
	}
	switch {
	case r.insideSet:
		return fmt.Errorf("%s cannot be write-only inside a set", path)
	case r.insideComputed:
		return fmt.Errorf("%s cannot be write-only inside a computed attribute", path)
	case s.computability != schema.Optional && s.computability != schema.Required:
		return fmt.Errorf("%s is write-only and must be required or optional", path)
	case s.hasDefault:
		return fmt.Errorf("%s is write-only and cannot have a default", path)
	}
	return nil
}
