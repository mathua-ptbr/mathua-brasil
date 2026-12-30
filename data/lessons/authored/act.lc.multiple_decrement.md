# Multiple-decrement models and associated single decrements

Multiple-decrement models track competing exits such as death, withdrawal and retirement in a single table. Each exit has its own multiple-decrement probability and force, and the associated single-decrement table isolates what an exit would look like if all other decrements were removed. Constant-force assumptions provide exact closed-form relations between the multiple-decrement and associated single-decrement probabilities.

## Multiple decrement probability under constant forces

In a multiple-decrement model with decrements indexed by $j$, the total survival probability over a year is $p^{(\tau)}=\exp(-\sum_j\int_0^1\mu_j(x+s)\,ds)$. If each force $\mu_j$ is constant over the year, total survival is $\prod_j(1-q'_j)$ where $q'_j=1-e^{-\mu_j}$ is the associated single-decrement probability. The probability of decrement $i$ during the year is $q_i^{(\tau)}=\int_0^1 e^{-Ms}\mu_i\,ds=\frac{\mu_i}{M}(1-e^{-M})$ with $M=\sum_j\mu_j$, because the decrement occurs only among those who have survived all other decrements up to that instant. For two decrements with $q'_d=0.20$ and $q'_w=0.10$, $\mu_d=0.223144$, $\mu_w=0.105361$, $M=0.328504$, total survival is 0.72, and the multiple-decrement death probability is $(0.223144/0.328504)(0.28)=0.190196$.

## Associated single decrement from multiple decrements

Given multiple-decrement probabilities $q_d^{(\tau)}$ and $q_w^{(\tau)}$ from a table, associated single-decrement probabilities are recovered under constant forces. Total decrement probability is $q^{(\tau)}=q_d^{(\tau)}+q_w^{(\tau)}$ and total survival is $1-q^{(\tau)}$ when the table is annual. Since $q_i^{(\tau)}/q^{(\tau)}=\mu_i/M$ and $e^{-M}=1-q^{(\tau)}$, we get $e^{-\mu_i}=(e^{-M})^{q_i^{(\tau)}/q^{(\tau)}}=(1-q^{(\tau)})^{q_i^{(\tau)}/q^{(\tau)}}$, hence $q'_i=1-(1-q^{(\tau)})^{q_i^{(\tau)}/q^{(\tau)}}$. With $q_d^{(\tau)}=0.20$ and $q_w^{(\tau)}=0.10$, $q^{(\tau)}=0.30$, so $q'_d=1-0.70^{0.20/0.30}=1-0.70^{2/3}=0.211626$. The associated decrement is larger than the multiple-decrement probability because with withdrawal removed more people remain exposed to death.

## One-year term insurance net premium in multiple decrement model

Multiple-decrement probabilities feed directly into insurance values. For example, a one-year term insurance paying $B$ at year end on death uses the multiple-decrement death probability $q_d^{(\tau)}$ rather than the associated $q'_d$, because the policy pays only if the life remains in force until death. The net single premium is $B v q_d^{(\tau)}$. With $B=100{,}000$, $q'_d=0.20$, $q'_w=0.10$ and $i=0.05$, the multiple-decrement death probability is $q_d^{(\tau)}=( \mu_d/M)(1-e^{-M})=0.190196$, so the net single premium is $100{,}000(20/21)(0.190196)=18{,}113.91$. Using $q'_d=0.20$ instead would overstate the premium by granting coverage as if withdrawal did not remove lives.

## Definition and notation

A multiple-decrement model with decrement set $\tau=\{1,\dots,k\}$ has forces $\mu_j(x+s)\ge0$ and total force $\mu^{(\tau)}=\sum_j\mu_j$. Total survival over one year is $p^{(\tau)}=\exp(-\int_0^1\mu^{(\tau)}(x+s)\,ds)$, and the multiple-decrement probability for cause $i$ is $q_i^{(\tau)}=\int_0^1 {}_s p^{(\tau)}\mu_i(x+s)\,ds$. The associated single-decrement probability for cause $i$ under constant force is $q'_i=1-e^{-\int_0^1\mu_i(x+s)ds}$. The associated single-decrement table removes all causes other than $i$.

## Assumptions and scope

- The decrements are mutually exclusive and exhaustive causes of exit from the active state.
- The forces $\mu_i$ are nonnegative and independent in the sense of a competing-risk hazard model; the occurrence of one cause removes the life from exposure to others.
- Constant-force formulas assume each $\mu_i$ is constant over the single year being converted.
- An annual multiple-decrement table satisfies $0\le q_i^{(\tau)}\le1$ and $\sum_iq_i^{(\tau)}\le1$ so that $p^{(\tau)}=1-\sum_iq_i^{(\tau)}\ge0$.

## Derivation

With constant forces $\mu_j$, total survival to time $s$ is $e^{-Ms}$ where $M=\sum_j\mu_j$. The probability of decrement $i$ during the year is the integral over the density of survival to $s$ times the cause-specific hazard $\mu_i$: $q_i^{(\tau)}=\int_0^1e^{-Ms}\mu_i\,ds=(\mu_i/M)(1-e^{-M})$. Total survival is $p^{(\tau)}=e^{-M}=1-\sum_iq_i^{(\tau)}$. Dividing the cause probability by total decrement probability gives $q_i^{(\tau)}/(1-p^{(\tau)})=\mu_i/M$, so $\mu_i=M q_i^{(\tau)}/(1-p^{(\tau)})$ and $q'_i=1-e^{-\mu_i}=1-(p^{(\tau)})^{q_i^{(\tau)}/(1-p^{(\tau)})}$. With two decrements this gives the associated formula in terms of $q_d^{(\tau)}$ and $q_w^{(\tau)}$.

## Worked example

Take associated single-decrement probabilities $q'_d=0.20$ for death and $q'_w=0.10$ for withdrawal. Then $\mu_d=-\ln(0.80)=0.223144$, $\mu_w=-\ln(0.90)=0.105361$ and $M=0.328504$. Total survival is $e^{-M}=0.720000=0.80(0.90)$. The multiple-decrement death probability is $(\mu_d/M)(1-0.72)=(0.223144/0.328504)(0.28)=0.190196$, and the multiple-decrement withdrawal probability is $(\mu_w/M)(0.28)=0.089804$, so their sum is 0.28. Conversely, given the multiple-decrement table $q_d^{(\tau)}=0.190196$ and $q_w^{(\tau)}=0.089804$ with total $q^{(\tau)}=0.28$, the associated death probability is $q'_d=1-0.72^{0.190196/0.28}=1-0.72^{0.679271}=1-0.800000=0.200000$, recovering the starting value.

## Counterexample

Treating a multiple-decrement probability as an associated single-decrement probability overstates insurance premiums. In the example with $q_d^{(\tau)}=0.190196$ and $q_w^{(\tau)}=0.089804$, using $q_d^{(\tau)}$ directly as $q'_d$ would leave death probability at 0.190196 when the true associated death probability is 0.200000. The other direction fails too: using $q'_d=0.20$ directly in a one-year insurance premium for a contract where withdrawal is allowed overstates the death claim probability because some policyholders withdraw before they can die. Another failure is assuming the forces are additive in probability rather than in hazard; $q^{(\tau)}\ne q'_d+q'_w$ in general, as $0.28\ne0.20+0.10$ in the example.

## Common mistake

A common error is to add or subtract probabilities from different tables, for example plugging $q'_d=0.20$ and $q'_w=0.10$ into a premium calculation as if the multiple-decrement death probability were 0.20. The correct multiple-decrement value 0.190196 is smaller because some deaths are preempted by withdrawal. Another frequent mistake is to forget the exponent ratio when converting a multiple-decrement table to associated single decrements; writing $q'_d=1-p^{(\tau)}\,q_d^{(\tau)}/q^{(\tau)}$ or using a linear proportion ignores the exponential survival relation. Finally, constant-force formulas apply to annual probabilities only when the forces are actually constant over the year.

## Related concepts

This lesson builds on Force of mortality and hazard integration and Term, pure endowment and endowment insurances. It supports later risk aggregation and capital applications in the domain.
