# Herd immunity and critical vaccination threshold

Herd immunity occurs when enough individuals are immune that each infectious case on average infects fewer than one new person. In a homogeneously mixed population the critical immune fraction is $1-1/R_0$. Vaccination must achieve this fraction adjusted for vaccine efficacy, and partial coverage is assessed by the effective reproduction number.

## Model assumptions

For an SIR-type pathogen with basic reproduction number $R_0>1$ in a well-mixed population, let $p\in[0,1]$ be the fraction immune or vaccinated and $e\in[0,1]$ the vaccine efficacy against infection or transmission. The effective reproduction number is $R_e=R_0(1-ep)$ under random mixing and a leaky or all-or-nothing vaccine with constant efficacy. The model ignores waning immunity, booster waning, heterogeneity and vaccine failure types.

## Derivation

### Herd immunity threshold

Without vaccination, an immune fraction $p$ reduces the susceptible fraction to $1-p$. The effective reproduction number is $R_e=R_0(1-p)$. Herd immunity means $R_e<1$, so $R_0(1-p)<1$ and $p>1-\frac{1}{R_0}$. The critical herd immunity threshold is $p_c=1-\frac{1}{R_0}$ for $R_0>1$. This is the same as the critical immune fraction dual to the susceptible threshold $s_c=1/R_0$. For $R_0=2$ the threshold is 0.5; for $R_0=5$ it is 0.8. Higher transmissibility requires a larger immune fraction to interrupt chains of transmission.

## Vaccination coverage and efficacy

If a vaccine has efficacy $e<1$ and coverage $p$, the protected fraction is $ep$ and the effective reproduction number is $R_e=R_0(1-ep)$. To achieve $R_e<1$ requires $1-ep<1/R_0$, so $ep>1-1/R_0$ and the critical coverage is $p_c=\frac{1-1/R_0}{e}$. If this expression exceeds one the target is unattainable with that vaccine and coverage alone; additional measures are needed. Perfect efficacy $e=1$ recovers $p_c=1-1/R_0$. Low efficacy raises required coverage nonlinearly: a vaccine half as effective must cover twice the fraction to reach the same protected share.

## Effective reproduction number after vaccination

For any coverage $p$ and efficacy $e$ the effective reproduction number is $R_e=R_0(1-ep)$. If $R_e>1$ the population is below herd immunity and outbreaks can still grow. If $R_e<1$ transmission is subcritical in expectation. For example with $R_0=3$, coverage $p=0.7$ and efficacy $e=0.8$, the protected fraction is 0.56 and $R_e=3(1-0.56)=1.32>1$, so 70 percent coverage with an 80 percent effective vaccine is insufficient. The formula is linear in coverage because random mixing assumes every contact of an unvaccinated individual has the same probability of being with a protected person.

## Worked example

Take $R_0=4$. The critical herd immunity threshold is $p_c=1-1/4=0.75$, or 75 percent immune. With a vaccine of efficacy $e=0.9$, the required coverage is $p_c^{vac}=(1-1/4)/0.9=0.75/0.9\approx 0.8333$, or 83.33 percent. If actual coverage is $p=0.80$ and efficacy is 0.90, then $R_e=4(1-0.90\cdot 0.80)=4(1-0.72)=4\cdot 0.28=1.12>1$, so outbreaks can still grow. Increasing coverage to 0.85 gives $R_e=4(1-0.765)=4\cdot 0.235=0.94<1$.

## Counterexample and limitations

The formula $p_c=1-1/R_0$ applies to a homogeneous population with perfect lifelong immunity. In real populations contact rates are heterogeneous, so the herd immunity threshold can be lower or higher depending on whether highly connected individuals are vaccinated. If immunity wanes, $R_e$ rises over time even at fixed coverage and the threshold must be recalculated with an immune duration. If the vaccine reduces severity but not susceptibility or transmission, it does not contribute to herd immunity in the same way and the formula overstates its effect on $R_e$.

### Common mistake

Students often confuse the critical susceptible fraction $1/R_0$ with the critical immune fraction $1-1/R_0$. Another mistake is to multiply efficacy into the numerator instead of dividing coverage by efficacy; solving $R_0(1-e p)=1$ gives $p=(1-1/R_0)/e$. Finally, they may treat $R_e$ as a fixed property of the pathogen rather than a state-dependent quantity that changes with coverage and behavior.

## Related concepts

This lesson builds on $R_0$ and the SIR threshold. It connects to vaccination policy, final-size relations and structured transmission models.
