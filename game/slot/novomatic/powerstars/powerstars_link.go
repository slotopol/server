//go:build !prod || full || novomatic

package powerstars

import (
	_ "embed"

	"github.com/slotopol/server/game"
)

const aid = "novomatic/powerstars"

//go:embed powerstars_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "Novomatic", Name: "Power Stars", LNum: 10, Date: game.Year(2013)},
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPrpay |
			game.GPlsel |
			game.GPfgno |
			game.GPwild,
		SX: 5,
		SY: 3,
		SN: sn,
		LN: len(BetLines),
		BN: 0,
	},
	Update: func(ai *game.AlgInfo) {
		ai.RTP = game.MakeRtpList(ChanceMap)
		Reels.SetPadding(ai.SY)
	},
}

func init() {
	Info.SetupFactory(func(sel int) game.Gamble { return NewGame(sel) }, CalcStat)
	game.DataRouter[aid+"/reel"] = &Reels
	game.DataRouter[aid+"/chance"] = &ChanceMap
	game.LoadMap = append(game.LoadMap, data)
}
