# Reputation building under incomplete information

Reputation models explain why a firm or player may sacrifice short-run payoff to preserve a tough or capable image when opponents are uncertain about its type. Incomplete information creates a small probability of a committed type, and normal types may mimic that type to influence future beliefs. Reputation can deter entry, sustain cooperation or secure better contract terms until finite-horizon unraveling limits its value.

## Reputation survival across periods

If a reputation is preserved independently each period with probability $q$ percent and there are initially $C$ chains, the expected number still preserving the reputation after $n$ periods is
$$C\left(\frac{q}{100}\right)^n.$$
For example with $C=4000$, $q=80$ and $n=2$, the expected number is $4000(0.8)^2=2560$. When $q$ is fixed and periods are independent, survival decays geometrically and the marginal effect of another period shrinks proportionally.

## Mimicry gains across early periods

A normal type may mimic a tough type for several early periods to earn a deterrence payoff instead of the payoff from being perceived as soft. If mimicry earns $d$ per period instead of $e$ for $k$ periods, the total gain is
$$k(d-e).$$
For example with $k=4$, $d=35$ and $e=20$, the total gain is $4(15)=60$. The normal type trades this gain against the risk of revealing its type or against future obligations that mimicry may create.

## Expected value of reputation investment

If investing in reputation costs $C$ and yields a deterrence benefit $B$ with probability $q$ percent, the expected net value is
$$E[\text{net}]=\frac{q}{100}B-C.$$
For example with $q=40$, $B=500$ and $C=150$, the expected net value is $0.4(500)-150=50$, so the investment pays. If the cost rises to 250, the net value becomes $-50$ and the firm should not invest. Reputation is valuable when the probability-weighted benefit exceeds the cost.

## Definition

A reputation game with incomplete information has a long-lived player who may be a commitment type that always plays a tough action or a normal type that maximizes discounted payoff, with a small prior probability of the commitment type. Short-lived opponents observe past actions and form beliefs about the type. A reputation strategy for the normal type specifies actions at each history, and beliefs are updated by Bayes' rule. In finite-horizon chain-store games, backwards induction implies that the normal type eventually mimics the tough type until the last period.

## Derivation

Suppose a normal-type incumbent faces a short-lived entrant each period. If the incumbent accommodates, it reveals itself as normal and earns the accommodation payoff $e$ in all remaining periods. If it fights in early periods, entrants update toward the tough type and stay out, giving the incumbent deterrence payoff $d>e$. Over $k$ early periods the cumulative mimicry gain is $k(d-e)$ before the final-period unraveling forces accommodation. For reputation investment with probabilistic success $q/100$, expected net value is linear in $q$ and the investment threshold is $B q/100\ge C$.

## Worked example

A chain store operates for $T=3$ periods against successive entrants. A normal incumbent earns 30 per period when entrants stay out and 12 per period when they enter. By mimicking a tough type in the first 2 periods it keeps entrants out and gains $2(30-12)=36$ relative to accommodating immediately. If building that reputation requires a commitment cost $C=25$, the net gain is $36-25=11$, so reputation building is worthwhile. In a longer horizon the gain scales with the number of early periods while the final period still unravels.

## Counterexample

Reputation has no value in the final period if opponents know the game ends and the commitment type has measure zero by then. Backward induction on the last period makes the normal type accommodate, which destroys the signal value of toughness in the penultimate period, and in a purely finite game without persistent commitment types the unraveling can eliminate reputation completely. Reputation also fails to deter if entrants are sufficiently patient and can test the firm repeatedly.

### Common mistake

Students sometimes count deterrence benefit in every period including those after the type is revealed, or ignore the cost of mimicry. Separate the periods in which reputation changes beliefs from periods after revelation, and compare the expected benefit with the explicit investment cost.

## Related concepts

This lesson builds on Perfect Bayesian equilibrium and belief updating and Finitely repeated games and unraveling.
