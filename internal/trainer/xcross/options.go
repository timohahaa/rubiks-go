package xcross

const (
	defaultMinLen      = 3
	defaultMaxLen      = 8
	absoluteMaxLen     = 10
	defaultMaxSolCount = 10
)

// Option configures a Trainer.
type Option func(*Trainer)

// WithSlot pins the target F2L slot.
// When not set, a random slot is chosen on each GenerateScramble call.
func WithSlot(s Slot) Option {
	return func(t *Trainer) { t.slot = &s }
}

// WithRotation sets the cube orientation / cross color.
// Default: RotZ2 (white cross, green facing you).
func WithRotation(r Rotation) Option {
	return func(t *Trainer) { t.rotation = r }
}

// WithMinLength sets the minimum xcross solution length (inclusive).
// Default: 3. Must be >= 1.
func WithMinLength(n int) Option {
	return func(t *Trainer) { t.minLen = n }
}

// WithMaxLength sets the maximum xcross solution length (inclusive).
// Default: 8. Must be <= 10.
func WithMaxLength(n int) Option {
	return func(t *Trainer) { t.maxLen = n }
}

// WithMaxSolutions sets the maximum number of solutions returned by Solve.
// Default: 10. Must be >= 1.
func WithMaxSolutions(n int) Option {
	return func(t *Trainer) { t.maxSolutions = n }
}
