# Entropy power inequality

The entropy power inequality compares the differential entropy of a sum of independent continuous random variables with the entropies of the summands. It is the information-theoretic analogue of the fact that variances add for independent variables.

## Entropy power and Gaussian extremality

The entropy power of a continuous random variable $X$ with finite differential entropy $h(X)$ in bits is
$$N(X)=\frac{1}{2\pi e}2^{2h(X)}.$$
For a Gaussian variable with variance $\sigma^2$, the differential entropy is $h=\tfrac12\log_2(2\pi e\sigma^2)$ so $N(X)=\sigma^2$. In general $N(X)\le\mathrm{Var}(X)$ with equality if and only if $X$ is Gaussian, because the Gaussian maximizes entropy at fixed variance. Entropy power is therefore a Gaussian-equivalent variance: it is the variance of the Gaussian that has the same differential entropy as $X$.

## Statement and proof sketch of the EPI

For independent continuous random variables $X$ and $Y$ with finite entropies the entropy power inequality states
$$N(X+Y)\ge N(X)+N(Y),$$
with equality if and only if $X$ and $Y$ are Gaussian. Equivalently in terms of entropy,
$$2^{2h(X+Y)}\ge 2^{2h(X)}+2^{2h(Y)}.$$
Dividing by $2\pi e$ gives the additive entropy-power form. The proof can be approached through the Fisher information inequality and de Bruijn's identity: entropy power along the heat flow has derivative equal to Fisher information, and the Fisher information of a sum satisfies an inequality leading to the EPI. A shorter route for Gaussian variables is direct variance addition.

## Applications to additive noise channels

For an additive noise channel with independent noise $Z$ the EPI gives $N(X+Z)\ge N(X)+N(Z)$, which lower bounds the output entropy power. The variance bound $N(X+Z)\le\mathrm{Var}(X)+\mathrm{Var}(Z)\le P+N$ upper bounds the entropy of the output by that of a Gaussian with variance $P+N$. For Gaussian noise $Z$ these bounds sandwich the output entropy and yield the AWGN converse $I(X;X+Z)\le\tfrac12\log_2(1+P/N)$ for power-limited $X$.

## Theorem

For independent continuous random variables $X$ and $Y$ with finite differential entropies,
$$N(X+Y)\ge N(X)+N(Y),\qquad\text{equivalently}\qquad 2^{2h(X+Y)}\ge 2^{2h(X)}+2^{2h(Y)},$$
with equality if and only if $X$ and $Y$ are Gaussian. Along the Gaussian flow $X_t$ the derivative of entropy power is $N(X_t)J(X_t)$ by de Bruijn's identity, and the Fisher information inequality for convolution yields the stated inequality. For Gaussian variables entropy power equals variance and the inequality reduces to additivity of variances.

## Worked example

Let $X$ and $Y$ be independent Gaussian variables with variances 4 and 9. Their entropy powers are $N(X)=4$ and $N(Y)=9$. The sum $X+Y$ is Gaussian with variance $4+9=13$, so its entropy power is
$$N(X+Y)=13=N(X)+N(Y),$$
which is the equality case of the EPI. Its differential entropy is
$$h(X+Y)=\tfrac12\log_2(2\pi e\cdot13)=3.897315\text{ bits}.$$
If a variable has differential entropy $h=1$ bit, its entropy power is
$$N(X)=\frac{1}{2\pi e}2^{2}=\frac{4}{2\pi e}=0.234201,$$
which is smaller than the variance of many non-Gaussian variables with the same entropy.

## Counterexample

The independence hypothesis in the EPI cannot be dropped. Let $X$ be Gaussian with variance $\sigma^2$ and set $Y=-X$. Then $X+Y=0$ has entropy power zero, while $N(X)+N(Y)=\sigma^2+\sigma^2=2\sigma^2$, so the inequality $0\ge2\sigma^2$ fails. The variables are perfectly dependent and cancelling, which violates the independence assumption. Similarly negative correlation can reduce the variance of a sum below the sum of variances.

### Common mistake

A common mistake is to write $N(X+Y)=N(X)+N(Y)$ for all independent variables. Equality occurs only for Gaussian summands; for independent non-Gaussian variables the inequality is strict. Another error is to substitute variance for entropy power in the inequality for non-Gaussian variables, or to drop the normalization $1/(2\pi e)$ and treat $2^{2h}$ alone as a variance.

## Related concepts

This lesson builds on Gaussian maximum entropy and Fisher information and connects to AWGN capacity, de Bruijn's identity and extremal inequalities in information theory.
