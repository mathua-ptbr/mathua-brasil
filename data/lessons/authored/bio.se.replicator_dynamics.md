# Replicator equation for evolutionary games

The replicator equation describes how the frequencies of strategies in a population change when individuals reproduce at rates determined by payoffs from encounters. It is the continuous-time analogue of selection in a well-mixed population. For two strategies the dynamics reduce to a one-dimensional equation whose equilibria and stability can be read directly from a payoff matrix.

## Model assumptions

Consider an infinite well-mixed population with two pure strategies 1 and 2 and frequencies $x$ and $1-x$. Encounters between individuals yield payoffs given by a symmetric $2\times 2$ matrix $A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$ where entry $a_{ij}$ is the payoff to strategy $i$ against strategy $j$. Expected payoffs are $f_1=ax+b(1-x)$ and $f_2=cx+d(1-x)$, and average payoff is $\bar f=x f_1+(1-x)f_2$. The replicator equation is $\dot x=x(f_1-\bar f)=x(1-x)(f_1-f_2)$. Replication is asexual, payoffs translate directly into growth rates, population size is regulated implicitly and players do not change strategy during their lifetime.

## Derivation

### Replicator equation for two strategies

With two strategies the replicator equation simplifies because $f_1-\bar f=(1-x)(f_1-f_2)$ and $f_2-\bar f=-x(f_1-f_2)$. Therefore $\dot x=x(1-x)(f_1-f_2)$. Substituting payoffs gives $f_1-f_2=(a-b-c+d)x+(b-d)$. Thus $\dot x=x(1-x)[(a-b-c+d)x+(b-d)]$. Equilibrium points occur at the boundaries $x=0$ and $x=1$ and at an interior point where $f_1-f_2=0$. The sign of $\dot x$ in each interval determines whether strategy 1 grows or declines. If $a-b-c+d>0$ the payoff difference increases with $x$, so the replicator has positive frequency dependence; if the coefficient is negative it has negative frequency dependence.

## Interior mixed equilibrium

Set $f_1-f_2=0$ with $0<x<1$. This gives $(a-b-c+d)x+(b-d)=0$ and therefore $x^*=\frac{d-b}{a-b-c+d}$ provided the denominator is nonzero. An interior equilibrium is biologically meaningful only if $0<x^*<1$. Stability from the one-dimensional flow is determined by the sign of the derivative at $x^*$. Since $x^*(1-x^*)>0$, the local derivative of $\dot x$ at $x^*$ has the same sign as $a-b-c+d$. Thus $x^*$ is stable when $a-b-c+d<0$ (negative frequency dependence or anti-coordination) and unstable when $a-b-c+d>0$ (positive frequency dependence or coordination). If the denominator is zero and $b=d$, every point is an equilibrium; if denominator zero and $b\ne d$, no interior equilibrium exists.

## Payoff difference and growth rate

The evolutionary success of strategy 1 is driven by the payoff difference $\Delta f=f_1-f_2$. Its value at frequency $x$ is $\Delta f=(a-b-c+d)x+(b-d)$. At the boundaries $x=0$ and $x=1$ the replicator growth rate vanishes because of the $x(1-x)$ prefactor even if $\Delta f\ne0$; stability of a boundary is determined by whether a rare mutant has positive growth. For example strategy 1 invades when rare if $\Delta f(0)=b-d>0$, that is $b>d$. The actual rate of change is $\dot x=x(1-x)\Delta f$, not $\Delta f$ alone. In a symmetric coordination game with $a>c$ and $d>b$, both pure states can be stable and the interior equilibrium is unstable, giving bistability.

## Worked example

Take payoff matrix $\begin{pmatrix}1&4\\2&3\end{pmatrix}$ and current frequency $x=0.4$. Then $f_1=1\cdot 0.4+4\cdot 0.6=0.4+2.4=2.8$ and $f_2=2\cdot 0.4+3\cdot 0.6=0.8+1.8=2.6$, so payoff difference is $f_1-f_2=0.2$. The growth rate is $\dot x=x(1-x)(f_1-f_2)=0.4\cdot 0.6\cdot 0.2=0.048$. The interior equilibrium solves $a-b-c+d=1-4-2+3=-2$ and $d-b=3-4=-1$, so $x^*=(-1)/(-2)=0.5$. Because $a-b-c+d=-2<0$ the interior equilibrium is stable: for $x<0.5$ the payoff difference is positive and $x$ increases, while for $x>0.5$ it decreases.

## Counterexample and limitations

The replicator equation assumes a well-mixed infinite population and payoffs that are linear in opponent frequencies. It ignores finite-population drift, spatial structure and nonlinear or frequency-dependent payoffs from multi-player interactions. In a finite population, a stable mixed equilibrium is only a deterministic approximation; drift can fix one strategy. If the population is not well mixed, spatial assortment can favor cooperation even when the mean-field replicator predicts its extinction. Finally, the equation treats payoffs as directly proportional to reproductive rate; if payoff-to-fitness mapping is nonlinear or saturating, the dynamics change.

### Common mistake

Students often write the replicator equation as $\dot x=f_1-f_2$ and forget the factor $x(1-x)$, which is essential for boundary equilibria and for stability. Another mistake is to formulate equilibrium as $d-b$ instead of $d-b$ divided by $a-b-c+d$. Finally, they may misclassify stability by checking $f_1-f_2$ only at boundaries; the sign of $a-b-c+d$ at the interior equilibrium determines stability.

## Related concepts

This lesson builds on natural selection and matrix algebra. It leads to evolutionarily stable strategies, hawk-dove games and multiplayer social evolution.
