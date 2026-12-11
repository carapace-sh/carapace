package common

type Meta struct {
	Messages Messages      `json:"messages"`
	NoPrefix PrefixMatcher `json:"noprefix"`
	Nospace  SuffixMatcher `json:"nospace"` // TODO rename to NoSuffix (see #1368)
	// Removable marks the trailing character as structural (e.g. the `/` of a
	// directory or the `=` of an optarg), meaning shells with native support
	// may insert and remove it through their own mechanism instead of baking
	// it into the value. Implies Nospace for the matching values.
	Removable LiteralSuffixMatcher `json:"removable"`
	Usage     string               `json:"usage"`
	Queries   Queries              `json:"queries,omitempty"`
}

func (m *Meta) Merge(other Meta) {
	if other.Usage != "" {
		m.Usage = other.Usage
	}
	m.NoPrefix.Merge(other.NoPrefix)
	m.Nospace.Merge(other.Nospace)
	m.Removable.Merge(other.Removable)
	m.Messages.Merge(other.Messages)
	m.Queries.Merge(other.Queries)
}
