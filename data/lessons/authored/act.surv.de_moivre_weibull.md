# De Moivre and Weibull survival models

De Moivre and Weibull survival models are classical parametric laws that illustrate the contrast between bounded and unbounded lifetimes. De Moivre assumes deaths are uniformly distributed between birth and a fixed limiting age, making survival linear in age. Weibull models specify a power-function hazard, producing flexible increasing, decreasing or constant mortality and an unbounded lifetime support.

## De Moivre survival to age x plus t

Under De Moivre's law with limiting age $\omega$, the survival function is $S(y)=1-y/\omega$ for $0\le y<\omega$ and zero for $y\ge\omega$. The density is $f(y)=1/\omega$ on $[0,\omega)$, so every age at birth has equal probability, and the force of mortality is $\mu(y)=1/(\omega-y)$. Conditional survival from age $x$ to $x+t$ is ${}_t p_x=(\omega-x-t)/(\omega-x)$. With $\omega=110$, $x=30$ and $t=20$, ${}_{20}p_{30}=S(50)/S(30)=(60/110)/(80/110)=0.75$. The bounded support ensures survival reaches zero at age $\omega$.

## De Moivre force and expected lifetime

The De Moivre force is $\mu(y)=1/(\omega-y)$, which increases with age and approaches infinity as $y\to\omega$. At age $x+s$ with $0\le s<\omega-x$, $\mu(x+s)=1/(\omega-x-s)$. With $\omega=110$, $x=30$ and $s=0$, $\mu(30)=1/80=0.0125$; with $s=20$, $\mu(50)=1/60=0.016667$. The complete expectation of future lifetime is $e_x=\int_0^{\omega-x}(\omega-x-t)/(\omega-x)\,dt=(\omega-x)/2$, so at age 30 with $\omega=110$, $e_{30}=40$ years, and the variance of remaining lifetime is $(\omega-x)^2/12=80^2/12=533.333$.

## Weibull survival model

The Weibull survival function with scale $\lambda>0$ and shape $k>0$ is $S(t)=\exp(-(t/\lambda)^k)$ for $t\ge0$. Its hazard is $\mu(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}$. When $k<1$ the hazard decreases from infinity at $t=0$, when $k=1$ the model reduces to exponential survival with constant hazard $1/\lambda$, and when $k>1$ the hazard increases with age. For example with $\lambda=50$ and $k=2$, $S(30)=\exp(-(30/50)^2)=\exp(-0.36)=0.697676$ and the hazard at $t=30$ is $(2/50)(30/50)=0.024$ per year; the probability of surviving from 30 to 40 is $S(40)/S(30)=\exp(-0.64+0.36)=\exp(-0.28)=0.755784$.

## Definition and notation

De Moivre's law with parameter $\omega>0$ has survival function $S(y)=1-y/\omega$ for $0\le y<\omega$ and $S(y)=0$ for $y\ge\omega$, density $1/\omega$ on $[0,\omega)$, and force $\mu(y)=1/(\omega-y)$. The Weibull survival function with scale $\lambda>0$ and shape $k>0$ is $S(t)=\exp(-(t/\lambda)^k)$ for $t\ge0$, with hazard $\mu(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}$ and density $f(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}\exp(-(t/\lambda)^k)$. Both require positive parameters; Weibull allows any $k>0$ while De Moivre requires $0\le x<\omega$ for age-based formulas.

## Assumptions and scope

- De Moivre assumes a single uniform distribution of death ages up to the fixed limiting age $\omega$ and no deaths outside that support.
- Weibull assumes independent lives with a power-function hazard determined entirely by the two parameters $\lambda$ and $k$.
- Conditional survival formulas require the starting age or time to lie within the support where survival is positive.
- The shape $k=1$ Weibull case is exponential and has constant force, while $k\ne1$ produces time-varying force.

## Derivation

For De Moivre, start from the constant density $f(y)=1/\omega$ on $[0,\omega)$. Then $S(y)=\int_y^\omega f(u)\,du=(\omega-y)/\omega=1-y/\omega$, and $\mu(y)=f(y)/S(y)=(1/\omega)/(1-y/\omega)=1/(\omega-y)$. Conditional survival is $S(x+t)/S(x)=(\omega-x-t)/(\omega-x)$, and the integral $\int_0^{\omega-x}(\omega-x-t)/(\omega-x)\,dt=(\omega-x)/2$. For Weibull, define $S(t)=\exp(-(t/\lambda)^k)$ and differentiate: $S'(t)=-\frac{k}{\lambda}(t/\lambda)^{k-1}\exp(-(t/\lambda)^k)$, so $f(t)=-S'(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}S(t)$ and $\mu(t)=f(t)/S(t)=\frac{k}{\lambda}(t/\lambda)^{k-1}$.

## Worked example

Under De Moivre with $\omega=110$, a life aged 30 has conditional survival to age 50 equal to ${}_{20}p_{30}=S(50)/S(30)=(60/110)/(80/110)=0.75$. The force at age 30 is $\mu(30)=1/(110-30)=0.0125$ per year, and complete life expectancy is $e_{30}=(110-30)/2=40$ years. Under a Weibull law with $\lambda=50$ and $k=2$, survival to $t=30$ is $S(30)=\exp(-(30/50)^2)=\exp(-0.36)=0.697676$. The hazard at $t=30$ is $\mu(30)=(2/50)(30/50)^{1}=0.024$ per year, and the probability of surviving from 30 to 40 is $S(40)/S(30)=\exp(-(0.8)^2+(0.6)^2)=\exp(-0.64+0.36)=\exp(-0.28)=0.755784$.

## Counterexample

De Moivre gives zero survival beyond $\omega$, so predicting survival to age $\omega+1$ is not merely small, it is impossible under the model; applying the formula $(\omega-x-t)/(\omega-x)$ for $t>\omega-x$ yields a negative probability, which is invalid. Weibull avoids that boundary but can be misused if $k<1$ at advanced ages because the hazard decreases without bound as $t\to0$ and continues decreasing, contradicting observed old-age mortality. For example with $k=0.5$ and $\lambda=50$, the hazard at age 1 is $(0.5/50)(1/50)^{-0.5}=0.01(7.071)=0.0707$, while at age 80 it is $0.01(80/50)^{-0.5}=0.01(0.7906)=0.00791$, a decreasing hazard that decreases mortality risk with age.

## Common mistake

A common mistake is to treat the Weibull scale $\lambda$ as the mean lifetime. The mean is $\lambda\Gamma(1+1/k)$, which equals $\lambda$ only when $k=1$; for $k=2$ the mean is $\lambda\Gamma(3/2)=\lambda\sqrt{\pi}/2\approx0.886\lambda$. Another error is to use De Moivre conditional survival without checking $t<\omega-x$, which can silently return a negative probability; the formula has a domain boundary at $x+t=\omega$.

## Related concepts

This lesson builds on Gompertz and Makeham mortality laws and The Weibull distribution. It supports later risk aggregation and capital applications in the domain.
