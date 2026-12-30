# Screening menus and adverse selection

Adverse selection arises when one side of a market cannot observe quality and the composition of types responds to the terms offered. Screening menus give buyers or insurers a choice of contracts designed to separate types. In insurance and labor markets, self-selection constraints ensure high-risk or high-ability types choose the contract intended for them rather than mimicking another type.

## Expected quality under adverse selection

Suppose a fraction $p$ percent of units are high quality with value $v_H$ and the remaining units are low quality with value $v_L$. A risk-neutral buyer values a random unit at
$$E[v]=\frac{p}{100}v_H+\left(1-\frac{p}{100}\right)v_L.$$
For example with $p=30$, $v_H=200$ and $v_L=80$, the expected value is $0.3(200)+0.7(80)=116$. If sellers withdraw high-quality units when the market price is below 200, the average quality falls, illustrating the lemons feedback loop.

## Screening menus and self-selection

A screening menu offers bundles with prices and quantities or deductibles designed so each type selects its intended bundle. A buyer who values a bundle at $v$ and pays price $p$ receives surplus
$$u=v-p.$$
For example if a high type values a full-coverage bundle at 220 and pays 170, its surplus is 50. Incentive compatibility requires that the high type prefers the high bundle to the low bundle and the low type prefers the low bundle to the high bundle, which is achieved by adjusting deductibles or coverage levels and prices.

## Minimum high-quality fraction for a target value

If the buyer requires expected value at least $T$, the minimum percentage $p$ of high-quality units solves
$$\frac{p}{100}v_H+\left(1-\frac{p}{100}\right)v_L\ge T,$$
so
$$p_{\min}=\frac{100(T-v_L)}{v_H-v_L}$$
rounded up to an integer percentage. For example with $v_H=180$, $v_L=60$ and $T=120$, the threshold is $100(60)/120=50$ percent. At least half the units must be high quality for the buyer's expected value to reach 120. If the market has only 30 percent high-quality units, trade breaks down at that target.

## Definition

In a screening problem with two types $\theta\in\{H,L\}$ and values $v_H\ge v_L$, a menu is a set of contracts $\{(q_k,t_k)\}$ specifying a quantity or coverage $q_k$ and a transfer $t_k$. Type $\theta$ has utility $v_\theta(q)-t$. A menu is incentive compatible if each type prefers its assigned contract to every other contract, and individually rational if each type receives at least its outside option. Adverse selection refers to the dependence of the type distribution among traders on the contract terms offered.

## Derivation

For a linear two-type pool with high fraction $p/100$, expected buyer value is the weighted average of type values. Setting that average equal to a target $T$ and solving for $p$ gives the minimum fraction. For screening with two contracts, write the high type's and low type's incentive constraints:
$$v_H(q_H)-t_H\ge v_H(q_L)-t_L,\qquad v_L(q_L)-t_L\ge v_L(q_H)-t_H.$$
Adding them yields $(v_H-v_L)(q_H-q_L)\ge0$, so any separating menu must give the high type at least as much quantity as the low type. The optimal menu then sets the high type's quantity at its first-best level and lowers the low type's quantity to reduce the information rent needed to keep the high type from mimicking.

## Worked example

An insurer faces applicants with claims cost 500 with probability 40 percent and 100 with probability 60 percent. Expected cost per applicant is $0.4(500)+0.6(100)=260$. If the insurer charges a single premium equal to 260, high-risk applicants cost exactly 500 and low-risk cost 100; low-risk applicants subsidize high-risk ones. A screening menu can offer a high-deductible policy at a lower premium that low-risk types select and a full-coverage policy at a higher premium that high-risk types select, reducing cross-subsidy while maintaining incentive compatibility.

## Counterexample

A single price equal to population average cost can unravel. Suppose high-quality sellers require at least 180 and low-quality sellers require at least 60, while high and low qualities are initially equally likely so buyers are willing to pay the average value 120. If the price is 120, high-quality sellers exit because $120<180$, leaving only low-quality units worth 60. Buyers then will not pay 120, so the market collapses to the low-quality price or disappears entirely.

### Common mistake

Students often compute the buyer's expected value using the high-type fraction but forget to check whether the high type wants to sell at the resulting price, or they ignore the information rent when designing a menu. Screening requires both Bayesian value averaging and incentive compatibility for each type.

## Related concepts

This lesson builds on Bayesian Nash equilibrium. It provides the foundation for Moral hazard and hidden-action contracts.
