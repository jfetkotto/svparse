package sema

// SpecSteps is how many members of specializations m has worked out so far.
func (m *Model) SpecSteps() int64 { return m.specSteps.Load() }
