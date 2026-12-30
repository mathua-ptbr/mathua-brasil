# Gaussian maximizes differential entropy

Among all continuous distributions with a fixed variance the Gaussian has the largest differential entropy. Under support or moment constraints the maximizing distribution changes to uniform, exponential or another exponential family member.

## Maximum entropy under variance constraint

Let $X$ have mean $\mu$ and variance $\sigma^2$ and let $g$ be the Gaussian density with the same mean and variance. Then
$$h(X)\le \tfrac12\log_2(2\pi e\sigma^2),$$
with equality if and only if $X$ is Gaussian almost surely. The proof evaluates the KL divergence $D(f\Vert g)\ge 0$. Since $\log_2 g(x)$ is a quadratic function of $x$ and $f$ has the same first two moments as $g$,
$$\int f\log_2 g=\int g\log_2 g=-h(g).$$
Thus $0\le D(f\Vert g)=-h(f)-\int f\log_2 g=h(g)-h(f)$.

## Maximum entropy under support constraints

If $X$ is confined to an interval $[a,b]$ then $h(X)\le\log_2(b-a)$ with equality for the uniform distribution. This follows from the same relative entropy argument with $g$ uniform on the interval, because $\log_2 g$ is constant there and the constraint has total probability one. If $X\ge 0$ and $\mathbb E[X]=\mu$ then $h(X)\le\log_2(e\mu)$ with equality for the exponential density with mean $\mu$. For integer-valued random variables with nonnegative integer support and mean $\mu$ the maximizer is geometric with entropy $(1+\mu)\log_2(1+\mu)-\mu\log_2\mu$.

## KL divergence and relative entropy geometry

The maximum-entropy principles are instances of information projection: minimizing $D(f\Vert g_0)$ over a set of densities subject to moment constraints yields a density of exponential-family form $g(x)\propto g_0(x)\exp(\sum_i\lambda_i T_i(x))$. The Gaussian with fixed mean and variance, the exponential with fixed mean on $\mathbb R_+$ and the uniform on a bounded interval are all of this form with appropriate reference measures and constraints. The dual problem is maximizing entropy directly over the constrained class.

## Derivation

Let $g$ be the Gaussian density with the same mean and variance as $f$. Since $\log_2 g(x)$ is quadratic in $x$ and $f$ has the same first two moments as $g$, $\int f\log_2 g=\int g\log_2 g=-h(g)$. Gibbs' inequality then gives
$$0\le D(f\Vert g)=-h(f)-\int f\log_2 g=h(g)-h(f),$$
so $h(f)\le h(g)=\tfrac12\log_2(2\pi e\sigma^2)$ with equality only when $f=g$. The same relative-entropy argument with the uniform density on $[a,b]$ or the exponential density on $[0,\infty)$ gives the support-constrained maxima.

## Worked example

A Gaussian variable with variance 9 has differential entropy
$$h=\tfrac12\log_2(2\pi e\cdot9)=\tfrac12\log_2(18\pi e)=3.632058\text{ bits}.$$
A Laplace variable with scale $b$ has variance $2b^2$, so matching variance 9 requires $b=3/\sqrt2$ and gives entropy
$$h=\log_2(2eb)=\log_2(3\sqrt2\,e)=3.527658\text{ bits}.$$
The Gaussian exceeds the Laplace value by $3.632058-3.527658=0.104400$ bits while having the same variance, confirming the maximum-entropy theorem. For the support constraint, a uniform variable on $[0,8]$ has $h=3$ bits, which is the maximum possible for any density supported on that interval of length 8.

## Counterexample

The Gaussian bound requires the variance constraint. Without any constraint on variance or support, differential entropy is unbounded: the uniform distribution on $[0,L]$ has entropy $\log_2 L$, which tends to infinity as $L\to\infty$. With a support constraint the Gaussian is not the maximizer either. On $[0,8]$ the uniform distribution achieves 3 bits while a truncated Gaussian on the same interval has strictly fewer than $\log_2 8$ bits because its density is nonconstant.

### Common mistake

A common mistake is to claim that the Gaussian maximizes differential entropy over all continuous distributions without mentioning the fixed variance hypothesis. Another error is to compare entropies of distributions with different variances or supports and conclude that Gaussian maximization fails. The theorem compares distributions with the same first two moments and equals the variance-constrained entropy power bound.

## Related concepts

This lesson builds on differential entropy and KL divergence and leads to quantization, AWGN capacity and the entropy power inequality.
