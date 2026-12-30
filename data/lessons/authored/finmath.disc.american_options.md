# American options and optimal stopping on trees

An American option can be exercised at any date up to maturity, so its value is the solution of an optimal stopping problem. On a binomial tree the holder compares immediate exercise payoff with the discounted risk-neutral continuation value at every node. American calls on non-dividend-paying stocks never benefit from early exercise, while American puts can optimally exercise early when deep in the money.

## American options and optimal stopping: definition and assumptions

Let $V_t$ be the value of an American option at a tree node at time $t$ and let $g(S_t)$ be the immediate exercise payoff, equal to $\max(S_t-K,0)$ for a call or $\max(K-S_t,0)$ for a put. At maturity $T$, $V_T=g(S_T)$. At an earlier node the holder chooses between exercising now for $g(S_t)$ and continuing for one more step, whose value is the discounted risk-neutral expectation of the child values. Therefore
$$V_t=\max\left(g(S_t),\frac{qV_{t+1}^{u}+(1-q)V_{t+1}^{d}}{1+r\Delta t}\right),$$
where $q$ is the one-step risk-neutral probability. The stopping time is the first node where the exercise value exceeds the continuation value. For a call on a non-dividend-paying stock with $r\ge 0$, early exercise is never optimal before maturity, so the American call value equals the European call value. For a put, early exercise can be optimal because receiving the strike early earns interest and avoids the risk of the stock rising. The model assumes frictionless trading, complete binomial market, constant rate and volatility and no dividends for the call equality; taxes, dividends and transaction costs can change the exercise decision.

## American options and optimal stopping: derivation and core formulas

Backward induction is a dynamic programming solution of the Bellman equation above. Starting from terminal exercise payoffs, each node takes the larger of exercise now and the discounted expected continuation. This compares the option's intrinsic value with its time value. For the American call equality, note that delaying exercise until maturity avoids paying $K$ early, so the call holder earns interest on $K$ and retains the right to choose not to exercise if the stock falls. Formally, for $r>0$ the European call value dominates $S_t-K e^{-r(T-t)}>S_t-K$ when $S_t>K$, so the American call is worth at least the European call and never optimally exercised early. For a put, immediate exercise yields $K-S_t$, which can be invested to earn interest; delaying forgoes that interest and leaves the payoff exposed to a stock price increase, so when $S_t$ is sufficiently low the interest benefit outweighs the remaining time value and exercise becomes optimal. The exercise boundary is the stock price at which the two terms in the maximum are equal.

## American options and optimal stopping: worked example and boundary cases

Consider a one-step tree with $S_0=100$, $u=1.2$, $d=0.9$, $r=5$ percent, and an American put with strike $K=110$. The risk-neutral probability is $q=(1.05-0.9)/(1.2-0.9)=0.5$. The continuation value is
$$\frac{0.5\max(110-120,0)+0.5\max(110-90,0)}{1.05}=9.52\text{ dollars},$$
while immediate exercise pays $110-100=10.00$ dollars. Because $10>9.52$, the holder exercises immediately and the American put value is 10.00 dollars, strictly above its continuation value. If the strike were instead 100, immediate exercise would pay zero while continuation would be positive, so the option would be held. For an American call with the same tree and $K=100$, immediate exercise pays 0 at time zero and continuation equals the European call price; the call is never exercised early on a non-dividend-paying stock.

## Counterexample and common pitfalls

The claim that an American option is always strictly more valuable than an otherwise identical European option is false. For a call on a non-dividend-paying stock with positive interest rates, early exercise is never optimal, so the American call value equals the European call value exactly rather than exceeding it. For example, in a one-step tree with $S_0=100$, $K=100$, $u=1.2$, $d=0.9$ and $r=5$ percent, immediate exercise at the root pays zero and holding the call produces the same value as the European call. The example satisfies all hypotheses of the early-exercise theorem and shows why the strict inequality fails for calls.

### Common mistake

A common misconception is that an American option should be valued as $\max(\text{European price},\text{intrinsic value})$ at time zero only. On a multi-step tree the holder can exercise at intermediate dates, so backward induction must apply the maximum at every node, not just at the root. Another error is to exercise a call early on a non-dividend-paying stock to lock in a gain, which sacrifices the time value of delaying the strike payment and retaining downside protection. For puts, early exercise is not automatic even when in the money; the comparison of interest earned on the strike against remaining time value and upside potential must be checked node by node.

## Related concepts

This lesson builds on multi-step binomial trees and risk-neutral probability and introduces the optimal stopping formulation. It leads to American option pricing with discrete dividends, free-boundary methods in continuous time, Bermudan swaptions and the valuation of real options with exercise decisions.
