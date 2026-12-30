# Jensen and log-sum inequalities in information theory

Convexity of the negative logarithm gives Jensen's inequality, and a two-line comparison of $\ln u$ with $u-1$ produces the log-sum inequality. Both inequalities underpin entropy concavity, subadditivity and KL divergence nonnegativity.

## Concavity of entropy and Jensen's inequality

Entropy is concave on the probability simplex: for distributions $p$ and $q$ and $\lambda\in[0,1]$,
$$H(\lambda p+(1-\lambda)q)\ge \lambda H(p)+(1-\lambda)H(q).$$
This is Jensen's inequality applied to the concave function $\phi(t)=-t\log_2 t$, since $H(p)=\sum_x\phi(p(x))$. More generally, for a probability distribution over convex combinations, $\phi(\mathbb E Z)\ge\mathbb E\phi(Z)$ when $\phi$ is concave. The gap is zero only if all mixed distributions agree on the support involved.

## The log-sum inequality

For nonnegative sequences $a_i$ and strictly positive $b_i$ the log-sum inequality states
$$\sum_i a_i\log_2\frac{a_i}{b_i}\ge \left(\sum_i a_i\right)\log_2\frac{\sum_i a_i}{\sum_i b_i},$$
with $0\log_2 0=0$. Dividing by $\sum_i a_i$ reduces the claim to Gibbs' inequality for the normalized distributions $a_i/\sum a$ and $b_i/\sum b$. It is the inequality that controls the exponential-change-of-measure step in Sanov's theorem and in the Chernoff bound.

## Data-processing and convexity consequences

Applying the log-sum inequality to joint and marginal probabilities yields subadditivity and the nonnegativity of KL divergence. It also shows that $D(p\Vert q)$ is convex in the pair $(p,q)$: for mixtures $p_\lambda=\lambda p_1+(1-\lambda)p_2$ and $q_\lambda=\lambda q_1+(1-\lambda)q_2$ one has $D(p_\lambda\Vert q_\lambda)\le \lambda D(p_1\Vert q_1)+(1-\lambda)D(p_2\Vert q_2)$. When $p$ is fixed the divergence is linear in $p$ and convex in $q$.

## Derivation

The function $\phi(t)=-t\log_2 t$ is concave on $[0,1]$. For a mixture $p_\lambda=\lambda p+(1-\lambda)q$,
$$H(p_\lambda)=\sum_x\phi(\lambda p(x)+(1-\lambda)q(x))\ge\lambda H(p)+(1-\lambda)H(q),$$
which is Jensen's inequality. For the log-sum inequality apply Gibbs' inequality to the normalized sequences $a_i/A$ and $b_i/B$ with $A=\sum_i a_i$ and $B=\sum_i b_i$:
$$0\le\sum_i\frac{a_i}{A}\log_2\frac{a_i/A}{b_i/B}=\frac1A\sum_i a_i\log_2\frac{a_i B}{b_i A},$$
and multiplying by $A$ gives $\sum_i a_i\log_2(a_i/b_i)\ge A\log_2(A/B)$.

## Worked example

Mix the binary distributions $p=(1/4,3/4)$ and $q=(3/4,1/4)$ with weight $\lambda=1/2$. The mixture is $r=(1/2,1/2)$ with entropy $H(r)=1$ bit. The average entropy is
$$\tfrac12 H(1/4)+\tfrac12 H(3/4)=H(1/4)=h_2(1/4)=0.811278\text{ bits}.$$
Thus the concavity gap is $1-0.811278=0.188722$ bits, which is nonnegative as Jensen requires. As a second check take $a=(1,2)$ and $b=(2,1)$ in the log-sum inequality. The left side is $1\log_2(1/2)+2\log_2(2)=-1+2=1$ bit, while the right side is $3\log_2(3/3)=0$ bit, so $1\ge 0$ holds with positive slack.

## Counterexample

Concavity of entropy does not make entropy a convex function on the simplex, and Jensen's inequality reverses for concave functions. A student who writes $H(\lambda p+(1-\lambda)q)\le \lambda H(p)+(1-\lambda)H(q)$ for equal mixtures can test the two-point distributions above and obtain $1\le 0.811278$, which is false.

### Common mistake

A common error is to apply Jensen's inequality to $H$ with the convex-function direction or to use the log-sum inequality with negative $b_i$. The inequality requires $b_i>0$ wherever $a_i>0$ and $a_i\ge 0$, and the direction for concave entropy is mixture entropy at least the average.

## Related concepts

This lesson builds on KL divergence and Gibbs' inequality and prepares conditioning inequalities, the data-processing inequality and maximum-entropy arguments.
