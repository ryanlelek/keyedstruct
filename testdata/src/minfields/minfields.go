package minfields

type Single struct{ Only int }

type Pair struct{ A, B int }

// With -min-fields=2 the single-field literal is below threshold and is
// not reported.
var _ = Single{1}

var _ = Pair{1, 2} // want `unkeyed minfields\.Pair literal \(2 fields\)`
