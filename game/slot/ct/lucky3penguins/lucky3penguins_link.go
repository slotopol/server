//go:build !prod || full || ct

package lucky3penguins

import (
	_ "embed"

	"github.com/slotopol/server/game"
)

const aid = "ctinteractive/penguinparty"

var Info = game.AlgInfo{
	Aliases: []game.GameAlias{
		{Prov: "CT Interactive", Name: "Lucky 3 Penguins", LNum: 20, Date: game.Date(2015, 7, 15)}, // see: https://www.slotsmate.com/software/ct-interactive/lucky-3-penguins
	},
	AlgDescr: game.AlgDescr{
		GT: game.GTslot,
		GP: game.GPlpay |
			game.GPfgseq |
			game.GPrwild,
		SX: 5,
		SY: 3,
		SN: sn,
		LN: len(BetLines),
		BN: 0,
	},
	Update: func(ai *game.AlgInfo) { ai.RTP = game.MakeRtpList(*ReelsMap) },
}

func init() {
	Info.SetupFactory(func(sel int) game.Gamble { return NewGame(sel) }, CalcStat)
}
