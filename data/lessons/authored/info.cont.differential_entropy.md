# Differential entropy of continuous random variables

Differential entropy extends Shannon entropy to continuous random variables by integrating against a probability density. Unlike discrete entropy it can be negative and it depends on the units of measurement, so careful scaling and approximation statements are essential.

## Definition and scaling of differential entropy

Let $X$ be a continuous random variable with density $f$ supported on a measurable set where the integral converges. Its differential entropy in bits is
$$h(X)=-\int_{\mathbb R} f(x)\log_2 f(x)\,dx.$$
If $a\ne 0$ and $Y=aX$ then $f_Y(y)=f_X(y/a)/|a|$ and substitution gives
$$h(aX)=h(X)+\log_2|a|.$$
Differential entropy is not invariant under unit changes and can be negative: a uniform variable on an interval of length $1/2$ has $h=\log_2(1/2)=-1$ bit. It equals the limit of quantized discrete entropy up to $-\log_2\Delta$ when the step $\Delta$ is small.

## Differential entropy of standard families

For the uniform law on $[a,b]$ the density is $1/(b-a)$ on the interval, so $h=\log_2(b-a)$ bits. For a Gaussian $N(\mu,\sigma^2)$ direct integration gives
$$h(X)=\tfrac12\log_2(2\pi e\sigma^2).$$
For an exponential variable with mean $\mu$ the density is $e^{-x/\mu}/\mu$ on $[0,\infty)$ and $h(X)=\log_2(e\mu)$. For a Laplace variable with scale $b$ the density is $e^{-|x|/b}/(2b)$ and $h(X)=\log_2(2eb)$. Each formula has dimension bits and shifts by $\log_2|a|$ under rescaling by $a$.

## Discrete approximation and relative entropy

For a uniform scalar quantizer with step $\Delta$ the cell probability is approximately $f(x)\Delta$ and the discrete entropy satisfies
$$H(X^{\Delta})\approx h(X)+\log_2\frac1{\Delta}$$
as $\Delta\to 0$ for Riemann-integrable densities with sufficiently regular tails. For two densities $f$ and $g$ the continuous KL divergence $D(f\Vert g)=\int f\log_2(f/g)\,dx$ is invariant under an invertible differentiable change of variable applied to both densities because the Jacobian cancels, while differential entropy shifts by the logarithm of the Jacobian. Mutual information of continuous variables is the difference $h(X)+h(Y)-h(X,Y)$ and remains invariant under separate invertible rescalings of $X$ and $Y$.

## Derivation

For $Y=aX$ with $a\ne0$, substitution $y=ax$ gives $f_Y(y)=f_X(y/a)/|a|$ and
$$h(Y)=-\int f_X(x)\log_2\frac{f_X(x)}{|a|}\,dx=h(X)+\log_2|a|.$$
For a uniform variable on $[a,b]$ the constant density $1/(b-a)$ gives $h=\log_2(b-a)$. For a quantizer with step $\Delta$, the cell masses satisfy $p_k\approx f(x_k)\Delta$, so $H(X^\Delta)\approx-\sum_k f(x_k)\Delta\log_2(f(x_k)\Delta)$ tends to $h(X)+\log_2(1/\Delta)$ as $\Delta\to0$.

## Worked example

Take three continuous variables. A uniform variable on $[0,8]$ has differential entropy
$$h=\log_2 8=3\text{ bits}.$$
An exponential variable with mean 2 has $h=\log_2(2e)=1+\log_2 e=2.442695$ bits. A Gaussian variable with variance 4 has
$$h=\tfrac12\log_2(2\pi e\cdot4)=\tfrac12\log_2(8\pi e)=3.047096\text{ bits}.$$
If the uniform variable on $[0,8]$ is rescaled by $1/2$ to $[0,4]$, its differential entropy drops by $\log_2 2=1$ bit to 2 bits, exactly as the scaling rule predicts. These values show that differential entropy is not simply the logarithm of support size or variance alone.

## Counterexample

Differential entropy is not always nonnegative. Let $X$ be uniform on $[0,1/2]$. Then $h(X)=\log_2(1/2)=-1$ bit, which is perfectly valid because a density can exceed one and only differences of differential entropies are invariant under coordinate changes with unit Jacobian. Concluding that entropy must be nonnegative because discrete entropy is nonnegative is false for continuous variables.

### Common mistake

A common mistake is to apply the discrete formula $-\sum p\log_2 p$ to a density by treating the integral as a sum and expecting a nonnegative result. Another error is to compare differential entropies of variables measured in different units without accounting for the $\log_2|a|$ shift. The continuous entropy depends on the coordinate system while mutual information does not.

## Related concepts

This lesson builds on discrete entropy and improper integrals and leads to Gaussian maximum entropy, quantization and the entropy power inequality.
