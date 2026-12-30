//go:build !prod || full || agt

package extraspin2

import (
	_ "embed"

	"github.com/slotopol/server/game"
)

const aid = "agt/extraspinii"

//go:embed extraspin2_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "AGT", Name: "Extra Spin II", LNum: 40}, // see: https://agtsoftware.com/games/agt/extraspin2
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPlpay |
			game.GPlsel |
			game.GPfgseq |
			game.GPfgmult |
			game.GPscat |
			game.GPwild,
		SX: 5,
		SY: 4,
		SN: sn,
		LN: len(BetLines),
		BN: 0,
	},
	Update: func(ai *game.AlgInfo) {
		ai.RTP = game.MakeRtpList(ReelsMap)
		ReelsMap.SetPadding(ai.SY)
	},
}

func init() {
	Info.SetupFactory(func(sel int) game.Gamble { return NewGame(sel) }, CalcStat)
	game.DataRouter[aid+"/rmap"] = &ReelsMap
	game.LoadMap = append(game.LoadMap, data)
}
