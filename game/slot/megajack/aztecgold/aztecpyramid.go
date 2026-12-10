package aztecgold

import (
	"github.com/slotopol/server/game/slot"
)

// calculation see at generator/prov/megajack/aztecpyramid.lua
const (
	Proom = 0.24465310677843 // probability to enter into room by 'k' tries
	Eroom = 111.95           // expectation of the room-part of bonus
	Droom = 8635.0675        // variance of the room-part of bonus
	Epyr  = 38.496957851221  // total bonus expectation
	Dpyr  = 3878.9412933601  // total bonus variance
	k     = 3                // number of attempts
)

var MgPyramid = slot.MiniGame{
	ID:   mjap,
	E:    Epyr,
	D:    Dpyr,
	Line: false,
	Name: "pyramid",
}

// aztec pyramids multipliers
var apm = [6]int{
	10, // wooden pyramid
	12, // stone pyramid
	15, // bronze pyramid
	20, // silver pyramid
	25, // golden pyramid
	30, // diamond pyramid
}

// aztec pyramids probability
var app [6]float64

func init() {
	var s1, s2 float64
	for _, m := range apm {
		s1 += float64(m)
	}
	for _, m := range apm {
		s2 += s1 / float64(m)
	}
	for i, m := range apm {
		app[i] = s1 / float64(m) / s2
	}
}

var Paytable = [...]int{
	10,  //  1 (1 green diamond)
	12,  //  2 (2 green diamonds)
	15,  //  3 (3 green diamonds)
	20,  //  4 (4 green diamonds)
	12,  //  5 (1 blue diamond)
	15,  //  6 (2 blue diamonds)
	20,  //  7 (3 blue diamonds)
	25,  //  8 (4 blue diamonds)
	15,  //  9 (1 red diamond)
	20,  // 10 (2 red diamonds)
	25,  // 11 (3 red diamonds)
	30,  // 12 (4 red diamonds)
	0,   // 13 (snake)
	0,   // 14 (wild that put all winnings on the line)
	0,   // 15 (wildcard rescuing the snake, but not giving win)
	50,  // 16 (queen)
	100, // 17 (king)
	250, // 18 (dragon)
}

var Room = [5][]slot.Sym{
	{ // line1
		14, 1, 2, 3, 4,
		1, 1, 2, 3, 4,
		1, 2, 2, 3, 4,
		1, 2, 3, 3, 4,
	},
	{ // line2
		14, 5, 6, 7, 8,
		5, 5, 6, 7, 8,
		5, 6, 6, 7, 8,
		5, 6, 7, 7, 8,
	},
	{ // line3
		14, 9, 10, 11, 12,
		9, 9, 10, 11, 12,
		9, 10, 10, 11, 12,
		9, 10, 11, 11, 12,
	},
	{ // line4
		15, 13, 16, 13, 16, 13, 17, 13,
	},
	{ // line5
		18, 13, 13, 13, 13,
	},
}

type Cell struct {
	Mult int      `json:"mult" yaml:"mult" xml:"mult,attr"`
	Sym  slot.Sym `json:"sym" yaml:"sym" xml:"sym,attr"`
}

type Row struct {
	Sel  Cell    `json:"sel" yaml:"sel" xml:"sel"`
	Next [4]Cell `json:"next" yaml:"next" xml:"next>cell"`
}

type Pyramid struct {
	Mult int  `json:"mult" yaml:"mult" xml:"mult,attr"`
	Type byte `json:"type" yaml:"type" xml:"type,attr"`
}

type Bonus struct {
	Strike [k]Pyramid `json:"strike" yaml:"strike" xml:"strike"`
	Room   [5]Row     `json:"room" yaml:"room" xml:"room>row"`
}

func getpyramid(p float64) byte {
	var s float64
	for i, f := range app {
		s += f
		if p <= s {
			return byte(i + 1)
		}
	}
	return 6
}

func AztecPyramidSpawn(rng *slot.Rand, bet float64) (any, float64) {
	var res Bonus
	var cash int
	var enter bool
	for i := range k {
		var pyr = getpyramid(rng.Float64())
		cash = apm[pyr-1]
		res.Strike[i].Type = pyr
		res.Strike[i].Mult = cash
		if pyr == 6 {
			enter = true
			break
		}
	}
	if !enter {
		return res, bet * float64(cash)
	}

	for ri := range res.Room {
		var reel = Room[ri]
		var row = &res.Room[ri]
		var sel = rng.N(len(reel))
		row.Sel.Sym = reel[sel]
		row.Sel.Mult = Paytable[row.Sel.Sym-1]
		for i := range 4 {
			var sym = reel[(sel+i+1)%len(reel)]
			row.Next[i].Sym = sym
			row.Next[i].Mult = Paytable[sym-1]
		}
		rng.Shuffle(4, func(i int, j int) {
			row.Next[i], row.Next[j] = row.Next[j], row.Next[i]
		})
		if row.Sel.Sym == 13 {
			break
		} else if row.Sel.Sym == 14 {
			for i := range 4 {
				row.Sel.Mult += row.Next[i].Mult
			}
		}
		cash += row.Sel.Mult
	}
	return res, bet * float64(cash)
}
