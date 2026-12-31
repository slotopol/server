package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	cfg "github.com/slotopol/server/config"
	"github.com/slotopol/server/core"
	"github.com/slotopol/server/game"
	"github.com/slotopol/server/util"
)

const scanShort = "Slots games reels scanning by brute force or by Monte Carlo"
const scanLong = `Calculate RTP (Return to Player) percentage for specified slot game reels by brute force method ("scan" or "bf" command) or by Monte Carlo method ("mc" command).`
const scanExmp = `Scan reels for "Slotopol" game for reels set nearest to 100%%:
  %[1]s scan --game=megajack/slotopol -rtp=100
Scan reels for "Dolphins Pearl" game for reels sets nearest to 92%% with 10 selected lines:
  %[1]s bf -g="Novomatic / Dolphins Pearl" -r=92 -l=10
Scan reels with using Monte Carlo method for "Sizzling Hot" game for reels sets nearest to 95.5%% with 5 selected lines and expected precision 0.1%%:
  %[1]s mc -g="Novomatic / Sizzling Hot" -r=95.5 -l=5 --prec=0.1
Use precalculated data if it possible:
  %[1]s -f=appdata/snap/** bf -g=ct/hypercuber -r=95 --cache`

func SetupParSheet(pf *pflag.FlagSet, sp *game.ScanPar, gi *game.GameInfo) (err error) {
	var ok bool

	var tn int
	if tn, err = pf.GetInt("mt"); err != nil {
		return
	}
	if tn < 1 {
		tn = runtime.GOMAXPROCS(0)
	}
	sp.TN = tn

	if sp.Seed, err = pf.GetUint64("seed"); err != nil {
		return
	}

	if sp.MRTP, err = pf.GetFloat64("rtp"); err != nil {
		return
	}

	if gi.LNum > 0 {
		var sel int
		if sel, err = pf.GetInt("sel"); err != nil {
			return
		}
		if sel == 0 {
			sel = gi.LNum
		} else if sel > gi.LNum {
			return fmt.Errorf("number of selected bet lines is greater than maximum number %d in game %s", gi.LNum, gi.ID())
		}
		if sel != gi.LNum && (gi.GP&game.GPcas != 0) {
			return fmt.Errorf("can not change number of selected lines %d on cascade slot %s", gi.LNum, gi.ID())
		}
		sp.Sel = sel
	}

	var c float64
	if c, err = pf.GetFloat64("conf"); err != nil {
		return
	}
	sp.Conf = c / 100

	var t uint64
	if t, err = pf.GetUint64("total"); err != nil {
		return
	}
	sp.Total = t * 1e6

	var p float64
	if p, err = pf.GetFloat64("prec"); err != nil {
		return
	}
	sp.Prec = p / 100

	var cache bool
	if cache, err = pf.GetBool("cache"); err != nil {
		return
	}
	sp.Cache = cache

	var pfm = map[string]uint{
		"main":   game.PF_main,
		"jack":   game.PF_jack,
		"dx":     game.PF_dx,
		"vi":     game.PF_vi,
		"skew":   game.PF_skew,
		"ci":     game.PF_ci,
		"cf":     game.PF_cicf,
		"spread": game.PF_spread,
		"cm":     game.PF_cm,
		"bucket": game.PF_bucket,
		"sym":    game.PF_sym,
		"cas":    game.PF_cas,
		"buy":    game.PF_buy,
		"raw":    game.PF_raw,
		"full":   0xffff &^ game.PF_raw,
	}
	for sf, uf := range pfm {
		if ok, err = pf.GetBool(sf); err != nil {
			return
		}
		if ok {
			sp.PF |= uf
		}
	}
	return
}

// scanCmd represents the `scan` command
var scanCmd = &cobra.Command{
	Use:     "scan",
	Aliases: []string{"bf", "mc", "bruteforce", "montecarlo"},
	Short:   scanShort,
	Long:    scanLong,
	Example: fmt.Sprintf(scanExmp, cfg.AppName),
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		var exitctx = core.Startup()
		var pf = cmd.Flags()

		// Load yaml-files
		var noembed bool
		if noembed, err = pf.GetBool("noembed"); err != nil {
			cfg.Fatalf(err.Error())
			return
		}
		if !noembed {
			if _, err = core.LoadInternalYaml(exitctx); err != nil {
				cfg.Fatalf("can not load internal yaml files: %s", err.Error())
				return
			}
		}
		if err = core.LoadExternalYaml(exitctx); err != nil {
			cfg.Fatalf("can not load external yaml files: %s", err.Error())
			return
		}
		core.UpdateAlgList()

		var alias string
		if alias, err = pf.GetString("game"); err != nil {
			cfg.Fatalf(err.Error())
			return
		}
		var aid = util.ToID(alias)
		var ai *game.AlgInfo
		var ok bool
		if ai, ok = game.AlgMap[aid]; !ok {
			cfg.Fatalf("game name \"%s\" does not recognized", alias)
			return
		}
		if len(ai.RTP) == 0 {
			cfg.Fatalf("RTP list does not complete for \"%s\"", alias)
			return
		}
		var gi = ai.GetGameInfo(aid)

		var scan game.Scanner
		if scan, ok = game.ScanFactory[aid]; !ok {
			cfg.Fatalf("game name \"%s\" does not recognized", alias)
			return
		}
		if scan == nil {
			fmt.Println()
			fmt.Printf("*** scanner for '%s' game does not provided ***\n", aid)
		}

		var sp game.ScanPar

		switch cmd.CalledAs() {
		case "scan", "bf", "bruteforce":
			sp.Method = game.CMbruteforce
		case "mc", "montecarlo":
			sp.Method = game.CMmontecarlo
		}

		if err = SetupParSheet(pf, &sp, &gi); err != nil {
			cfg.Fatalf(err.Error())
			return
		}

		scan(exitctx, &sp)
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)

	var f = scanCmd.Flags()
	f.Bool("noembed", false, "do not load embedded yaml files, useful for development")
	f.StringP("game", "g", "", "identifier of game to scan")
	// ParSheet
	f.Int("mt", 0, "multithreaded scanning threads number")
	f.Uint64("seed", 123456789, "initial seed for Xoshiro256++ random numners generator")
	f.Float64P("rtp", "r", cfg.DefMRTP, "master RTP of game")
	f.IntP("sel", "l", 0, "number of selected bet lines, 0 for all")
	f.Float64("conf", 95, "confidence probability, in percents")
	f.Uint64P("total", "n", 10, "Monte Carlo method iterations number, in millions")
	f.Float64P("prec", "p", 0, "precision of result for Monte Carlo method, in percents")
	f.Bool("cache", false, "use precalculated raw snaps")
	// print flags
	f.Bool("main", true, "print RTP, sigma and other main information")
	f.Bool("jack", false, "print info about progressive jackpots")
	f.Bool("dx", false, "print dispersion contribution by components")
	f.Bool("vi", true, "print volatility index")
	f.Bool("skew", false, "print skewness and kurtosis")
	f.Bool("ci", false, "print bankroll and convergence index")
	f.Bool("cf", false, "print skew-adjusted bankroll and convergence")
	f.Bool("spread", false, "print RTP spread")
	f.Bool("cm", false, "print cascade metrics")
	f.Bool("bucket", false, "print payout distribution buckets")
	f.Bool("sym", false, "print symbols contribution to payouts")
	f.Bool("cas", false, "print cascades contribution to payouts")
	f.Bool("buy", false, "print \"feature buy\" calculation")
	f.Bool("raw", false, "simulator raw data")
	f.Bool("full", false, "print full parsheet (switch on all print-flags except raw data)")

	f.SortFlags = false

	scanCmd.MarkFlagRequired("game")
}
