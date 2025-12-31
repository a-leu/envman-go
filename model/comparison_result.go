package model

// DiffEntry represents a key with different values in two EnvSets
type DiffEntry struct {
	Key    string
	Value1 string
	Value2 string
}

// ComparisonResult holds the result of comparing two EnvSets
type ComparisonResult struct {
	Different    []DiffEntry
	OnlyInFirst  []*EnvVar
	OnlyInSecond []*EnvVar
}

// IsIdentical returns true if both EnvSets are identical
func (c *ComparisonResult) IsIdentical() bool {
	return len(c.Different) == 0 && len(c.OnlyInFirst) == 0 && len(c.OnlyInSecond) == 0
}

// HasDifferences returns true if there are any differences
func (c *ComparisonResult) HasDifferences() bool {
	return !c.IsIdentical()
}
