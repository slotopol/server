//go:build !prod || full || ct

package sugartown

import (
	_ "embed"

	"github.com/slotopol/server/game"
)

const aid = "ct/sugartown"

//go:embed sugartown_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "CT", Name: "Sugar Town", Date: game.Date(2024, 11, 30)},             // see: https://www.slotsmate.com/software/ct-interactive/sugar-town
		{Prov: "CT", Name: "Guardian of Asgard", Date: game.Date(2024, 6, 14)},      // see: https://www.slotsmate.com/software/ct-interactive/guardian-of-asgard
		{Prov: "CT", Name: "The New Queen of Fruits", Date: game.Date(2024, 5, 14)}, // see: https://www.slotsmate.com/software/ct-interactive/the-new-queen-of-fruits
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPcpay |
			game.GPcas |
			game.GPscat |
			game.GPwild,
		SX: 5,
		SY: 3,
		SN: sn,
		LN: 0,
		BN: 0,
	},
	Update: func(ai *game.AlgInfo) {
		ai.RTP = game.MakeRtpList(ReelsMap)
		ReelsMap.SetPadding(ai.SY)
	},
}

func init() {
	Info.SetupFactory(func(sel int) game.Gamble { return NewGame() }, CalcStat)
	game.DataRouter[aid+"/rmap"] = &ReelsMap
	game.LoadMap = append(game.LoadMap, data)
}
