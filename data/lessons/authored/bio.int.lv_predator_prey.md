# Lotka-Volterra predator-prey oscillations

The Lotka-Volterra predator-prey model couples prey growth to predator consumption and predator growth to feeding. It conserves a nonlinear combination of prey and predator abundances, so solutions lie on closed curves around a neutrally stable equilibrium. The model explains why predator and prey can oscillate out of phase without any external seasonal forcing.

## Model assumptions

Let $N(t)>0$ be prey density and $P(t)>0$ be predator density. Prey grow exponentially at rate $r>0$ in the absence of predators and are eaten at per-capita attack rate $aNP$. Predators convert prey into new predators with coefficient $c>0$ and die at per-capita rate $m>0$. The equations are $dN/dt=rN-aNP$ and $dP/dt=cNP-mP$. There is no carrying capacity, no handling time and no predator satiation.

## Derivation

### Lotka-Volterra predator-prey equations

The model consists of $\frac{dN}{dt}=rN-aNP$ and $\frac{dP}{dt}=cNP-mP$. The term $aNP$ is a bilinear mass-action encounter rate. Setting $dP/dt=0$ with $P>0$ gives $cN-m=0$ and the prey equilibrium $N^*=m/c$. Setting $dN/dt=0$ with $N>0$ gives $r-aP=0$ and the predator equilibrium $P^*=r/a$. The only interior equilibrium is $(N^*,P^*)$. At $N=0$ and $P=0$ populations remain zero, so the axes are invariant but not biologically stable for small positive perturbing prey when predators are absent.

## Equilibria and the conserved quantity

Divide the predator equation by the prey equation after separating variables. From $dP/dt=P(cN-m)$ and $dN/dt=N(r-aP)$ we get $\frac{cN-m}{N}dN=\frac{r-aP}{P}dP$ after multiplying appropriately. More directly, $\frac{d}{dt}\ln N = r-aP$ and $\frac{d}{dt}\ln P = cN-m$. Orthogonal trajectories show the quantity $H(N,P)=cN-m\ln N+aP-r\ln P$ is constant along solutions because $H_N=c-m/N$ and $H_P=a-r/P$, so $H_N\dot N+H_P\dot P=(c-m/N)(rN-aNP)+(a-r/P)(cNP-mP)=0$. Level sets of $H$ are closed curves around the minimum at $(N^*,P^*)$ for positive starting values, so solutions are periodic.

## Small-amplitude oscillation period

Near the equilibrium write $N=N^*+u$ and $P=P^*+v$ with small $u$ and $v$. Substituting into the equations and keeping linear terms gives $\dot u=-aN^*v=-(am/c)v$ and $\dot v=cP^*u=(cr/a)u$. The Jacobian is $\begin{pmatrix}0&-am/c\\cr/a&0\end{pmatrix}$ with trace zero and determinant $rm>0$, so eigenvalues are $\pm i\sqrt{rm}$. The small-amplitude period is $T=2\pi/\sqrt{rm}$, which depends on prey growth rate $r$ and predator mortality $m$ but not on the attack coefficients $a$ or $c$. Larger $r$ or larger $m$ gives faster cycling.

## Worked example

Take $r=0.5$, $a=0.02$, $c=0.01$ and $m=0.2$. Then $N^*=m/c=0.2/0.01=20$ and $P^*=r/a=0.5/0.02=25$. At $(N,P)=(10,10)$ the prey rate is $0.5\cdot 10-0.02\cdot 10\cdot 10=5-2=3$ prey per unit time and the predator rate is $0.01\cdot 10\cdot 10-0.2\cdot 10=1-2=-1$ predator per unit time, so the trajectory moves right and down. The small-amplitude period is $T=2\pi/\sqrt{0.5\cdot 0.2}=2\pi/\sqrt{0.1}\approx 19.87$ time units.

## Counterexample and limitations

The model predicts neutral cycles with amplitude fixed by initial conditions, which is structurally fragile: adding prey self-limitation, predator satiation or harvesting changes the center into a stable or unstable spiral. It also requires positive populations because the equations are undefined or lose biological meaning for negative densities. The linear period formula applies only to infinitesimally small oscillations; large oscillations about the nonlinear center have longer periods and are not given by $2\pi/\sqrt{rm}$.

### Common mistake

Students often conclude that the equilibrium itself oscillates because the eigenvalues are purely imaginary. The equilibrium is a fixed point; nearby orbits are closed curves surrounding it. Another error is to set predator and prey births equal to each other rather than each rate to zero. Finally, they may think the period depends on the encounter coefficients $a$ and $c$, but the linear period depends only on $rm$.

## Related concepts

This lesson builds on exponential growth and autonomous two-dimensional systems. It leads to Holling functional responses, Rosenzweig-MacArthur limit cycles and SIR models.
