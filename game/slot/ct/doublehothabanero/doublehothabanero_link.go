//go:build !prod || full || ct

package doublehothabanero

import (
	_ "embed"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

//go:embed doublehothabanero_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "CT Interactive", Name: "Double Hot Habanero", LNum: 5, Date: game.Date(2019, 3, 11)}, // see: https://www.slotsmate.com/software/ct-interactive/double-hot-habanero
		{Prov: "CT Interactive", Name: "Jelly Sevens", LNum: 5, Date: game.Date(2026, 10, 7)},        // see: https://www.livebet.com/casino/slots/ct-interactive/jelly-sevens
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPlpay |
			game.GPfgno |
			game.GPscat |
			game.GPwild |
			game.GPwmult,
		SX: 5,
		SY: 3,
		SN: sn,
		LN: len(BetLines),
		BN: 0,
	},
	Update: func(ai *game.AlgInfo) {
		ai.RTP = game.MakeRtpList(ReelsMap)
		slot.MapSetPadding(ReelsMap, ai.SY)
	},
}

func init() {
	Info.SetupFactory(func(sel int) game.Gamble { return NewGame(sel) }, CalcStat)
	game.DataRouter["ctinteractive/doublehothabanero/rmap"] = &ReelsMap
	game.LoadMap = append(game.LoadMap, data)
}
