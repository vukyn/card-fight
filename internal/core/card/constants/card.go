package constants

const (
	MAX_ATK = 99
	MAX_DEF = 99
)

type Stance uint8

const (
	StanceAttack  Stance = 1
	StanceDefense Stance = 2
)

var StanceNames = map[Stance]string{
	StanceAttack:  "Attack",
	StanceDefense: "Defense",
}
