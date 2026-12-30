# Fisher information and de Bruijn's identity

Fisher information measures the sensitivity of a density to a small location shift. De Bruijn's identity relates its expectation along a Gaussian smoothing flow to the derivative of differential entropy, linking estimation theory to information theory.

## Fisher information for location and scale

For a family of densities $f(x-\theta)$ indexed by a location parameter $\theta$ and satisfying standard regularity conditions, the Fisher information for location is
$$J(X)=\int_{\mathbb R}\frac{(f'(x))^2}{f(x)}\,dx=\mathbb E\left[\left(\frac{\partial}{\partial x}\log f(X)\right)^2\right].$$
For a Gaussian $N(\mu,\sigma^2)$ direct differentiation of $\log f$ gives $J=1/\sigma^2$. For a Laplace density with scale $b$ the score is $-\mathrm{sign}(x)/b$ away from zero and $J=1/b^2$. Fisher information is translation invariant, scales as $J(aX)=J(X)/a^2$ and is generally not determined by the variance alone.

## de Bruijn's identity

Let $Z$ be a standard Gaussian variable independent of $X$ and let $X_t=X+\sqrt t\,Z$ for $t>0$. In natural logarithms the entropy $h(X_t)$ is differentiable in $t$ and de Bruijn's identity states
$$\frac{d}{dt}h(X_t)=\frac12 J(X_t).$$
For a Gaussian $X$ with variance $v$, $X_t$ is Gaussian with variance $v+t$, so $h(X_t)=\tfrac12\ln(2\pi e(v+t))$ and the derivative is $\frac{1}{2(v+t)}$, matching $\frac12 J(X_t)=\frac{1}{2(v+t)}$. In bits the entropy derivative is divided by $\ln 2$. Equivalently the entropy power $N(X_t)$ satisfies $\frac{d}{dt}N(X_t)=N(X_t)J(X_t)$ in the Gaussian-flow parametrization.

## Relation to entropy power and score variance

The identity shows that adding small Gaussian noise increases entropy at a rate equal to half the Fisher information, which is the score variance. Combining it with the Fisher information inequality under convolution yields the entropy power inequality. For estimating a location parameter from one observation the Cramér-Rao bound states that any unbiased estimator has variance at least $1/J(X)$, with equality for exponential families and Gaussian location models. This connects Fisher information to statistical efficiency as well as to differential entropy.

## Derivation

Differentiate $h(X_t)=-\int f_t\log f_t\,dx$ for the Gaussian flow $X_t=X+\sqrt t Z$ using the heat equation $\partial_t f_t=\tfrac12 f_t''$. Integration by parts gives
$$\frac{d}{dt}h(X_t)=-\frac12\int f_t''\log f_t\,dx=\frac12\int\frac{(f_t')^2}{f_t}\,dx=\frac12 J(X_t)$$
in natural logarithms. For a Gaussian of variance $v$, $h(X_t)=\tfrac12\ln(2\pi e(v+t))$ has derivative $1/(2(v+t))$, matching $\tfrac12 J(X_t)$.

## Worked example

Take a Gaussian variable with variance $v=4$ and add independent Gaussian noise of variance $t=5$. The smoothed variable $X_t$ has variance $4+5=9$, so its Fisher information is $J(X_t)=1/9\approx 0.111111$. By de Bruijn's identity the derivative of its differential entropy in nats is
$$\frac{d}{dt}h(X_t)=\frac12 J(X_t)=\frac12\cdot\frac19=\frac1{18}\approx 0.055556\text{ nats per unit variance}.$$
For a Laplace variable with scale $b=3$ the Fisher information is $J=1/b^2=1/9$, the same numerical value as the Gaussian of variance 9, illustrating that Fisher information can coincide across families. The corresponding Cramér-Rao variance lower bound for location estimation is $1/J=9$.

## Counterexample

Fisher information is not a function of variance alone. Compare a Gaussian with variance 4 and a Laplace variable with the same variance 4. The Gaussian has $J=1/4=0.25$. The Laplace variance is $2b^2$, so matching variance 4 requires $b=\sqrt2$ and gives $J=1/b^2=1/2$. The Laplace has twice the Fisher information of the Gaussian at the same variance, so an estimator of location for the Laplace family can achieve a lower Cramér-Rao variance bound than for the Gaussian family.

### Common mistake

A common mistake is to compute the entropy derivative in bits without dividing by $\ln 2$, or to apply de Bruijn's identity with $J$ evaluated at the original $X$ instead of the smoothed $X_t$. Another error is to assume $J(X)=1/\mathrm{Var}(X)$ for every distribution; that identity is special to the Gaussian family.

## Related concepts

This lesson builds on differential entropy and the entropy power inequality and connects to the Cramér-Rao bound and maximum-entropy estimation.
