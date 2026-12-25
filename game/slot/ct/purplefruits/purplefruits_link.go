//go:build !prod || full || ct

package purplefruits

import (
	_ "embed"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

//go:embed purplefruits_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "CT Interactive", Name: "Purple Fruits", LNum: 5, Date: game.Date(2014, 10, 1)},  // see: https://www.slotsmate.com/software/ct-interactive/purple-fruits
		{Prov: "CT Interactive", Name: "Crown and Orb", LNum: 10, Date: game.Date(2014, 10, 1)}, // see: https://www.livebet.com/casino/slots/ct-interactive/crown-and-orb
		{Prov: "CT Interactive", Name: "Eye of Might", LNum: 5, Date: game.Date(2026, 8, 16)},   // see: https://www.livebet2.com/casino/slots/ct-interactive/eye-of-might
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPlpay |
			game.GPlsel |
			game.GPfgno |
			game.GPscat,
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
	game.DataRouter["ctinteractive/purplefruits/rmap"] = &ReelsMap
	game.LoadMap = append(game.LoadMap, data)
}
