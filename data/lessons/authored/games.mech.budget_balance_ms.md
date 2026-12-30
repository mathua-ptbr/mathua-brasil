# Myerson-Satterthwaite bilateral trade impossibility

Myerson and Satterthwaite proved that no mechanism can simultaneously achieve efficient bilateral trade, incentive compatibility, individual rationality and budget balance when both buyer and seller have private information and their value distributions overlap. The theorem identifies a fundamental trade-off in bilateral bargaining and explains why intermediaries may run deficits or why trade is sometimes inefficient. It is a cornerstone of mechanism design impossibility results.

## Gains from trade and bilateral surplus

If a buyer values an object at $b$ and a seller's cost of transferring it is $s$, trade creates total surplus
$$b-s$$
when $b>s$. For example with buyer value 240 and seller cost 150, the total gains from trade are $240-150=90$. Trade is efficient exactly when $b>s$; when $b<s$ transferring the object destroys value. Any feasible trade price must lie between the seller's cost and the buyer's value if both parties are to gain.

## Price, buyer surplus and seller surplus

If trade occurs at price $p$ with $s\le p\le b$, the buyer's surplus is $b-p$ and the seller's surplus is $p-s$. Their sum equals total surplus $b-s$. For example with buyer value 240, seller cost 150 and trade price 190, the buyer receives $240-190=50$ and the seller receives $190-150=40$, summing to 90. Changing the price redistributes surplus but does not change total gains from trade.

## Expected gains under uniform private values

Suppose buyer value $b$ and seller cost $s$ are independent and uniform on $[0,V]$. Efficient trade occurs when $b>s$ and expected gains from trade are
$$E[\max(b-s,0)]=\int_0^V\int_0^b (b-s)\frac{1}{V^2}\,ds\,db=\frac{V}{6}.$$
For example with $V=180$, expected gains from trade are $180/6=30$. The Myerson-Satterthwaite theorem says no incentive-compatible, individually rational, budget-balanced mechanism can realize all positive gains for all type profiles when the distributions overlap with full support. Any mechanism must accept some inefficiency or outside subsidies.

## Definition

In the bilateral trade problem a buyer has private value $b\in[\underline b,\overline b]$ for an object and a seller has private cost $s\in[\underline s,\overline s]$. The value distributions $F_b$ and $F_s$ have positive densities on overlapping intervals. A direct mechanism specifies a trade probability $q(b,s)\in[0,1]$ and payments $t_b(b,s),t_s(b,s)$ satisfying budget balance $t_b+t_s\le0$ (or equality), individual rationality and incentive compatibility. The Myerson-Satterthwaite theorem states that if the distributions overlap with full support and have no atoms, no such mechanism can achieve efficient trade $q(b,s)=1$ whenever $b>s$ while balancing the budget and respecting individual rationality.

## Derivation

Integrating total gains over the triangle $b>s$ for independent uniforms on $[0,V]$ gives
$$E[(b-s)^+]=2\int_{0<s<b<V}(b-s)\frac{1}{V^2}\,ds\,db=\frac{2}{V^2}\int_0^V\frac{b^2}{2}\,db=\frac{1}{V^2}\cdot\frac{V^3}{3}=\frac{V}{6}.$$
For the impossibility, incentive compatibility and the envelope condition link each type's interim utility to the allocation probability $q$: increasing trade for some types forces information rents to both sides. Budget balance requires payments to cover those rents from realized surplus. Myerson and Satterthwaite calculate that for overlapping supports the minimal subsidy needed to achieve efficient trade is strictly positive at some profiles or that requiring budget balance forces $q=0$ on a set of positive measure where $b>s$, so full efficiency is impossible.

## Worked example

A buyer's value is uniform on $[0,120]$ and a seller's cost is independent uniform on $[0,120]$. Expected gains from trade are $120/6=20$. If trade occurred at a fixed price $p$, trade would happen only when $b\ge p\ge s$, which excludes profitable trades with $b>s$ on one side of $p$, so fixed-price trade is not always efficient. A direct mechanism might choose a trade probability and payments to extract information, but the impossibility theorem shows it cannot realize all positive gains whenever $b>s$ while remaining budget balanced and incentive compatible for all types.

## Counterexample

If the distributions do not overlap, efficiency with budget balance can be possible. Suppose the buyer's value is uniform on $[100,200]$ and the seller's cost is uniform on $[0,50]$, so $b>s$ for every type profile. Then a constant price $p=75$ lies strictly between all seller costs and all buyer values, inducing efficient trade with budget balance and voluntary participation. The impossibility requires overlapping supports where low buyer values and high seller costs make trade inefficient, forcing the mechanism to screen types.

### Common mistake

Students sometimes state Myerson-Satterthwaite as saying no trade is possible or that no mechanism exists at all. It says no mechanism is simultaneously efficient, incentive compatible, individually rational and budget balanced for all types when supports overlap; trade can still occur, and mechanisms can be efficient if one of those conditions is relaxed or supported by subsidies.

## Related concepts

This lesson builds on Virtual valuations and Myerson optimal auctions and Vickrey-Clarke-Groves mechanisms.
