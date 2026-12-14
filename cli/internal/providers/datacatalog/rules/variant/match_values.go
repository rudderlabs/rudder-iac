package variant

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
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

// CheckMatchValues reports match values that break the discriminator's own
// rules, so no valid event would ever reach their case.
func CheckMatchValues(variants []MatchedVariant, basePath string, graph *resources.Graph) []rules.ValidationResult {
	var results []rules.ValidationResult
	for i, v := range variants {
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

// CheckOptionalDiscriminators reports discriminators the parent lists without
// requiring them. That is allowed, but the variant checks nothing without one.
func CheckOptionalDiscriminators(variants []MatchedVariant, optionalRefs []string, basePath string) []rules.ValidationResult {
	var results []rules.ValidationResult
	for i, v := range variants {
		if !slices.Contains(optionalRefs, v.Discriminator) {
			continue
		}
		results = append(results, rules.ValidationResult{
			Reference: fmt.Sprintf("%s/variants/%d/discriminator", basePath, i),
			Message:   "discriminator property is not marked required: true, so no case or default applies when it is missing",
		})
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
	normalized := make(map[string]any, len(config))
	for key, value := range config {
		normalized[strings.ToLower(strings.ReplaceAll(key, "_", ""))] = value
	}
	return normalized
}

func brokenRule(value any, config map[string]any) string {
	text := fmt.Sprint(value)
	if enum, ok := config["enum"].([]any); ok {
		if !slices.ContainsFunc(enum, func(allowed any) bool { return fmt.Sprint(allowed) == text }) {
			return fmt.Sprintf("is not one of the enum values %v", enum)
		}
	}

	if s, ok := value.(string); ok {
		return brokenStringRule(s, config)
	}
	if n, ok := number(value); ok {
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
	if limit, ok := number(config["minlength"]); ok && length < limit {
		return fmt.Sprintf("is shorter than %s characters", format(limit))
	}
	if limit, ok := number(config["maxlength"]); ok && length > limit {
		return fmt.Sprintf("is longer than %s characters", format(limit))
	}
	return ""
}

func brokenNumberRule(value float64, config map[string]any) string {
	if limit, ok := number(config["minimum"]); ok && value < limit {
		return "is less than " + format(limit)
	}
	if limit, ok := number(config["maximum"]); ok && value > limit {
		return "is more than " + format(limit)
	}
	if limit, ok := number(config["exclusiveminimum"]); ok && value <= limit {
		return "must be more than " + format(limit)
	}
	if limit, ok := number(config["exclusivemaximum"]); ok && value >= limit {
		return "must be less than " + format(limit)
	}
	if step, ok := number(config["multipleof"]); ok && step != 0 && math.Mod(value, step) != 0 {
		return "is not a multiple of " + format(step)
	}
	return ""
}

func number(value any) (float64, bool) {
	switch n := value.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}

func format(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}
