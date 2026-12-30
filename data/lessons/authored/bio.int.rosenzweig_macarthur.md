# Rosenzweig-MacArthur limit cycles and enrichment paradox

Replacing linear predation in Lotka-Volterra by a saturating Holling Type II response gives the Rosenzweig-MacArthur model. The interior equilibrium can lose stability through a Hopf bifurcation when carrying capacity becomes large, producing a stable limit cycle. This counterintuitive destabilization by enrichment is called the paradox of enrichment.

## Model assumptions

The model has prey density $N\ge 0$ with logistic growth $rN(1-N/K)$ and predator density $P\ge 0$ with functional response $f(N)=aN/(1+ahN)$. The equations are $\dot N=rN(1-N/K)-f(N)P$ and $\dot P=e f(N)P-mP$, where $e>0$ is conversion efficiency and $m>0$ is predator mortality. Parameters $a,h,r,K>0$ are constant and the system is well mixed.

## Rosenzweig-MacArthur equations and interior equilibrium

At a positive predator equilibrium $\dot P=0$ gives $e f(N^*)=m$, so $\frac{eaN^*}{1+ahN^*}=m$. Solving gives $N^*=\frac{m}{a(e-mh)}$, which is positive only when $e>mh$. At $\dot N=0$ the predator equilibrium is $P^*=\frac{rN^*(1-N^*/K)}{f(N^*)}$. Since $f(N^*)=m/e$ at the zero-growth prey point, this becomes $P^*=\frac{er}{m}N^*(1-N^*/K)$. A positive interior equilibrium requires $0<N^*<K$, which places an upper bound $K>N^*$ for coexistence.

## Derivation

### Stability and the Hopf bifurcation

The Jacobian at $(N^*,P^*)$ has entries $J_{11}=r(1-2N^*/K)-P^*f'(N^*)$, $J_{12}=-f(N^*)=-m/e$, $J_{21}=eP^*f'(N^*)$ and $J_{22}=e f(N^*)-m=0$. Its determinant is $D=-J_{12}J_{21}=mP^*f'(N^*)>0$, so stability hinges on the trace $T=J_{11}$. Write $x=ahN^*$. Since $f'(N^*)=f(N^*)/[N^*(1+x)]$ and $P^*=rN^*(1-N^*/K)/f(N^*)$, the trace becomes $T=r(1-2N^*/K)-r(1-N^*/K)/(1+x)$. Setting $T=0$ and multiplying by $1+x$ gives $x=(1+2x)N^*/K$, hence $K_H=N^*(2+1/x)=2N^*+\frac{1}{ah}$. For $K<K_H$ the equilibrium is locally stable, at $K=K_H$ a pair of purely imaginary eigenvalues signals a Hopf bifurcation and for $K>K_H$ a stable limit cycle surrounds the unstable equilibrium.

## Paradox of enrichment

The paradox of enrichment states that increasing carrying capacity $K$ can destabilize a predator-prey equilibrium even though more food is available. In the model the critical value $K_H=2N^*+\frac{1}{ah}$ marks where enrichment triggers the Hopf bifurcation. Enlarging $K$ beyond $K_H$ does not remove coexistence but replaces the steady state with large-amplitude limit cycles whose troughs can approach zero prey, increasing extinction risk in stochastic environments. The mechanism is that saturating predation cannot keep pace with rapid prey growth at high carrying capacity, allowing prey outbreaks that overshoot and then crash under predator pressure. The paradox is a mathematical warning that richer resource supply need not imply a more stable community.

## Worked example

Take $a=2$, $h=0.2$, $e=0.8$, $m=0.1$ and $r=0.5$. Then $e-mh=0.8-0.02=0.78$ and $N^*=0.1/(2\cdot 0.78)\approx 0.0641$. The Hopf threshold is $K_H=2N^*+1/(ah)\approx 0.1282+2.5=2.6282$. If $K=1$, then $K<K_H$ and the interior equilibrium is locally stable. If $K=4$, then $K>K_H$ and the equilibrium is unstable because the Hopf bifurcation has occurred. At $N=0.2$, $P=0.3$ and $K=4$, feeding is $f(0.2)=\frac{2\cdot 0.2}{1+2\cdot 0.2\cdot 0.2}\approx 0.370$ while logistic prey growth is $0.5\cdot 0.2(1-0.2/4)=0.095$, so predation slightly exceeds recruitment at that point.

## Counterexample and limitations

The paradox depends on the shape of the functional response. With a linear Lotka-Volterra response there is no carrying capacity $K$ in the model and no Hopf destabilization by enrichment. With strong prey refuge or Type III response at low density the Hopf threshold shifts and stabilization is possible. The model also assumes instantaneous predator numerical response; delayed predator reproduction can destabilize even at lower $K$. Finally, a stable limit cycle is not automatically extinction, but if the cycle touches zero the deterministic model breaks down and stochastic extinction becomes possible.

### Common mistake

Students often think enrichment always increases equilibrium abundance of both species. Below $K_H$ the predator equilibrium rises with $K$ through $N^*$ being independent of $K$ and $P^*$ increasing with $K$ but above $K_H$ the attractor is a cycle rather than a fixed point. Another common error is to omit the handling-time correction and place the Hopf threshold at $K=2N^*$ when the correct value is $K=2N^*+1/(ah)$. Finally, they may substitute $f(N^*)=m$ instead of $m/e$ when applying the predator zero-growth condition.

## Related concepts

This lesson builds on Holling Type II responses and Hopf bifurcations. It connects to limit cycles, food-web stability and harvesting induced regime shifts.
