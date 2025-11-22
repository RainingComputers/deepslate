package transpilers

type Node interface {
	Loc() (int, int, int)
}
