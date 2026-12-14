package variant

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	catalogconfig "github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/rules/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// MatchedVariant is the part of a variant, of either spec version, that match
// value checks need.
type MatchedVariant struct {
	Discriminator string
	// Matches holds the match values of each case, in spec order.
	Matches [][]any
}

// FromV0 normalises V0 variants for CheckDiscriminators.
func FromV0(variants localcatalog.Variants) []MatchedVariant {
	matched := make([]MatchedVariant, 0, len(variants))
	for _, v := range variants {
		m := MatchedVariant{Discriminator: v.Discriminator}
		for _, c := range v.Cases {
			m.Matches = append(m.Matches, c.Match)
		}
		matched = append(matched, m)
	}
	return matched
}

// FromV1 normalises V1 variants for CheckDiscriminators.
func FromV1(variants localcatalog.VariantsV1) []MatchedVariant {
	matched := make([]MatchedVariant, 0, len(variants))
	for _, v := range variants {
		m := MatchedVariant{Discriminator: v.Discriminator}
		for _, c := range v.Cases {
			m.Matches = append(m.Matches, c.Match)
		}
		matched = append(matched, m)
	}
	return matched
}

// CheckDiscriminators reports, per variant, a discriminator the parent lists
// without requiring it, and match values that break the discriminator's own
// rules, so no valid event would ever reach their case.
func CheckDiscriminators(variants []MatchedVariant, optionalRefs []string, basePath string, graph *resources.Graph) []rules.ValidationResult {
	var results []rules.ValidationResult
	for i, v := range variants {
		if slices.Contains(optionalRefs, v.Discriminator) {
			results = append(results, rules.ValidationResult{
				Reference: fmt.Sprintf("%s/variants/%d/discriminator", basePath, i),
				Message:   "discriminator property is not marked required: true, so no case or default applies when it is missing (typer-generated types still require it)",
			})
		}

		config := discriminatorConfig(v.Discriminator, graph)
		for c, values := range v.Matches {
			for m, value := range values {
				broken := brokenRule(value, config)
				if broken == "" {
					continue
				}
				results = append(results, rules.ValidationResult{
					Reference: fmt.Sprintf("%s/variants/%d/cases/%d/match/%d", basePath, i, c, m),
					Message:   fmt.Sprintf("match value '%v' %s, so no valid event matches it", value, broken),
				})
			}
		}
	}
	return results
}

// discriminatorConfig returns the rules of the discriminator property, or of its
// custom type. Unresolved references are reported by the error rules.
func discriminatorConfig(ref string, graph *resources.Graph) map[string]any {
	resourceType, localID, err := funcs.ParseURNRef(ref)
	if err != nil {
		return nil
	}
	resource, ok := graph.GetResource(resources.URN(localID, resourceType))
	if !ok {
		return nil
	}
	if customType, isRef := resource.Data()["type"].(resources.PropertyRef); isRef {
		if resource, ok = graph.GetResource(customType.URN); !ok {
			return nil
		}
	}
	config, _ := resource.Data()["config"].(map[string]any)

	// Specs spell the keys as min_length or minLength.
	return localcatalog.ConvertConfigKeysToSnakeCase(config)
}

func brokenRule(value any, config map[string]any) string {
	if enum, ok := config["enum"].([]any); ok {
		if !slices.ContainsFunc(enum, func(allowed any) bool { return sameJSONValue(allowed, value) }) {
			return fmt.Sprintf("is not one of the enum values %v", enum)
		}
	}

	if s, ok := value.(string); ok {
		return brokenStringRule(s, config)
	}
	if n, ok := catalogconfig.ToNumber(value); ok {
		return brokenNumberRule(n, config)
	}
	return ""
}

func brokenStringRule(value string, config map[string]any) string {
	if pattern, ok := config["pattern"].(string); ok {
		// Patterns that RE2 cannot compile are left to the API.
		if re, err := regexp.Compile(pattern); err == nil && !re.MatchString(value) {
			return fmt.Sprintf("does not match the pattern %s", pattern)
		}
	}
	length := float64(utf8.RuneCountInString(value))
	if limit, ok := catalogconfig.ToNumber(config["min_length"]); ok && length < limit {
		return fmt.Sprintf("is shorter than %s characters", format(limit))
	}
	if limit, ok := catalogconfig.ToNumber(config["max_length"]); ok && length > limit {
		return fmt.Sprintf("is longer than %s characters", format(limit))
	}
	return ""
}

func brokenNumberRule(value float64, config map[string]any) string {
	if limit, ok := catalogconfig.ToNumber(config["minimum"]); ok && value < limit {
		return "is less than " + format(limit)
	}
	if limit, ok := catalogconfig.ToNumber(config["maximum"]); ok && value > limit {
		return "is more than " + format(limit)
	}
	if limit, ok := catalogconfig.ToNumber(config["exclusive_minimum"]); ok && value <= limit {
		return "must be more than " + format(limit)
	}
	if limit, ok := catalogconfig.ToNumber(config["exclusive_maximum"]); ok && value >= limit {
		return "must be less than " + format(limit)
	}
	if step, ok := catalogconfig.ToNumber(config["multiple_of"]); ok && step != 0 && !isMultiple(value, step) {
		return "is not a multiple of " + format(step)
	}
	return ""
}

// sameJSONValue compares by JSON type, so 1 is not "1", while the numeric Go
// types a YAML or JSON decoder produces for one number compare equal.
func sameJSONValue(a, b any) bool {
	var (
		x, aIsNumber = catalogconfig.ToNumber(a)
		y, bIsNumber = catalogconfig.ToNumber(b)
	)
	if aIsNumber || bIsNumber {
		return aIsNumber && bIsNumber && x == y
	}
	return a == b
}

// isMultiple allows for binary rounding: 1 is a multiple of 0.1.
func isMultiple(value, step float64) bool {
	quotient := value / step
	return math.Abs(quotient-math.Round(quotient)) < 1e-9
}

func format(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}
