//go:build !prod || full || ct

package hellscherries

import (
	_ "embed"

	"github.com/slotopol/server/game"
)

const aid = "ctinteractive/hellscherries"

//go:embed hellscherries_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "CT Interactive", Name: "Hell's Cherries", LNum: 5, Date: game.Date(2025, 10, 1)}, // see: https://www.slotsmate.com/software/ct-interactive/hells-cherries
		{Prov: "CT Interactive", Name: "Hell's Sevens", LNum: 5, Date: game.Date(2020, 10, 19)},  // see: https://www.slotsmate.com/software/ct-interactive/hells-sevens
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPfgno |
			game.GPwild,
		SX: 3,
		SY: 3,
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
