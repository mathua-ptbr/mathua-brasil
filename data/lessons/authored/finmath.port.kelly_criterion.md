# Log-optimal growth and the Kelly criterion

The Kelly criterion chooses the fraction of wealth to stake on a repeated favorable bet so that the expected logarithm of wealth grows as fast as possible. Maximizing expected log wealth balances the upside gain from a larger stake against the risk of ruin and produces a growth-optimal fraction that is positive only when the bet has a positive edge.

## Log-optimal growth and Kelly betting: definition and assumptions

Consider a repeated binary bet where fraction $f\in[0,1]$ of current bankroll is staked. With probability $p\in(0,1)$ the bet wins net odds $b>0$ per unit staked, so wealth multiplies by $1+bf$; with probability $1-p$ it loses the stake, so wealth multiplies by $1-f$. The log growth rate per bet is
$$g(f)=p\ln(1+bf)+(1-p)\ln(1-f).$$
The Kelly fraction maximizes $g(f)$ on $[0,1)$ and is
$$f^*=\frac{bp-(1-p)}{b}=p-\frac{1-p}{b}.$$
If $f^*\le 0$ the optimal action is to stake nothing because the bet has nonpositive edge. A fractional Kelly strategy stakes $kf^*$ with $0<k<1$, trading some growth rate for reduced volatility. The derivation assumes independent repeated bets, constant known $p$ and $b$, no bet-size cap, no ruin before a loss can be absorbed and log utility; stakes are fractions of current bankroll, so wealth grows multiplicatively rather than additively.

## Log-optimal growth and Kelly betting: derivation and core formulas

Differentiate $g(f)$ with respect to $f$:
$$g'(f)=\frac{pb}{1+bf}-\frac{1-p}{1-f}.$$
Setting $g'(f)=0$ gives $pb(1-f)=(1-p)(1+bf)$, so $pb-pbf=1-p+bpf-pbf$, hence $pb-(1-p)=bf$ and $f^*=(pb-(1-p))/b$. The second derivative is $-p b^2/(1+bf)^2-(1-p)/(1-f)^2<0$, so the critical point is a strict maximum. At $f=0$, $g'(0)=pb-(1-p)$, which is the expected profit per unit staked; if this is nonpositive the maximum on $[0,1)$ occurs at $f=0$. Substituting $f^*$ into $g$ gives the optimal growth rate, which is zero exactly when the edge is zero and positive when $pb>1-p$.

## Log-optimal growth and Kelly betting: worked example and boundary cases

Take a bet with win probability $p=0.55$ and net odds 2 to 1. The Kelly fraction is
$$f^*=\frac{2(0.55)-0.45}{2}=\frac{0.65}{2}=0.325,$$
so the growth-optimal stake is 32.50 percent of bankroll. The expected log growth rate at this stake is
$$g(f^*)=0.55\ln(1+2\times 0.325)+0.45\ln(1-0.325)=0.0986,$$
or 9.86 percent per bet. Half Kelly stakes $0.5f^*=16.25$ percent of bankroll and retains a positive growth rate with lower volatility. As a boundary check, if $p=0.5$ at odds 2 to 1, then $f^*=(1-0.5)/2=0.25$; if the edge falls to the break-even probability $p=1/(1+b)=1/3$, the formula returns $f^*=0$.

## Counterexample and common pitfalls

The claim that betting the full bankroll maximizes long-run wealth growth is false, and even the claim that it maximizes expected wealth conflates two objectives. In the same bet with $p=0.55$ and $b=2$, staking $f=1$ gives an expected wealth multiplier $1+0.65=1.65$, which exceeds the expected multiplier at full Kelly $1+0.325(0.65)=1.21$. Yet $f=1$ loses the entire bankroll with probability 0.45, so log wealth is $-\infty$ on that event and the expected log growth rate is $-\infty$. Full Kelly at $f^*=0.325$ avoids ruin and maximizes expected log growth among all stakes below one.

### Common mistake

A common mistake is to maximize expected wealth rather than expected log wealth, which leads to overbetting and possible ruin. Another error is to use the raw probability $p$ as the stake or to forget that $f^*$ can be negative when the odds are unfavorable; a negative Kelly fraction means the opposite side of the bet has positive edge if available, otherwise the correct stake is zero. Finally, fractional Kelly multiplies $f^*$, not the bankroll, and assumes the bet odds and probability remain constant across repetitions.

## Related concepts

This lesson builds on expected utility, log utility and information-theoretic divergence measures. It connects to portfolio growth optimality, mean-variance utility as a local approximation and the risk-management practice of scaling Kelly stakes to control drawdowns.
