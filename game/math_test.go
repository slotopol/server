package game_test

import (
	"math"
	"testing"

	"github.com/slotopol/server/game"
)

type zval struct {
	Pconf, z2, z1 float64
}

var zt = []zval{
	{0.90, 1.6449, 1.2816},
	{0.95, 1.9600, 1.6449},
	{0.99, 2.5758, 2.3263},
	{0.999, 3.2905, 3.0902},
}

func TestZ(t *testing.T) {
	for _, zv := range zt {
		var z1 = game.Zone(zv.Pconf)
		var z2 = game.Ztwo(zv.Pconf)
		if math.Abs(z1-zv.z1) > 0.0001 {
			t.Errorf("for confidence level %g expected z1 = %g, got z1 = %g", zv.Pconf, zv.z1, z1)
		}
		if math.Abs(z2-zv.z2) > 0.0001 {
			t.Errorf("for confidence level %g expected z2 = %g, got z2 = %g", zv.Pconf, zv.z2, z2)
		}
	}
}
