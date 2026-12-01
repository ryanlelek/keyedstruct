package importer

import "lib"

// Imported struct type used positionally.
var _ = lib.Config{"localhost", 8080} // want `unkeyed lib\.Config literal \(2 fields\)`

var _ = lib.Config{Host: "localhost", Port: 8080}
