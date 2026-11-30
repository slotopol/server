# Master Mathematical Documentation: Dual-Reel Recursive Slot Model, Bonus Buy Pricing, and Statistical Risk Metrics

This document provides the consolidated mathematical specification for a slot machine employing **two independent reel sets** (Regular reel set $r$ and Free Spin reel set $f$), **recursive free spin re-triggers**, up to $M \in \{0..4\}$ **bonus mini-games** (subscript $b$), **exact trigger-to-payout covariances** ($S_{tf}$ and $S_{tb}$), **Bonus Buy** pricing/variance formulas, and **PAR sheet risk & bankroll metrics** derived via the inverse error function ($\text{erf}^{-1}$).

---

## Part I: Dual-Reel Recursive Model with Mini-Games & Exact Covariances

### 1. Combinatorial Scope & Accumulated Counters

#### A. Regular Reel Set ($r$)

For a 5-reel regular set with strip lengths $\{r_{1,r}, r_{2,r}, r_{3,r}, r_{4,r}, r_{5,r}\}$:

$$N_r = r_{1,r} \cdot r_{2,r} \cdot r_{3,r} \cdot r_{4,r} \cdot r_{5,r}$$

Let $x_{n,r}$ denote the base line/scatter payout on combination $n \in \{1 \dots N_r\}$, and $k_{n,r} \in \{0, L_{3,r}, L_{4,r}, L_{5,r}\}$ denote the initial free spins awarded:

* **$S_r$**: Sum of base reel payouts across all $N_r$ combinations ($\sum_{n=1}^{N_r} x_{n,r}$).
* **$Q_r$**: Sum of squared base reel payouts across all $N_r$ combinations ($\sum_{n=1}^{N_r} x_{n,r}^2$).
* **$C_{fg,r}$**: Count of regular combinations triggering a free spin series.
* **$C_{fs,r}$**: Total initial free spins awarded across all regular triggers ($\sum_{n=1}^{N_r} k_{n,r}$).
* **$Q_{fs,r}$**: Sum of squared initial free spin series lengths across all regular triggers ($\sum_{n=1}^{N_r} k_{n,r}^2$).
* **$C_{b,r}[i]$**: Array of counters ($i = 1 \dots M$) recording regular combinations triggering the $i$-th bonus mini-game.
* **$S_{tf,r}$**: Sum of products of regular reel payout and awarded free spin length ($\sum_{n=1}^{N_r} x_{n,r} \cdot k_{n,r}$).
* **$S_{tb,r}$**: Sum of regular reel payouts $x_{n,r}$ on spins where any bonus mini-game triggers ($\sum_{n \in \text{bonus}_r} x_{n,r}$).
* **$S_{\text{trig}, r}$**: Sum of regular reel payouts $x_{n,r}$ across all combinations triggering a free spin series ($\sum_{n \in \text{trigger}_r} x_{n,r}$).

#### B. Free Spin Reel Set ($f$)

For a 5-reel free spin set with strip lengths $\{r_{1,f}, r_{2,f}, r_{3,f}, r_{4,f}, r_{5,f}\}$:

$$N_f = r_{1,f} \cdot r_{2,f} \cdot r_{3,f} \cdot r_{4,f} \cdot r_{5,f}$$

Let $x_{n,f}$ denote the unscaled line/scatter payout on free spin combination $n \in \{1 \dots N_f\}$, and $k_{n,f} \in \{0, L_{3,f}, L_{4,f}, L_{5,f}\}$ denote the re-triggered free spins awarded:

* **$S_f$**: Sum of unscaled line/scatter payouts across all $N_f$ free spin combinations ($\sum_{n=1}^{N_f} x_{n,f}$).
* **$Q_f$**: Sum of squared unscaled line/scatter payouts across all $N_f$ free spin combinations ($\sum_{n=1}^{N_f} x_{n,f}^2$).
* **$C_{fg,f}$**: Count of free spin combinations triggering a re-trigger.
* **$C_{fs,f}$**: Total re-triggered free spins awarded across all free spin triggers ($\sum_{n=1}^{N_f} k_{n,f}$).
* **$Q_{fs,f}$**: Sum of squared re-triggered free spin series lengths across all free spin triggers ($\sum_{n=1}^{N_f} k_{n,f}^2$).
* **$C_{b,f}[i]$**: Array of counters ($i = 1 \dots M$) recording free spin combinations triggering the $i$-th bonus mini-game.
* **$S_{tf,f}$**: Sum of products of unscaled free spin reel payout and re-triggered free spin length ($\sum_{n=1}^{N_f} x_{n,f} \cdot k_{n,f}$).
* **$S_{tb,f}$**: Sum of unscaled free spin reel payouts $x_{n,f}$ on spins where any bonus mini-game triggers ($\sum_{n \in \text{bonus}_f} x_{n,f}$).

---

### 2. Unscaled Reel-Only Statistics & Mini-Game Contributions

#### Base Reel Moments ($s \in \{r, f\}$)

$$\mu_r = \frac{S_r}{N_r}, \qquad D_r = \frac{Q_r}{N_r} - \mu_r^2$$

$$\mu_f = \frac{S_f}{N_f}, \qquad D_f = \frac{Q_f}{N_f} - \mu_f^2$$

#### Mini-Game Trigger Probabilities & Expected Payouts ($s \in \{r, f\}$, $i \in \{1 \dots M\}$)

With conditional mini-game expected payout $\mu_{b,i}$ and conditional variance $D_{b,i}$:

$$p_{b,s}[i] = \frac{C_{b,s}[i]}{N_s}, \qquad \mu_{mini,s} = \sum_{i=1}^{M} p_{b,s}[i] \cdot \mu_{b,i}$$

#### Mini-Game Variance per Spin ($D_{mini,s}$)

* **Case 1 — Mutually Exclusive Mini-Games (Standard):**

$$D_{mini,s} = \sum_{i=1}^{M} p_{b,s}[i] \left( D_{b,i} + \mu_{b,i}^2 \right) - \mu_{mini,s}^2$$

* **Case 2 — Independent / Simultaneous Mini-Games:**

$$D_{mini,s} = \sum_{i=1}^{M} \left[ p_{b,s}[i] \cdot D_{b,i} + p_{b,s}[i]\left(1 - p_{b,s}[i]\right) \cdot \mu_{b,i}^2 \right]$$

---

### 3. Exact Covariances & Single-Spin Parameters

For each reel set $s \in \{r, f\}$, let $p_{b,tot,s} = \sum_{i=1}^{M} p_{b,s}[i]$ and $\bar{\mu}_{b,s} = \frac{\mu_{mini,s}}{p_{b,tot,s}}$ (with $\bar{\mu}_{b,s} = 0$ if $p_{b,tot,s} = 0$):

* **Reel vs. Mini-Game Covariance:**

$$C_{XY,s} = \left( \frac{S_{tb,s}}{N_s} \cdot \bar{\mu}_{b,s} \right) - \mu_s \cdot \mu_{mini,s}$$

* **Reel vs. Free Spin Award Covariance:**

$$C_{XK,s} = \frac{S_{tf,s}}{N_s} - \mu_s \cdot E[K_s]$$

* **Mini-Game vs. Free Spin Award Covariance** (assuming mutually exclusive triggers on the same spin):

$$C_{YK,s} = -\mu_{mini,s} \cdot E[K_s]$$

#### Combined Regular Spin Parameters

$$\mu_{spin,r} = \mu_r + \mu_{mini,r}, \qquad D_{spin,r} = D_r + D_{mini,r} + 2 \cdot C_{XY,r}, \qquad C_{\text{spin},K,r} = C_{XK,r} + C_{YK,r}$$

#### Combined Free Spin Parameters (Multiplier $m$)

* **Variant A ($m$ scales both reel wins and mini-games):**

$$\mu_{fg} = m \cdot (\mu_f + \mu_{mini,f}), \qquad D_{fg} = m^2 \cdot \left( D_f + D_{mini,f} + 2 \cdot C_{XY,f} \right), \qquad C_{\text{spin},K,f} = m \cdot \left( C_{XK,f} + C_{YK,f} \right)$$

* **Variant B ($m$ scales reel wins only; mini-games stay unscaled $1\times$):**

$$\mu_{fg} = m \cdot \mu_f + \mu_{mini,f}, \qquad D_{fg} = m^2 \cdot D_f + D_{mini,f} + 2 \cdot m \cdot C_{XY,f}, \qquad C_{\text{spin},K,f} = m \cdot C_{XK,f} + C_{YK,f}$$

---

### 4. Recursive Free Spin Series & Total $EV$ / $DX$

$$HR_{fg} = \frac{C_{fg,r}}{N_r}, \qquad E[K_r] = \frac{C_{fs,r}}{N_r}, \qquad E[K_f] = \frac{C_{fs,f}}{N_f}$$

$$\text{Var}(K_r) = \frac{Q_{fs,r}}{N_r} - (E[K_r])^2, \qquad \text{Var}(K_f) = \frac{Q_{fs,f}}{N_f} - (E[K_f])^2$$

$$q = E[N_{fg}] = \frac{E[K_r]}{1 - E[K_f]} = \frac{C_{fs,r} \cdot N_f}{N_r \cdot (N_f - C_{fs,f})}$$

$$\text{Var}(N_{fg}) = \frac{\text{Var}(K_r)}{(1 - E[K_f])^2} + \frac{E[K_r] \cdot \text{Var}(K_f)}{(1 - E[K_f])^3}$$

#### Total Expected Value ($EV$ / $RTP$) and Total Variance ($DX$)

$$EV = \mu_{spin,r} + q \cdot \mu_{fg}$$

$$DX = D_{spin,r} + q \cdot D_{fg} + \mu_{fg}^2 \cdot \text{Var}(N_{fg}) + 2 \cdot \frac{\mu_{fg}}{1 - E[K_f]} \left( C_{\text{spin},K,r} + q \cdot C_{\text{spin},K,f} \right)$$

$$\sigma = \sqrt{DX}$$

---

## Part II: Bonus Buy (Feature Buy) Pricing & Variance

For a purchase price $C_{\text{buy}}$ expressed in base bets ($\times\text{Bet}$), RTP parity requires $RTP_{\text{buy}} = \frac{E[W_{\text{buy}}]}{C_{\text{buy}}} \le EV$, giving minimum break-even cost $C_{\text{buy, min}} = \frac{E[W_{\text{buy}}]}{EV}$.

### Approach 1: Minimum Guaranteed Trigger ($L_{\min}$)

With guaranteed $L_3$ initial free spins and direct trigger scatter payout $W_{\text{trig},3}$ (or $0$ if scatters do not pay separately):

$$E[W_{\text{buy}} \mid L_3] = W_{\text{trig},3} + \frac{L_3}{1 - E[K_f]} \cdot \mu_{fg}$$

$$C_{\text{buy, min}} = \frac{W_{\text{trig},3} + \frac{L_3}{1 - E[K_f]} \cdot \mu_{fg}}{EV}$$

Single-round variance of a purchased feature under fixed $L_3$:

$$DX_{\text{buy}} = \left(\frac{L_3}{1 - E[K_f]}\right) D_{fg} + \left(\frac{L_3 \cdot \text{Var}(K_f)}{(1 - E[K_f])^3}\right) \mu_{fg}^2 + 2 \cdot \frac{L_3 \cdot \mu_{fg}}{(1 - E[K_f])^2} \cdot C_{\text{spin},K,f}$$

### Approach 2: Natural / Fair Trigger Distribution

Sampling proportionally across all natural triggering combinations ($3, 4, 5$ scatters):

$$\bar{L}_r = \frac{C_{fs,r}}{C_{fg,r}}, \qquad \bar{X}_{\text{trig}} = \frac{S_{\text{trig}, r}}{C_{fg,r}}$$

$$E[W_{\text{buy, fair}}] = \bar{X}_{\text{trig}} + \frac{\bar{L}_r}{1 - E[K_f]} \cdot \mu_{fg}, \qquad C_{\text{buy, fair}} = \frac{E[W_{\text{buy, fair}}]}{EV}$$

At commercial price $C_{\text{buy}}$, certified buy RTP is $RTP_{\text{buy}} = \frac{E[W_{\text{buy}}]}{C_{\text{buy}}}$.

---

## Part III: PAR Sheet Risk, Bankroll, Convergence & Hit Quantiles

### 1. Normal Quantiles ($Z_{\text{two}}$ and $Z_{\text{one}}$) via $\text{erf}^{-1}$

For confidence level $P_{\text{conf}} \in (0, 1)$:

$$Z_{\text{two}}(P_{\text{conf}}) = \sqrt{2} \cdot \text{erf}^{-1}\left( P_{\text{conf}} \right)$$

$$Z_{\text{one}}(P_{\text{conf}}) = \sqrt{2} \cdot \text{erf}^{-1}\left( 2 P_{\text{conf}} - 1 \right)$$

### 2. Volatility Index & Confidence Spread over $N$ Spins

$$VI = Z_{\text{two}} \cdot \sigma = Z_{\text{two}} \cdot \sqrt{DX}$$

$$\Delta(N) = \frac{VI}{\sqrt{N}} = \frac{Z_{\text{two}} \cdot \sqrt{DX}}{\sqrt{N}}$$

$$RTP_{\text{actual}}(N) \in \left[ EV - \Delta(N), \;\; EV + \Delta(N) \right], \qquad W(N) \in \left[ N \cdot EV - Z_{\text{two}} \sigma \sqrt{N}, \;\; N \cdot EV + Z_{\text{two}} \sigma \sqrt{N} \right]$$

### 3. Casino Bankroll ($BR_{\text{casino}}$) & Peak Exposure

Using one-sided quantile $Z_{\text{one}}$ and house edge $(1 - EV) > 0$:

$$BR_{\text{casino}}(N) = \max\Big(0, \;\; Z_{\text{one}} \cdot \sigma \sqrt{N} - N \cdot (1 - EV)\Big)$$

$$N_{\max} = \frac{Z_{\text{one}}^2 \cdot DX}{4 \cdot (1 - EV)^2}, \qquad BR_{\text{casino, max}} = \frac{Z_{\text{one}}^2 \cdot DX}{4 \cdot (1 - EV)}$$

### 4. Convergence Interval ($CI_{\text{one}}$ and $CI_{\text{two}}$)

The primary one-sided convergence interval solves $EV + \frac{Z_{\text{one}} \cdot \sigma}{\sqrt{CI_{\text{one}}}} = 1$:

$$CI_{\text{one}} = \frac{Z_{\text{one}}^2 \cdot DX}{(1 - EV)^2} = 4 \cdot N_{\max}$$

Using the symmetric two-sided quantile $Z_{\text{two}}$ gives a wider horizon linked directly by the squared quantile ratio:

$$CI_{\text{two}} = \frac{Z_{\text{two}}^2 \cdot DX}{(1 - EV)^2} = CI_{\text{one}} \cdot \left( \frac{Z_{\text{two}}}{Z_{\text{one}}} \right)^2 = CI_{\text{one}} \cdot \left( \frac{\text{erf}^{-1}(P_{\text{conf}})}{\text{erf}^{-1}(2 P_{\text{conf}} - 1)} \right)^2$$

### 5. Player Bankroll ($BR_{\text{player}}$)

Using one-sided quantile $Z_{\text{one}}$ for horizon $N$ and for reaching $CI_{\text{one}}$:

$$BR_{\text{player}}(N) = N \cdot (1 - EV) + Z_{\text{one}} \cdot \sigma \sqrt{N}$$

$$BR_{\text{player}}(CI_{\text{one}}) = \frac{2 \cdot Z_{\text{one}}^2 \cdot DX}{1 - EV} = 2 \cdot CI_{\text{one}} \cdot (1 - EV)$$

*(If evaluating at $CI_{\text{two}}$ with symmetric $Z_{\text{two}}$ convention throughout, replace $Z_{\text{one}}$ with $Z_{\text{two}}$ consistently: $BR_{\text{player}}(CI_{\text{two}}) = \frac{2 \cdot Z_{\text{two}}^2 \cdot DX}{1 - EV}$.)*

### 6. Guaranteed Hit Horizons for Free Spins & Major Wins

For free spin trigger rate $HR_{fg}$ and major/max win hit rate $HR_{mw}$ at confidence level $P_{\text{conf}} \in (0, 1)$:

$$N_{fg,\text{conf}} = \left\lceil \frac{\ln(1 - P_{\text{conf}})}{\ln(1 - HR_{fg})} \right\rceil, \qquad N_{mw,\text{conf}} = \left\lceil \frac{\ln(1 - P_{\text{conf}})}{\ln(1 - HR_{mw})} \right\rceil$$

---

## Master Summary Table

| Metric / Parameter | Formula | Notes |
| --- | --- | --- |
| **$q$** | $\frac{C_{fs,r} \cdot N_f}{N_r \cdot (N_f - C_{fs,f})}$ | Expected total free spins per paid spin |
| **$\text{Var}(N_{fg})$** | $\frac{\text{Var}(K_r)}{(1 - E[K_f])^2} + \frac{E[K_r] \text{Var}(K_f)}{(1 - E[K_f])^3}$ | Variance of recursive free spin series length |
| **$EV$** | $\mu_{spin,r} + q \cdot \mu_{fg}$ | Total expected return (RTP) |
| **$DX$** | $D_{spin,r} + q D_{fg} + \mu_{fg}^2 \text{Var}(N_{fg}) + 2\frac{\mu_{fg}}{1 - E[K_f]}(C_{\text{spin},K,r} + q C_{\text{spin},K,f})$ | Total cycle variance |
| **$C_{\text{buy, min}}$ / $C_{\text{buy, fair}}$** | $\frac{E[W_{\text{buy}}]}{EV}$ | Minimum Bonus Buy price under fixed $L_3$ or natural trigger |
| **$Z_{\text{two}}$ / $Z_{\text{one}}$** | $\sqrt{2}\,\text{erf}^{-1}(P_{\text{conf}})$ / $\sqrt{2}\,\text{erf}^{-1}(2P_{\text{conf}}-1)$ | Two-sided and one-sided normal quantiles |
| **$VI$** | $Z_{\text{two}} \cdot \sqrt{DX}$ | Single-spin confidence volatility index |
| **$BR_{\text{casino, max}}$** | $\frac{Z_{\text{one}}^2 \cdot DX}{4(1 - EV)}$ | Peak casino reserve covering any horizon ($N \to \infty$) |
| **$CI_{\text{one}}$ / $CI_{\text{two}}$** | $\frac{Z_{\text{one}}^2 \cdot DX}{(1 - EV)^2}$ / $\frac{Z_{\text{two}}^2 \cdot DX}{(1 - EV)^2}$ | One-sided (primary) and two-sided convergence intervals |
| **$BR_{\text{player}}(CI_{\text{one}})$** | $\frac{2 Z_{\text{one}}^2 \cdot DX}{1 - EV}$ | Player bankroll required to reach $CI_{\text{one}}$ |
| **$N_{fg,\text{conf}}$ / $N_{mw,\text{conf}}$** | $\left\lceil \frac{\ln(1 - P_{\text{conf}})}{\ln(1 - HR)} \right\rceil$ | Spins needed to hit free spins or major win with confidence $P_{\text{conf}}$ |
