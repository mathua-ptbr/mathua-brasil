# Harvesting, maximum sustainable yield and saddle-node tipping

Sustainable harvesting removes individuals at a rate the population can replace. A logistic stock has a maximum sustainable yield at intermediate biomass, and harvesting above that maximum destroys both positive equilibria in a saddle-node bifurcation. This lesson derives the yield curve, equilibrium biomass under constant harvest and the effort that achieves maximum yield.

## Model assumptions

Use the logistic stock $dN/dt = rN(1-N/K)$ with $r>0$ and $K>0$. Constant-yield harvest removes $H \ge 0$ individuals per unit time, giving $dN/dt = rN(1-N/K)-H$. Constant-effort harvest removes $qEN$ where $q>0$ is catchability and $E \ge 0$ is effort. The population is closed and no age structure or stochasticity is modeled.

## Constant-yield harvest and equilibrium equation

With constant harvest the model is $dN/dt = rN(1-N/K)-H$. Equilibria satisfy $\frac{r}{K}N^2 - rN + H = 0$ after multiplying by $-K$. The discriminant is $r^2 - 4rH/K = r^2(1-4H/(rK))$. Positive equilibria exist when $0 \le H < rK/4$. The larger root is $N_+ = \frac{K}{2}\left(1+\sqrt{1-\frac{4H}{rK}}\right)$ and the smaller root is $N_- = \frac{K}{2}\left(1-\sqrt{1-\frac{4H}{rK}}\right)$. At $H=0$ the roots are $K$ and 0. The upper equilibrium is stable and the lower one is unstable because the quadratic opens downward in the growth direction.

## Derivation

### Maximum sustainable yield

The yield $H(N)=rN(1-N/K)$ is a downward parabola in $N$ with maximum at $N=K/2$. Substituting gives $MSY = r\frac{K}{2}\left(1-\frac{1}{2}\right)=rK/4$. This is the largest constant harvest compatible with a positive equilibrium. At $H=MSY$ the two equilibria merge at $N=K/2$. For $0<H<MSY$ there are two positive equilibria and the stable one lies above $K/2$. Harvesting at $MSY$ leaves no buffer: any environmental fluctuation or delay that pushes the stock below $K/2$ causes decline because the unstable root coincides with the stable root at the bifurcation.

## Saddle-node tipping and effort

Equilibria satisfy $rN(1-N/K)=H$. At the critical harvest $H_c=rK/4$ the two positive roots coalesce and disappear. This is a saddle-node bifurcation: for $H>H_c$, $dN/dt<0$ for all $N\ge 0$ and the stock collapses to zero. In the Schaefer effort model harvest is $qEN$ and equilibrium satisfies $rN(1-N/K)=qEN$. The nonzero equilibrium is $N^*=K(1-qE/r)$ when $qE<r$. Yield is $Y(E)=qE K(1-qE/r)$, a parabola maximized when $qE=r/2$, so $E_{MSY}=r/(2q)$. Effort above $2E_{MSY}$ crosses into the unstable branch and drives stock to zero.

## Worked example

Let $r=0.5$ per year and $K=1000$. Then $MSY=rK/4=0.5\cdot 1000/4=125$ individuals per year. If harvest is 75 percent of MSY, then $H=93.75$ and $4H/(rK)=375/500=0.75$, so $N_+=500(1+\sqrt{0.25})=500(1.5)=750$. The lower unstable equilibrium is $N_-=500(0.5)=250$. With catchability $q=0.01$ per unit effort, the effort at maximum yield is $E_{MSY}=r/(2q)=0.5/(0.02)=25$ effort units.

## Counterexample and limitations

The quadratic analysis breaks down if harvest is proportional to $N$ rather than constant, because then $N=0$ remains an equilibrium and collapse is asymptotic rather than a saddle-node at a positive stock. It also assumes $r$ and $K$ are known and constant; in a stochastic environment the effective safe harvest is below $MSY$. Applying $N_+=K/2(1+\sqrt{1-4H/(rK)})$ with $H>rK/4$ produces a square root of a negative number, which signals extinction rather than a complex equilibrium.

### Common mistake

Students often report $MSY=rK/2$ by substituting $N=K$ or by differentiating with respect to the wrong variable. Another mistake is to believe the lower equilibrium $N_-$ is a refuge; it is unstable, so a stock pushed below it continues to collapse. Finally, confusing constant-yield harvest with constant-effort harvest leads to the wrong effort formula: constant effort gives $N^*=K(1-qE/r)$ while constant yield solves a quadratic in $N$.

## Related concepts

This lesson builds on logistic growth and one-dimensional bifurcations. It leads to spruce budworm outbreaks, harvest management and the Allee effect.
