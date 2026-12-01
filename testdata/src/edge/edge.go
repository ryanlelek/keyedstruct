package edge

// Inner is embedded in Outer; as a struct field its key is the bare type
// name, so the fix writes "Inner:" rather than a field name.
type Inner struct{ X int }

type Outer struct {
	Inner
	Y int
}

// Blank's first field is unnamed. A positional literal fills it, but _
// cannot be written as a key, so the literal is reported with no fix.
type Blank struct {
	_ int
	V int
}

// Pair and Box exercise struct literals in trickier syntactic slots.
type Pair struct{ A, B int }

type Box[T any] struct{ V, W T }

// The embedded field is keyed by its type name, and the nested Inner
// literal is keyed in the same fix pass.
var _ = Outer{Inner{1}, 2} // want `unkeyed edge\.Outer literal \(2 fields\)` `unkeyed edge\.Inner literal \(1 field\)`

// Reported, but -fix leaves it unchanged: the blank field has no key.
var _ = Blank{0, 7} // want `unkeyed edge\.Blank literal \(2 fields\)`

// A keyed outer literal must not suppress an unkeyed literal nested in one
// of its field values.
var _ = Outer{Inner: Inner{2}, Y: 3} // want `unkeyed edge\.Inner literal \(1 field\)`

// A struct literal used as a map key is reported; go vet's composites
// check misses this.
var _ = map[Pair]int{{4, 5}: 6} // want `unkeyed edge\.Pair literal \(2 fields\)`

// A generic instantiation is reported and keyed by the instantiated type's
// field names.
var _ = Box[int]{8, 9} // want `unkeyed edge\.Box\[int\] literal \(2 fields\)`
