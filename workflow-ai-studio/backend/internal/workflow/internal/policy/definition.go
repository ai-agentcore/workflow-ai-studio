// Package policy bounds definition parsing. Node semantics belong to FnF.
package policy

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"strings"
)

const MaxDefinitionBytes = 10 << 20

// ValidateDefinition checks only document format and parsing limits. Strategies,
// credential references and annotations pass unchanged to FnF; accepting them
// does not make this library resolve or invoke those services.
func ValidateDefinition(definition string) error {
	if len(definition) == 0 || len(definition) > MaxDefinitionBytes {
		return fmt.Errorf("definition must contain 1..%d bytes", MaxDefinitionBytes)
	}
	dec := yaml.NewDecoder(strings.NewReader(definition))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return fmt.Errorf("invalid definition: %w", err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("definition must contain exactly one YAML document")
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return fmt.Errorf("definition must be an object")
	}
	// Reject cyclic/deep aliases before decoding. Decode also checks duplicate
	// mapping keys and merge syntax; the original definition is not rewritten.
	budget := 100000
	if err := checkNodes(&doc, map[*yaml.Node]bool{}, 0, &budget); err != nil {
		return err
	}
	var root map[string]interface{}
	if err := doc.Decode(&root); err != nil {
		return fmt.Errorf("invalid definition: %w", err)
	}
	return nil
}
func checkNodes(n *yaml.Node, active map[*yaml.Node]bool, depth int, budget *int) error {
	*budget--
	if depth > 128 || *budget < 0 {
		return fmt.Errorf("definition nesting or size limit exceeded")
	}
	if active[n] {
		return fmt.Errorf("cyclic YAML aliases are not supported")
	}
	active[n] = true
	defer delete(active, n)
	if n.Alias != nil {
		if err := checkNodes(n.Alias, active, depth+1, budget); err != nil {
			return err
		}
	}
	for _, c := range n.Content {
		if err := checkNodes(c, active, depth+1, budget); err != nil {
			return err
		}
	}
	return nil
}
