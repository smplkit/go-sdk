// SPDX-License-Identifier: MIT

package smplkit

// chainEntry holds a single config node's data for inheritance resolution.
type chainEntry struct {
	ID           string
	Values       map[string]interface{}
	Environments map[string]map[string]interface{}
}

// deepMerge recursively merges override onto base.
// Both-dict keys are merged recursively; other types use the override value.
func deepMerge(base, override map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{}, len(base)+len(override))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range override {
		if existing, ok := result[k]; ok {
			if existingMap, ok1 := existing.(map[string]interface{}); ok1 {
				if overrideMap, ok2 := v.(map[string]interface{}); ok2 {
					result[k] = deepMerge(existingMap, overrideMap)
					continue
				}
			}
		}
		result[k] = v
	}
	return result
}

// resolveChain computes the final resolved values from an inheritance chain,
// with child configs taking precedence over parent configs.
func resolveChain(chain []chainEntry, environment string) map[string]interface{} {
	result := make(map[string]interface{})
	for i := len(chain) - 1; i >= 0; i-- {
		entry := chain[i]

		// Start with base values for this node.
		nodeVals := make(map[string]interface{}, len(entry.Values))
		for k, v := range entry.Values {
			nodeVals[k] = v
		}

		// Overlay environment-specific values if present. The wire and
		// in-memory shapes are flat per ADR-024 §2.4, so envEntry is
		// the override map directly — no "values" indirection.
		if environment != "" {
			if envEntry, ok := entry.Environments[environment]; ok {
				nodeVals = deepMerge(nodeVals, envEntry)
			}
		}

		// Merge this node's resolved values onto the accumulated result.
		result = deepMerge(result, nodeVals)
	}
	return result
}
