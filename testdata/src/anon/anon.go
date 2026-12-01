package anon

type T struct{ A, B int }

// Anonymous struct in a slice — go vet's composites check ignores these;
// this analyzer reports them.
var _ = []struct {
	Name string
	N    int
}{
	{"a", 1}, // want `unkeyed struct\{Name string; N int\} literal \(2 fields\)`
	{Name: "b", N: 2},
}

// Named struct as a map value.
var _ = map[string]T{
	"k": {3, 4}, // want `unkeyed anon\.T literal \(2 fields\)`
}

// Elided &T inside a slice of pointers: the element type is *T.
var _ = []*T{
	{5, 6}, // want `unkeyed anon\.T literal \(2 fields\)`
}

// Elided &T inside a map of pointers.
var _ = map[string]*T{
	"k": {7, 8}, // want `unkeyed anon\.T literal \(2 fields\)`
}

// Explicit address-of literal.
var _ = &T{9, 10} // want `unkeyed anon\.T literal \(2 fields\)`
