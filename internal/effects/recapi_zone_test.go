package effects

// The zone calls of engine.EffectAPI (EFX-062): recAPI answers as a call outside any zone hook.

func (a *recAPI) Zone() int                           { return -1 }
func (a *recAPI) ZoneCounter(string) int              { return 0 }
func (a *recAPI) AddZoneCounter(string) error         { return nil }
func (a *recAPI) UseZoneCounter(string) bool          { return false }
func (a *recAPI) SetZoneCounter(string, int) error    { return nil }
func (a *recAPI) AddSpellCounter(string, string) bool { return false }
func (a *recAPI) SpellCounter(string, string) int     { return 0 }
func (a *recAPI) Retire() error                       { return nil }
