# Holling Type I, II and III functional responses

A predator's feeding rate depends on prey density. Holling classified three phenomenological responses: a linear Type I rise, a saturating Type II curve with handling time and a sigmoidal Type III curve caused by prey switching or learning. These response functions enter predator-prey models and change whether predation is stabilizing or destabilizing.

## Model assumptions

Let $R\ge 0$ be prey density and $f(R)$ the feeding rate per predator per unit time. Type I is $f(R)=aR$, Type II is $f(R)=aR/(1+ahR)$ with attack rate $a>0$ and handling time $h>0$, and Type III is $f(R)=aR^2/(1+ahR^2)$. The parameters are constant, predators are identical and no predator interference is modeled.

## Holling Type I linear response

In a Type I response the predator searches at constant rate and spends no time handling prey, so encounters are proportional to prey density: $f(R)=aR$. The function passes through the origin, has constant slope $a$ and grows without bound as $R\to\infty$. In practice a Type I curve applies only over a limited density range until satiation or handling becomes limiting. In a predator-prey model the linear term is mathematically convenient because the Lotka-Volterra equations stay bilinear. Increasing attack rate $a$ raises consumption proportionally at every prey density.

## Derivation

### Holling Type II saturating response

A Type II predator divides time between searching and handling prey. The encounter rate is $aR$, so the fraction of time searching is $1/(1+ahR)$ and feeding rate is $f(R)=\frac{aR}{1+ahR}$. At low prey density $f(R)\approx aR$; as $R\to\infty$ the rate approaches the ceiling $1/h$. The half-saturation prey density is $R_{1/2}=1/(ah)$, where $f(R_{1/2})=1/(2h)$. The curve has positive slope everywhere but the slope decreases, so the response is concave. In predator-prey models the saturation can destabilize the equilibrium by weakening top-down control at high prey density.

## Holling Type III sigmoidal response

A Type III response is sigmoidal: $f(R)=\frac{aR^2}{1+ahR^2}$. Near zero the rate grows quadratically, which represents learning or switching to a prey species that is initially rare. The half-saturation density satisfies $R^2=1/(ah)$, so $R_{1/2}=1/\sqrt{ah}$, and the maximum is again $1/h$. An inflection point occurs where the curve changes from convex to concave. In a predator-prey model the low-density flattening provides prey refuge at very low density and can stabilize coexistence or produce two alternative stable states depending on parameters.

## Worked example

Take $a=2$ per predator per time and $h=0.5$ time per prey. At prey density $R=4$, Type I gives $f=2\cdot 4=8$ prey per predator per time. Type II gives $f=\frac{2\cdot 4}{1+2\cdot 0.5\cdot 4}=\frac{8}{5}=1.6$. Type III gives $f=\frac{2\cdot 16}{1+2\cdot 0.5\cdot 16}=\frac{32}{17}\approx 1.88$. The Type II half-saturation is $R_{1/2}=1/(2\cdot 0.5)=1$, while Type III has $R_{1/2}=1/\sqrt{1}=1$. The shared asymptotic maximum is $1/h=2$ prey per time.

## Counterexample and limitations

A linear Type I response cannot remain valid at high prey density because an unbounded feeding rate violates digestion and handling limits. The Type II formula with $h=0$ reduces to Type I but skipping the denominator when $h>0$ overestimates consumption. Type III models are sometimes written with exponent $q>2$ as $aR^q/(1+ahR^q)$; using $R^2$ when data show a different exponent changes the half-saturation and the stability threshold. Finally, none of the three responses includes predator interference or prey defense switching, so they are phenomenological.

### Common mistake

Students often confuse handling time $h$ with the inverse maximal rate and report $h$ rather than $1/h$ as the ceiling. They also assume Type II and Type III have the same half-saturation; Type II gives $1/(ah)$ while Type III gives $1/\sqrt{ah}$. Another mistake is to think a Type III curve is always stabilizing; depending on parameters it can create bistability or destabilize the coexistence equilibrium.

## Related concepts

This lesson builds on Lotka-Volterra predator-prey dynamics. It leads to the Rosenzweig-MacArthur model, the paradox of enrichment and the spruce budworm model.
