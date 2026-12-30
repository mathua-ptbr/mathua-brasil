# Fisher-KPP reaction-diffusion traveling waves

The Fisher-KPP equation combines logistic population growth with random spatial diffusion. It describes how a species spreads into empty habitat as a traveling front moving at a constant speed. The minimal speed is determined by the linear growth rate near zero density and the diffusion coefficient, and the front leaves logistic growth behind it.

## Model assumptions

Let $u(x,t)\in[0,1]$ be the normalized population density at position $x\in\mathbb{R}$ and time $t\ge 0$. Diffusion has coefficient $D>0$ with units length squared per time. Local logistic growth has intrinsic rate $r>0$ with units inverse time and carrying capacity normalized to one. The Fisher-KPP equation is $\frac{\partial u}{\partial t}=D\frac{\partial^2 u}{\partial x^2}+r u(1-u)$. Space is one-dimensional and homogeneous, diffusion is Fickian and the population is well mixed locally with no advection or Allee effect.

## Fisher-KPP reaction-diffusion equation

The equation is $u_t=D u_{xx}+r u(1-u)$. The reaction term $r u(1-u)$ is positive for $0<u<1$ and negative for $u>1$, so $u=0$ and $u=1$ are spatially uniform equilibria. Linearizing around the empty state $u=0$ gives $u_t\approx D u_{xx}+r u$, which has positive growth modes at long wavelength in an unbounded domain. The density $u=0$ is unstable and $u=1$ is stable to local perturbations. A traveling wave is a solution of the form $u(x,t)=U(z)$ with $z=x-ct$ moving at constant speed $c>0$ into unoccupied habitat on the right. Substituting gives $-cU'=D U''+rU(1-U)$, or $D U''+cU'+rU(1-U)=0$ with boundary conditions $U(-\infty)=1$ and $U(+\infty)=0$.

## Derivation

### Traveling waves and minimal speed

Linearize the traveling-wave ODE near the leading edge $U=0$. Dropping the nonlinear term gives $D U''+cU'+rU=0$. Looking for exponential modes $U(z)=e^{-\lambda z}$ with $\lambda>0$ for decay as $z\to\infty$ gives $D\lambda^2-c\lambda+r=0$. Real positive roots require the discriminant $c^2-4Dr\ge 0$, so $c\ge 2\sqrt{Dr}$. The sharp threshold $c^*=2\sqrt{Dr}$ is the minimal wave speed: for $c\ge c^*$ monotone traveling waves exist, and for a compactly supported positive initial condition the asymptotic spreading speed equals $c^*$. At $c=c^*$ the double root is $\lambda=r/c^*=\sqrt{r/D}$, so the leading edge decays like $e^{-\sqrt{r/D}\,z}$. Faster growth or stronger diffusion increases the speed, with $c^*$ scaling as the square root of the product $Dr$.

## Diffusion-reaction length scale

The balance between diffusion and growth defines a characteristic length $\ell=\sqrt{D/r}$ and time $\tau=1/r$, so that the dimensionless rescaling $x=\ell\xi$ and $t=\tau s$ converts the Fisher-KPP equation into $u_s=u_{\xi\xi}+u(1-u)$. In these units the minimal wave speed is 2 in dimensionless coordinates, corresponding to $c^*=2\ell/\tau=2\sqrt{Dr}$ in dimensional units. The front width is of order $\ell=\sqrt{D/r}$: stronger diffusion widens the transition region while faster growth sharpens it. After time $t$ the front has approximately advanced a distance $x(t)=c^* t=2\sqrt{Dr}\,t$ once the asymptotic wave has formed.

## Worked example

Take $D=2$ mm$^2$/day and $r=0.5$ per day. The minimal wave speed is $c^*=2\sqrt{2\cdot 0.5}=2\sqrt{1}=2$ mm/day. The characteristic length is $\ell=\sqrt{D/r}=\sqrt{2/0.5}=\sqrt{4}=2$ mm. After $t=10$ days the asymptotic front has advanced about $x=c^* t=2\cdot 10=20$ mm. If $D$ is quadrupled to 8 mm$^2$/day while $r$ stays 0.5 per day, the new speed is $2\sqrt{8\cdot 0.5}=2\sqrt{4}=4$ mm/day, doubling the speed because $c^*$ scales with $\sqrt{D}$.

## Counterexample and limitations

The minimal speed formula assumes a pulled front driven by the linear growth term near zero density, logistic growth with $r>0$ independent of density and one-dimensional homogeneous diffusion. For a pushed front, such as when growth has an Allee effect, the speed depends on the full nonlinear reaction term and can be slower or faster than $2\sqrt{Dr}$. In two or three dimensions the front geometry changes and curvature affects propagation. Long-range dispersal, heterogeneous habitat or climate drift breaks the simple constant-speed wave. Finally, a compactly supported initial condition on the whole line approaches $c^*$ asymptotically; a finite patch in a bounded domain may fill the available space before a traveling wave develops.

### Common mistake

Students often use $c^*=\sqrt{Dr}$ instead of $2\sqrt{Dr}$, losing a factor of two from the discriminant of the characteristic equation. Another mistake is to conclude that faster growth always increases the front speed linearly; because the speed depends on $\sqrt{r}$, quadrupling $r$ only doubles $c^*$. Finally, they may think diffusion alone spreads the population at a speed that grows with time; in Fisher-KPP the front moves at constant asymptotic speed after an initial transient.

## Related concepts

This lesson builds on the logistic equation and the heat equation. It leads to chemotaxis, Turing patterns and spatial spreading in ecology and epidemiology.
