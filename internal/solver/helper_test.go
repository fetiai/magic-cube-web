package solver

// testRNG returns a source with a fixed seed, so tests that involve
// randomness are reproducible. Tests that specifically exercise seeding use
// NewRNG directly with the seeds they care about.
func testRNG() *RNG { return NewRNG(1) }
