# Levins metapopulation patch dynamics

In a fragmented landscape a species occupies some patches and leaves others empty. The Levins model treats the fraction of occupied patches as one state variable: empty patches are colonized at a rate proportional to occupancy and empty space while occupied patches go extinct at a constant per-patch rate. The model predicts a positive equilibrium occupancy when colonization exceeds extinction and regional extinction otherwise.

## Model assumptions

Let $p(t)\in[0,1]$ be the fraction of habitat patches occupied at time $t$. Let $c>0$ be the colonization rate parameter and $e>0$ the extinction rate per occupied patch. The Levins equation is $\frac{dp}{dt}=cp(1-p)-ep$. Patches are identical and well mixed through dispersal, extinctions are independent and there is no rescue effect or explicit patch area. The state space is the closed interval $[0,1]$.

## Derivation

### Levins metapopulation equation

The equation $\frac{dp}{dt}=cp(1-p)-ep$ balances colonization $cp(1-p)$ against extinction $ep$. Colonization requires both an occupied source patch (factor $p$) and an empty target patch (factor $1-p$). Extinction is proportional to occupied patches (factor $p$). Rewriting $\frac{dp}{dt}=p[c(1-p)-e]$ shows that $p=0$ is always an equilibrium and for $c>e$ there is a second equilibrium $p^*=1-e/c$. The per-patch turnover rate in the occupied fraction is $e$ while the maximum colonization rate per unit occupied patch occurs at small $p$. At $p=0$ the derivative is $c-e$, so the empty state is unstable exactly when $c>e$.

## Equilibrium patch occupancy

For $c>e$ the nonzero equilibrium is $p^*=1-\frac{e}{c}=\frac{c-e}{c}$. The empty fraction at equilibrium is $1-p^*=\frac{e}{c}$. Stability follows from $f'(p)=c(1-2p)-e$ evaluated at $p^*$: $f'(p^*)=c(1-2+2e/c)-e=-c+2e-e=-(c-e)<0$, so $p^*$ is locally stable. At $p=0$ the derivative is $c-e>0$, so empty habitat is unstable. If $c\le e$ the only biologically valid equilibrium in $[0,1]$ is $p=0$ and it is globally attracting on $[0,1]$ because $dp/dt=p[c(1-p)-e]\le p(c-e)\le 0$. Increasing colonization rate raises occupancy toward one; increasing extinction lowers it.

## Persistence threshold and turnover

The threshold $c=e$ is a transcritical bifurcation where the nonzero equilibrium collides with zero and disappears into the extinction state. At equilibrium the number of colonizations per unit time equals the number of extinctions: $cp^*(1-p^*)=ep^*$. Each occupied patch has mean lifetime $1/e$ and each empty patch is colonized at rate $cp^*$. The net rate of change at an arbitrary occupancy $p$ is $dp/dt=(c-e)p-cp^2$, a logistic form with carrying occupancy $1-e/c$ and effective low-density growth rate $c-e$. A useful conservation interpretation is that the metapopulation persists as a dynamic turnover even though every individual patch may eventually go extinct.

## Worked example

Take $c=0.6$ per year and $e=0.2$ per year. Then $p^*=1-0.2/0.6=2/3\approx 0.6667$, so about 66.67 percent of patches are occupied and 33.33 percent are empty. At $p=0.4$ the rate is $dp/dt=0.6\cdot 0.4\cdot 0.6-0.2\cdot 0.4=0.144-0.08=0.064$ per year, so occupancy increases toward $2/3$. If habitat management reduces $c$ to 0.15 while $e=0.2$, then $c<e$ and occupancy declines to zero because $dp/dt\le 0$ for all $p\in[0,1]$.

## Counterexample and limitations

The Levins model assumes an infinite number of identical patches, so it cannot describe extinction when only a few patches exist; a finite-patch stochastic model is needed there. It also ignores the rescue effect, spatial correlation and patch area heterogeneity. Setting $p^*=1-e/c$ with $c<e$ gives a negative fraction, which is not a biological equilibrium. Finally, the model ignores the Allee effect in colonization: at very low occupancy, a threshold below which colonization fails can produce an extinction threshold even when $c>e$ in the linear model.

### Common mistake

Students often interpret $p^*$ as the probability that a specific patch is occupied forever rather than a snapshot fraction in a turnover equilibrium. In the deterministic model a particular patch identity is not tracked; only the ensemble fraction is. Another error is to call $c$ the number of patches colonized per year; $c$ has units per time and is multiplied by $p(1-p)$. Finally, they may think $c=e$ gives $p=1/2$, but that follows only from a particular form; here $c=e$ gives $p^*=0$.

## Related concepts

This lesson builds on logistic-type quadratic dynamics. It leads to habitat destruction, extinction debt and spatial metapopulation extensions.
