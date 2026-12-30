# Habitat loss and extinction debt in metapopulations

Destroying habitat removes both occupied and empty patches and reduces the fraction available for colonization. In the Levins model permanent habitat loss lowers equilibrium occupancy and creates a critical destruction threshold beyond which the metapopulation goes extinct. Even below the threshold the approach to the new equilibrium takes time, so a population can persist temporarily after losing habitat while committed to eventual decline, a phenomenon called extinction debt.

## Model assumptions

Extend the Levins model by letting a fraction $h\in[0,1)$ of the original landscape be permanently unavailable for breeding. Available habitat fraction is $1-h$. Colonization occurs only within available patches, so empty available patches have fraction $(1-h)-p$ where $p$ is occupancy as a fraction of the original landscape. The model is $\frac{dp}{dt}=cp(1-h-p)-ep$ with $c>0$ and $e>0$. Habitat loss is fixed in time and patches are homogeneous.

## Habitat loss in the Levins model

With habitat fraction $h$ removed, the available empty patches are $(1-h)-p$. Colonization is $cp[(1-h)-p]$ and extinction is $ep$. Therefore $\frac{dp}{dt}=cp(1-h-p)-ep$. Equilibria satisfy $p[c(1-h-p)-e]=0$. Besides extinction $p=0$, a positive equilibrium exists when $c(1-h)>e$ and equals $p^*=1-h-\frac{e}{c}$. The equilibrium occupancy decreases one-for-one with $h$ when extinction and colonization are fixed. Habitat loss acts like a reduction in the effective colonization rate from $c$ to $c(1-h)$ in the low-density growth term.

## Extinction threshold and extinction debt

Positive occupancy requires $1-h-e/c>0$, so the critical habitat loss fraction is $h_c=1-\frac{e}{c}$ for $c>e$. At $h=h_c$ the nonzero equilibrium collides with zero in a transcritical bifurcation; for $h>h_c$ the only nonnegative equilibrium is extinction. If habitat is lost in a single step to some $h<h_c$, the population initially remains and then declines toward the lower $p^*$, creating an extinction debt whose size ranges from zero to the old occupancy $1-e/c$. If additional loss later crosses $h_c$, the debt is realized as regional extinction. Because occupancy declines with $h$ even below threshold, species can appear to persist for many generations in a landscape that can no longer support it indefinitely.

## Derivation

### Relaxation time toward new equilibrium

Near the new positive equilibrium $p^*=1-h-e/c$ write $p=p^*+u$. The derivative of $f(p)=cp(1-h-p)-ep$ is $f'(p)=c(1-h)-2cp-e$. At $p^*$ this becomes $f'(p^*)=c(1-h)-2c(1-h-e/c)-e=-c(1-h)+e=-cp^*$. Thus small deviations decay exponentially as $u(t)\approx u(0)e^{-cp^* t}$ with relaxation time constant $\tau=\frac{1}{cp^*}=\frac{1}{c(1-h)-e}$. As $h$ approaches $h_c$ from below, $p^*\to 0$ and $\tau\to\infty$: recovery slows dramatically near the extinction threshold. The same factor describes how long extinction debt takes to be paid down after a habitat loss event.

## Worked example

Let $c=0.5$ per year and $e=0.2$ per year. The extinction threshold is $h_c=1-0.2/0.5=0.6$, so 60 percent habitat loss is critical. If $h=0.3$, then $p^*=1-0.3-0.2/0.5=0.7-0.4=0.3$, so 30 percent of the original landscape remains occupied. The relaxation time is $\tau=\frac{1}{c p^*}=\frac{1}{0.5\cdot 0.3}=\frac{1}{0.15}\approx 6.67$ years. At $h=0.5$, just below threshold, $p^*=1-0.5-0.4=0.1$ and $\tau=1/(0.5\cdot 0.1)=20$ years, showing the slowing near collapse.

## Counterexample and limitations

The linear dependence of $p^*$ on $h$ is a feature of the simple Levins model; models with patch-area effects or rescue can produce nonlinear thresholds. The equation assumes that destroyed habitat is permanently lost and that the remaining patches are homogeneous in quality. If $h>h_c$, the formula gives $p^*<0$, which is not an equilibrium. Finally, the model treats habitat loss as instantaneous; gradual loss changes the transient trajectory and the debt accumulation but not the final threshold location under constant parameters.

### Common mistake

Students often compute the extinction threshold as $h_c=e/c$ instead of $1-e/c$, which is the empty-patch fraction before destruction rather than the loss fraction that removes all remaining capacity. Another error is to interpret a positive $p^*$ below threshold as permanent safety; the positive equilibrium itself is the long-run state only after debt is paid, while initial occupancy above it declines. Finally, they may ignore the slowing near threshold and underestimate the time to extinction after crossing $h_c$ in a delayed or stochastic model.

## Related concepts

This lesson builds on the Levins metapopulation model. It connects to conservation planning, extinction debt and tipping points in ecological systems.
