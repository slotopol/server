//go:build !prod || full || ct

package fortunepyramid

import (
	_ "embed"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

//go:embed fortunepyramid_data.yaml
var data []byte

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "CT Interactive", Name: "Fortune Pyramid", LNum: 20, Date: game.Date(2019, 3, 20)},  // see: https://www.slotsmate.com/software/ct-interactive/fortune-pyramid
		{Prov: "CT Interactive", Name: "Fortune Fish", LNum: 25, Date: game.Date(2020, 11, 26)},    // see: https://www.slotsmate.com/software/ct-interactive/fortune-fish
		{Prov: "CT Interactive", Name: "Clover Gems", LNum: 25, Date: game.Date(2021, 8, 6)},       // see: https://www.livebet2.com/casino/slots/ct-interactive/clover-gems
		{Prov: "CT Interactive", Name: "Banana Party", LNum: 25, Date: game.Date(2016, 6, 17)},     // see: https://www.livebet2.com/casino/slots/ct-interactive/banana-party
		{Prov: "CT Interactive", Name: "The Great Sevens", LNum: 25, Date: game.Date(2023, 5, 12)}, // see: https://www.livebet2.com/casino/slots/ct-interactive/the-great-sevens
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPlpay |
			game.GPlsel |
			game.GPfgno |
			game.GPscat |
			game.GPwild,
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
	game.DataRouter["ctinteractive/fortunepyramid/rmap"] = &ReelsMap
	game.LoadMap = append(game.LoadMap, data)
}
