
# Slots server

[![GitHub release][1]][2]
[![Hits-of-Code][3]][4]

[1]: https://img.shields.io/github/v/release/slotopol/server.svg
[2]: https://github.com/slotopol/server/releases/latest
[3]: https://hitsofcode.com/github/slotopol/server?branch=main
[4]: https://hitsofcode.com/github/slotopol/server/view?branch=main

![slotopol-server](docs/logo.webp)

Slots games server. Releases functionality a wide variety of games from different providers like Novomatic, NetEnt, and CT Interactive. Has built-in reels scanner and the sets of reels on different RTP for each game.

Server provides HTTP-based API for popular slots and have well-optimized performance for thousands requests per second. Can be deployed on dedicated server or as portable application for Linux or Windows.

```text
total: 359 games, 182 algorithms, 11 providers
AGT: 65 games
Aristocrat: 6 games
BetSoft: 3 games
CT Interactive: 155 games
IGT: 5 games
Megajack: 4 games
NetEnt: 22 games
Novomatic: 86 games
Play'n GO: 3 games
Playtech: 8 games
Slotopol: 2 games
```

*Last added games*:

* '[Nectar of Power](https://www.livebet2.com/casino/slots/ct-interactive/nectar-of-power)' CT Interactive 5x3 cascade videoslot
* '[Eye of Might](https://www.livebet2.com/casino/slots/ct-interactive/eye-of-might)' CT Interactive 5x3 videoslot
* '[TransilWinia](https://www.livebet2.com/casino/slots/ct-interactive/transilwinia)' CT Interactive 5x3 cascade videoslot
* '[The Great Sevens](https://www.livebet2.com/casino/slots/ct-interactive/the-great-sevens)' CT Interactive 5x3 videoslot
* '[40 Mega Star](https://www.livebet2.com/casino/slots/ct-interactive/40-mega-star)' CT Interactive 5x4 videoslot
* '[Jelly Sevens](https://www.livebet.com/casino/slots/ct-interactive/jelly-sevens)' CT Interactive 5x3 videoslot
* '[Lucky Clover x3](https://www.livebet.com/casino/slots/ct-interactive/lucky-clover-x3)' CT Interactive 5x3 videoslot
* '[Crown and Orb](https://www.livebet.com/casino/slots/ct-interactive/crown-and-orb)' CT Interactive 5x3 videoslot
* '[Magic Jewels](https://www.livebet2.com/casino/slots/ct-interactive/magic-jewels)' CT Interactive 5x3 cascade videoslot
* '[Satyr and Nymph Dice](https://www.livebet.com/casino/slots/ct-interactive/satyr-and-nymph-dice)' CT Interactive 5x3 videoslot
* '[Goblin's Gold](https://www.livebet.com/casino/slots/ct-interactive/goblin-s-gold)' CT Interactive 5x3 videoslot
* '[Columbus Treasure](https://www.livebet2.com/casino/slots/ct-interactive/columbus-treasure)' CT Interactive 5x3 videoslot
* '[Mountain Song Quechua](https://www.livebet.com/casino/slots/ct-interactive/mountain-song-quechua)' CT Interactive 5x3 videoslot
* '[Fire King](https://www.livebet.com/casino/slots/ct-interactive/fire-king)' CT Interactive 5x3 videoslot
* '[Disco Babylon](https://www.livebet.com/casino/slots/ct-interactive/disco-babylon)' CT Interactive 5x3 videoslot
* '[Treasure Chase](https://www.livebet.com/casino/slots/ct-interactive/treasure-chase)' CT Interactive 5x3 cascade videoslot
* '[Win Feast](https://www.livebet.com/casino/slots/ct-interactive/win-feast)' CT Interactive 5x3 cascade videoslot
* '[100 Burning Brilliants](https://www.slotsmate.com/software/ct-interactive/100-burning-brilliants)' CT Interactive 5x4 cascade videoslot
* '[Cave of Clovers](https://www.slotsmate.com/software/ct-interactive/cave-of-clovers)' CT Interactive 5x4 videoslot

*Games with most interesting algorithms released on server*:

* 'Aztec Gold' Megajack 5x3 videoslot has unique 'Aztec Pyramid' bonus game
* '[Book of Ra Deluxe](https://www.slotsmate.com/software/novomatic/book-of-ra-deluxe)' Novomatic 5x3 videoslot with special expanding symbol on free games
* '[Gonzo's Quest](https://www.slotsmate.com/software/netent/gonzos-quest)' NetEnt 5x3 cascade videoslot
* '[Hyper Cuber](https://www.livebet2.com/casino/slots/ct-interactive/hyper-cuber)' CT Interactive 5x3 cluster cascade videoslot with symbols-multipliers on free games
* '[Fruit Shop](https://www.slotsmate.com/software/netent/fruit-shop)' NetEnt 5x3 videoslot with free spins on every win
* '[Sun City](https://agtsoftware.com/games/agt/suncity)' AGT 5x3 videoslot with free games continous by the luck
* '[Egypt](https://agtsoftware.com/games/agt/egypt)' AGT 5x3 videoslot with minislot for wilds multiplier
* 'Fire Joker' Play'n GO 5x3 videoslot with jackpot on lined pays and big symbols on free games
* '[Secret Elixir](https://www.slotsmate.com/software/novomatic/secret-elixir)' Novomatic 5x3 videoslot with multipliers on 5th reel
* '[Caribbean Adventure](https://www.slotsmate.com/software/ct-interactive/caribbean-adventure)' CT Interactive 5x3 videoslot, all symbols pays as scatters on freegames
* '[Vikings Fun](https://www.slotsmate.com/software/ct-interactive/vikings-fun)' CT Interactive 5x3 videoslot, some symbols become wilds on free games
* '[Ultra Sevens](https://www.slotsmate.com/software/novomatic/ultra-sevens)' Novomatic 5x4 videoslot with 3 jackpots

## How to build from sources

> Note: you can download the compiled binaries for Windows at [release](https://github.com/slotopol/server/releases/latest) section, or build docker image by [dockerfile](https://github.com/slotopol/server/blob/main/Dockerfile), or use compiled image from [docker hub](https://hub.docker.com/r/schwarzlichtbezirk/slotopol): `docker pull schwarzlichtbezirk/slotopol` and start image [as it described](docs/docker-config.md).

Project can be [built](.github/workflows/go.yml) for Windows/Linux/MacOS.

* Install the [Golang](https://go.dev/dl/) of last version and GCC toolchain *(tip: for Windows it can be MinGW-w64 distribution from [WinLibs](https://winlibs.com/))*.

* Download the source code and all dependencies:

```sh
git clone https://github.com/slotopol/server.git
cd server
go mod download
```

* Next, build the project with some of build-script at `task` directory. If you are working on Windows, run the `task\build-win-x64.cmd` script in the command prompt or `task/build-win-x64.sh` in Git Bash. On Linux, use `./task/build-linux-x64.sh`. To build app with debug information for current platform use `task/build-debug.sh`.

Then web-service can be started:

```sh
slot_debug -vv web
```

The [list of all](docs/list-all.md) provided games can be obtained by command:

```sh
slot_debug list
```

To find out the list of available RTPs can be with command like this

```sh
slot_debug list -i megajack --rtp
```

See `slot_debug list -h` with full list of available command line parameters for list-command with filters.

## How to test

To calculate nearest precise RTP to given value for any game on embedded reels, you can use the command like

```sh
slot_debug scan -g=ctinteractive/luckydollar -r=95.0
```

Some games algorithms contains Lua-scripts with mathematical RTP calculation without full reels brute force, and returns result on a fly.

You can provide your own reels sets for any game at external yaml-file with same data structure as it in the sources by command

```sh
slot_debug -f=/some/path/reeldev.yaml web
```

To test gameplay workflow, build [bot](https://github.com/slotopol/bot) as it described, and run some scripts at `script` folder of project. See [readme](https://github.com/slotopol/bot/blob/main/README.md) for details.

## Architecture and logic

**Database.** Service instance oriented on monopoly usage of it's database. It reads necessary database tables on start and avoids any `select` requests at all. Then it stores to database only changes and new data (`update` & `insert`). Those queries are buffered across API endpoints calls to increase performance with database conversations.

It can be used embedded *sqlite* database engine, or *MySQL*, or *PostgreSQL* databases, its configured at `slot-config.yaml` settings file, and by default sqlite is used. Embedded sqlite engine useful for instance started on portable storage, such as flash drive or external SSD, and can serve small sets of players, 50-500 players at the same time. For big number of players it can be used dedicated server with MySQL or PostgreSQL on fast hosted disk.

**Clubs.** There is can be served several clubs. Each club have its own undepended bank, jackpot fund with rate to this fund from spins, and deposit. Bank of club is current balance of club to which arrives coins from users spins, and from which they gets a wins. There is exist linkage of users wins to bank: if bank have not enough coins to pay the win during users spins, this win combination will be skipped. Deposit of club does not used in games, it can be useful to transfer the coins from bank to fix the yield.

**Users accounts.** Accounts have registrations data only. Each account can be associated with several clubs. Each user can have properties for each club with individual balance to gamble, individual access rights, and individual master RTP to choose reels at games.

Each user can play several games at the same time. Each started game have game ID related to user ID and club ID. Any game actions ties to game ID.

Key libraries used in the project:

* [Gin](https://gin-gonic.com/) web framework.
* [XORM](https://xorm.io/) to connect MySQL or PostgreSQL database.
* [cobra](github.com/spf13/cobra) & [viper](github.com/spf13/viper) for CLI and configuration.

## Mathematics of Slots

Built-in reels scanner helps to get parsheet with math description. There is two key parameters for reels: expectation value and standard deviation. Expectation value presented as RTP (Return To Player) value in percentages, and shows payout for unlimited long series of spins. Standard deviation helps to evaluate RTP spread for limited series, point of convergence, bankroll for user for any case, bankroll for house.

Let's examine the scan output values ​​using an example of `Gonzo's Quest` slot. *See [Mathematical Model: Single-Reel Set with Recursive Free Spins](https://github.com/slotopol/server/wiki/single-reel-recursive) on project's wiki.* Calculations normalized with bet=1 per selected line.

```txt
$ slot_debug scan -g=netent/gonzosquest -r=95 --full
selected 20 lines
completed 100% (50722560), time spent 8.7824341s

reels lengths [34, 37, 35, 36, 32], total reshuffles 50722560
base: µ = 90.41822%, σ[base] = 5.72795
free: HRfg = 1/564.49, <L> = 10, q = 0.018035
RTP = 90.418*(1 + 0.018035*3) = 95.310212%

dispersion contribution by components:
38.135 (96.5%) primary contribution of the reels
1.3728 (3.48%) contribution of run-length variation
-0.0035427 (-0.00897%) covariance contribution of the trigger
39.504032 (100%) total dispersion
σ = 6.28522, CV = 6.59449, VI[95%] = 12.3188 (Medium-High)

skewness and kurtosis:
µ3 = 5652.5, µ4 = 1.8208e+06
γ1 = 22.766, γ2 = 1163.7
Ncrit[95%] = 1

bankroll and convergence:
for casino: Nmax[95%] = 12149, BR[Nmax] = 569.74789
for player: CI[95%] = 4Nmax = 48595, BR[CI] = 4557.9831

skew-adjusted bankroll and convergence:
for casino: Nmax[95%@CF] = 12189, BR[Nmax@CF] = 608.52853
for player: CI[95%@CF] = 50275, BR[CI@CF] = 4634.2653

RTP spread for spins number with confidence 95%:
    1000: 56.35% ... 134.27%
   10000: 82.99% ... 107.63%
   68997: 90.62% ... 100.00%
  100000: 91.41% ... 99.21%
 1000000: 94.08% ... 96.54%
10000000: 94.92% ... 95.70%

cascade metrics:
N[1] = 17002368, HR[1] = Kf1 = 1/2.9833
N[2] = 4022784, HR[2] = 1/12.609, Kf2 = 1/4.2265
N[3] = 974592, HR[3] = 1/52.045, Kf3 = 1/4.1277
N[4] = 284544, HR[4] = 1/178.26, Kf4 = 1/3.4251
N[5] = 62208, HR[5] = 1/815.37, Kf5 = 1/4.5741
N[6] = 12672, HR[6] = 1/4002.7, Kf6 = 1/4.9091
N[7] = 3456, HR[7] = 1/14677, Kf7 = 1/3.6667
Mcm = 1.8768, Ncm = 7
ACL = 1.3153, σ[cm] = 0.72716, Kfading = 1/3.9376

payout distribution buckets:
     interval     hit-rate  rate%  rtp%
   0 <dead spin>: 1/1.5025,     0     0
  1x <lower bet>: 1/4.7174,  9.42  8.98
  5x <small win>: 1/11.651, 22.77 21.70
 20x <midst win>: 1/34.106, 30.83 29.38
100x < big win >: 1/152.50, 24.50 23.35
mega <super win>: 1/1337.9, 12.48 11.90
HRwin = 1/2.9902

symbols contribution to payouts:
sym rate%  rtp% |     1     2     3     4     5
 1:     0     0 |     0     0     0     0     0
 2:     0     0 |     0     0     0     0     0
 3: 26.28 25.04 |     0     0  9.17 10.18  6.92
 4: 21.18 20.19 |     0     0  6.11  8.98  6.09
 5: 20.63 19.67 |     0     0  6.73  5.71  8.20
 6: 16.18 15.42 |     0     0  6.57  3.35  6.25
 7:  7.63  7.28 |     0     0  4.06  1.65  1.92
 8:  4.95  4.72 |     0     0  2.74  1.02  1.19
 9:  3.14  2.99 |     0     0  1.82  0.61  0.71
 Σ:   100 95.31 |     0     0 37.20 31.51 31.28

cascades contribution to payouts:
cfn rate%  rtp%
 0: 53.28 50.78
 1: 28.05 26.74
 2: 12.97 12.36
 3:  4.62  4.41
 4:  0.89  0.85
 5:  0.16  0.15
 6:  0.03  0.02
 7:     0     0

feature buy:
<L> = 10, <Wtr> = 17.397, Wfg = 569.69, Cbuy = 597.72
```

Here output means:

* `µ` is expectation value on pays without any special cases, calculated as $S/N$, where $S$ - sum of all pays, $N$ - total number of reshuffles. This value is used to produce final RTP later.

* `σ[base]` is standard deviation by plain pays, calculated as $Q/N - µ^2$, where $Q$ - sum of squares on all pays by every spin. This value shows standard deviation on a "clean" reels, it is not final value.

* `RTP` and `σ` - final key parameters of reels.

* `dispersion contribution` is decomposition of the final variance into components. Here is: `38.135 (96.5%)` - contribution of reels variance; `1.3728 (3.48%)` - contribution of the free games streak length variance; `-0.0035427 (-0.00897%)` - contribution of the trigger-spin covariance. In this game, scatters do not offer a cash payout of their own, and their appearance "displaces" line payouts, which results in a small negative adjustment.

* `HRfg` = $C_{fg} / N$ is free games hit rate, shows mathematical expectation of hit that starts series of free spins. Means how many spins to wait before free games hit.

* `<L>` = $C_{fs} / C_{fg}$ - average length of a free spin series.

* `q` = $E[K] / (1 - E[K])$, - ratio of total free spins to paid spins (sum of an infinite decreasing geometric progression, converging under E[K] < 1).

* `CV` - coefficient of variation, $CV = \frac{\sigma}{EV} = \frac{\sqrt{DX}}{EV}$ Useful for comparing two games with different RTPs.

* `VI[95%]` - volatility on one spin with confidence 95%, expression $\frac{VI}{\sqrt{N}}$ helps to get the spread for series of $N$ spins. (See [PAR sheet metrics](https://github.com/slotopol/server/wiki/parsheet-metrics) on wiki)

* `Nmax[95%]` - point of maximum risk for the casino. Note: at the point of maximum casino risk, $N_{\max}$, the ratio of the player’s required bankroll to the casino’s maximum bankroll is a strict mathematical constant, equal to exactly 3:1.

* `BR[Nmax]` - bankroll to provide coverage at the point of maximum risk for the casino.

* `CI[95%]` - index of convergence, the point at which variance does not cover the loss in expected value. Player will never been in profit after this point with confidence 95%. After this point house gets clean yield.

* `BR[CI]` - bankroll for player to get point of convergence. There is no mathematical reason for him to keep balance greater.

* `µ3` and `µ4` - central moments of the 3rd and 4th orders.

* `γ1` and `γ2` - skewness and kurtosis, $\gamma_1 = \frac{\mu_3}{\sigma^3} = \frac{\mu_3}{D^{3/2}}$, $\gamma_2 = \frac{\mu_4}{\sigma^4} - 3$.

* `Ncrit[95%]` - the minimum number of spins, starting from which the Cornish-Fisher expansion is applicable. This value can be 1 for case if the derivative is monotonic everywhere.

* `payout distribution buckets` - histogram of the distribution of winnings across bet-multiplier buckets with intervals:

  1) $0$ (dead spin)
  2) $(0, 1\times]$ (lower bet)
  3) $(1\times, 5\times]$ (small win)
  4) $(5\times, 20\times]$ (middle win)
  5) $(20\times, 100\times]$ (big win)
  6) $> 100\times$ (mega / super win)

  `hit-rate` parameter indicates how frequently a win occurs within this interval, `rate` column is share of payout, `rtp` column is share of RTP. `HRwin` is hit rate of any win spin, and hit rate of dead spins can be get from `<dead spin>` line.

* `RTP spread` is the table with RTP intervals for different $N$ values. High volatility increases spread, and moves far away point of convergence. The CI for the spread is taken for a two-sided interval, and this point requires ~42% more spins than CI for one side.

* `N[1]`, `N[2]` ... - number of cascade falls #1, #2, etc in scanning pool.

* `Ec1`, `Ec2` ... - expectation of cascade fall #1, #2, etc. Shows how many spins to wait to get cascade fall with this number.

* `Kf1`, `Kf2` ... - expectation of "next" cascade fall. Fading coefficient for each cascade fall.

* `Mcm` - key parameter for cascade slots, $S_{Σ}/S_0$, where $S_{Σ}$ - sum of pays by the whole spin with all cascades, $S_0$ - pays by base screen. It shows how many cascades pays. A high value indicates that the bulk of the payouts comes from cascades, while linear payments on the base screen are insignificant.

* `Ncm` - maximum number of cascade falls by one spin on those reels. Including last fall with no wins.

* `ACL` - Average Cascade Length.

* `σ[cm]` - standard deviation of cascade number distribution.

* `Kfading` - average coefficient of fading, geometric mean of fading coefficients on each cascade.

* `symbols contribution` - shows the average contribution of each symbol to the payouts. `rate` column is share of payout, `rtp` column is share of RTP. At right side shares of symbols to payout by combinations lengths. This table shows how reels are balanced by symbols payout. `Σ` at the end of table indicates total payout share of RTP by number of symbols combinations.

* `cascades contribution` - shows the average contribution of each cascade fall to the payout.

* `Cbuy` - cost of "Feature Buy" for current RTP. Shows minimum sum that player should pay to buy trigger spin that starts random free spins feature. Where `<L>` is average length of start free spins serie on trigger spin, `<Wtr>` is average payout of trigger spin, `Wfg` is average payout for free spins bonus, Cbuy = Wfg/RTP. (See [math description](https://github.com/slotopol/server/wiki/bonus-buy) on wiki)

## Security ensuring

For using server on open Internet it is highly recommended to change default security keys at the configuration file [slot-config.yaml](appdata/slot-config.yaml) (or by environment variables):

* *Access* and *Refresh* keys to sign authorization tokens, they could be found at `authentication` section of config file, or it could be set by `SLOTOPOL_ACCESSKEY` and `SLOTOPOL_REFRESHKEY` environment variables. It can be any random UTF8-string not less than 32 bytes.

* *[Brevo API key](https://app.brevo.com/settings/keys/api)* for user account activation by activation-code sent to user email, set it at `activation.brevo-api-key` config point, or by `SLOTOPOL_BREVOAPIKEY` environment variable. You can switch off activation ability by `use-activation` field of config.

* Change passwords for initial accounts at [slot-dbinit.sql](appdata/slot-dbinit.sql), `user.secret` fields. You can remove those accounts at all, but remember that there is should be at less than 1 admin to manage server by API.

## How to use HTTP API

Any API endpoints can receive data in JSON, XML, YAML, or TOML format, depended by `Content-Type` header. If `Content-Type` header not given, JSON will be used to decode as default. `Accept` header if it given, defines response data format. If it absent, same format as at request will be used.

In most cases used `POST`-method of HTTP.

If any response have HTTP status >= 400, body in this case contains error object with `what` field with message and unique source point error `code`.

### Without authorization

First of all you can test replies existence and service is running:

```sh
curl -i localhost:8080/ping
```

Any riplies have `Server` header with content like `slotopol/v0.10.0 (windows; amd64)`. By prefix `slotopol/` you can detect that service is our.

Then you can get a list of games supported by server. This call can be without authorization.

```sh
curl -X GET localhost:8080/game/algs
```

Response has array with available algorithms descriptions. Each structure has a list of games aliases, that shares one algorithm. Field `rtp` has the list of reels with predefined RTP. There is example of structure with info:

```json
,{"aliases":[{"prov":"NetEnt","name":"Trolls","year":2009},{"prov":"NetEnt","name":"Excalibur","year":2013},{"prov":"NetEnt","name":"Pandora's Box","year":2009},{"prov":"NetEnt","name":"Wild Witches","year":2010}],"gt":1,"gp":4628497,"sx":5,"sy":3,"sn":14,"ln":20,"rtp":[87.788791,89.230191,91.925079,93.061471,93.903358,95.183523,96.6485,98.193276,101.929305,110.298257]},
```

To get filtered list of games can be used call like

```sh
curl -X GET localhost:8080/game/list?inc=megajack+ct
```

Where `inc` contains space separated list of filters like in `list` command line parameters, see `slot_debug list -h` for details.

`/servinfo` and `/memusage`, `/signis`, `/sendcode`, `/activate`, `/signup` and `/signin` endpoints also does not expects authorization.

### Authorization

There is supported basic authorization and bearer authorization (with JWT-tokens and sessions). Basic authorization is switched off at settings by default. Authorization data can be provided by 4 ways: in header `Authorization`, at query parameters, at cookies, and at post form.

**Bearer** works with two HS256 JWT tokens - access token and refresh token. Access token should be provided in all cases except `/token` endpoint call. When access-token expires, it should be renovated by this call with provided refresh token.

**Basic** expects credentials pair `email:password` encoded in unpadded base64 encoding for URL (see RFC 4648). Optional method, switched off at settings by default.

In `/signin` call password can be given by two ways:

1) Explicitly at field `secret` as is.
2) By HMAC SHA256 hash and temporary public key (without send opened secret).

In second case it should be string in field `sigtime` with current time formatted in RFC3339 (can be with nanoseconds). And at field `hs256` it should be hexadecimal HMAC formed with algorithm SHA256 with this current time as a key, and password, i.e. sha256.hmac(sigtime, password). Allowed timeout for public key is 2m 30s.

* Sign-in, and use token from response with any followed calls.

```sh
curl -X POST localhost:8080/signin \
  -H "Content-Type: application/json" \
  -d '{"email":"player@example.org","secret":"iVI05M"}'
```

You can use token

```sh
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzbG90b3BvbCIsInN1YiI6IjMiLCJleHAiOjQ5NDg5NTk2MDAsIm5iZiI6MTc5MzE5OTYwMCwic2lkIjoxfQ.SBj9zW4nSzC7mwqx7PrG5n1nf1HwJqnYxq1-80NdZ0Y"
```

for test purpose, it given for user with UID=3 on 100 years. Tip: you can generate same token by call

```sh
go run ./task/jwtgen -s=1 -u=3 -n="2026-10-28 15:00:00" -t=876600h
```

* When your access token expires (you can get response with 401 status code), use refresh-call with refresh-token to get new tokens pair. This call can be not authorized.

```sh
curl -X POST localhost:8080/token \
  -H "Content-Type: application/json" \
  -d '{"refrsh":"$REFRESH"}'
```

To test authorization you can use special authorized ping:

```sh
curl -i localhost:8080/authping \
  -H "Authorization: Bearer $TOKEN"
```

### Create and play the game

* Create new game. GID received at response will be used at all calls for access to this game instance. Also you will get initial game state, and user balance at this club.

```sh
curl -X POST localhost:8080/game/new \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"cid":1,"uid":3,"alias":"Novomatic/Joker Dolphin"}'
```

Endpoint receives `alias` identifier to game that represents as concatenation of provider name and game name with slash. For example, `NetEnt/Tiki Wonders`. Whole list of all supported games can be obtained by [list](docs/list-all.md) command. Identifier turns to lowercase without spaces.

* Change number of selected bet lines.

```sh
curl -X POST localhost:8080/slot/sel/set \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"gid":1,"sel":5}'
```

* Make a spin. Spin returns `slid` - spin log ID, by this ID it can be found at the log; `grid` with new symbols after spin; `wins` with list of win on each line if it was; `fs` - free spins remained; `gain` - total gain after spin, that can be gambled on double up; `wallet` - user balance after spin with won coins.

```sh
curl -X POST localhost:8080/slot/spin \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"gid":1}'
```

At parameters can be also given new bet value and number of selected lines, if there is no free spins now. So, data at the query can be seen such as `{"gid":1,"bet":2,"sel":5}`. Its can be useful for conversations only by spin-queries.

* Double-up. If presents `gain` after spin, it can be multiplied by gamble. `mult` at argument is multiplier, and it will be `2` for red-black cards game. Returned `gain` will be multiplied on win, and zero on lose. `wallet` represents new balance of user.

```sh
curl -X POST localhost:8080/slot/doubleup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"gid":1,"mult":2}'
```

* Collect the gain. After win on spin, or after double-up gain can be collected. In most cases it will be collected automatically on new spin.

```sh
curl -X POST localhost:8080/slot/collect \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"gid":1}'
```

* Get information about opened game. Recivies GID. Response has game name, game state, last spin ID, user ID, club ID, and user balance at this club.

```sh
curl -X POST localhost:8080/game/info \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"gid":1}'
```

### Work with user account

* Check up user account existence. It can be done by email or user identifier (`uid` parameter). Call returns true `uid` and `email` if account is found, or zero user identifier if account does not registered.

```sh
curl -X GET localhost:8080/signis?email=rob@example.org
```

* Register new user. E-mail and secret key (password) are expected, name can be omitted. Receives user ID on success.

```sh
curl -X POST localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"rob@example.org","secret":"LtpkAr","name":"rob"}'
```

After registration new user account expects account activation by code sent to user email. Activation can be done by `/activate` endpoint call. If registration of new user was done with admin token, this new user account does not expects activation.

* Activate new user account. It can be done by code sent to user account email. Activation should be done in 15 minutes timeout after registration. If timeout expired activation can be done with new code, sent to email by `/sendcode` endpoint call.

```sh
curl -X GET localhost:8080/activate?uid=3&code=048814
```

Instead `uid` parameter with user identifier can be used user `email`. If activation endpoint was called with admin token, activation code have no matter.

* Send new activation code to user email.

```sh
curl -X GET localhost:8080/sendcode?uid=3
```

Instead `uid` parameter with user identifier can be used user `email`.

* Rename user.

```sh
curl -X POST localhost:8080/user/rename \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"uid":3,"name":"erigone"}'
```

* Change secret key.

```sh
curl -X POST localhost:8080/user/secret \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"uid":3,"oldsecret":"iVI05M","newsecret":"pGjKsd"}'
```

* Delete user. Delete-call removes account from database, move all remained user's coins to deposit, and removes all users games from database.

```sh
curl -X POST localhost:8080/user/delete \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"uid":3,"secret":"iVI05M"}'
```

---
(c) schwarzlichtbezirk, 2024-2026.
