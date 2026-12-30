# Kullback-Leibler divergence and Gibbs' inequality

Relative entropy, also called Kullback-Leibler divergence, measures the extra expected code length incurred when a true distribution $p$ is encoded using a model $q$. Gibbs' inequality states that this extra cost is never negative and is zero only when the distributions coincide.

## Definition of relative entropy

Let $p$ and $q$ be probability mass functions on the same finite alphabet $\mathcal X$ with $p(x)\ll q(x)$, meaning that $q(x)=0$ implies $p(x)=0$. The KL divergence in bits is
$$D(p\Vert q)=\sum_{x\in\mathcal X}p(x)\log_2\frac{p(x)}{q(x)},$$
with the convention $0\log_2(0/q)=0$. If $p(x)>0$ and $q(x)=0$ for some $x$, then $D(p\Vert q)=+\infty$. Relative entropy is not a metric: it is not symmetric and it does not satisfy the triangle inequality in general, but it is nonnegative and convex in the pair $(p,q)$.

## Gibbs' inequality and strict positivity

Gibbs' inequality states $D(p\Vert q)\ge 0$ with equality if and only if $p=q$ on the common support. To prove it use $\ln u\le u-1$ for $u>0$ with $u=q(x)/p(x)$ on the support of $p$:
$$-D(p\Vert q)=\sum_x p(x)\ln\frac{q(x)}{p(x)}\le \sum_x p(x)\left(\frac{q(x)}{p(x)}-1\right)=1-1=0.$$
The natural logarithm gives nats, and dividing by $\ln 2$ converts to bits. Equality in $\ln u\le u-1$ forces $u=1$ on every point with $p(x)>0$, hence $p=q$ there.

## Chain rule and information projections

Relative entropy obeys the chain rule
$$D(p_{XY}\Vert q_{XY})=D(p_X\Vert q_X)+\mathbb E_{p_X}\left[D(p_{Y\mid X}\Vert q_{Y\mid X})\right],$$
which follows by expanding the joint logarithm into marginal and conditional parts. Taking $q_{XY}=p_Xp_Y$ recovers $I(X;Y)$. Minimizing $D(p\Vert q)$ over a family of models $q$ is an information projection; for exponential family constraints the minimizer matches the prescribed moments and has the form of a Gibbs distribution.

## Derivation

For $p(x)>0$ set $u=q(x)/p(x)$. The inequality $\ln u\le u-1$ with equality only at $u=1$ gives on the support of $p$
$$\sum_x p(x)\ln\frac{q(x)}{p(x)}\le\sum_x p(x)\left(\frac{q(x)}{p(x)}-1\right)=\sum_x q(x)-\sum_x p(x)\le0.$$
Negating and dividing by $\ln2$ yields $D(p\Vert q)\ge0$ in bits, with equality if and only if $p=q$ on the support. Expanding the joint logarithm into marginal and conditional parts gives the chain rule $D(p_{XY}\Vert q_{XY})=D(p_X\Vert q_X)+\mathbb E_{p_X}[D(p_{Y\mid X}\Vert q_{Y\mid X})]$.

## Worked example

Let $p=(1/4,3/4)$ and $q=(1/2,1/2)$ on a binary alphabet. Then
$$D(p\Vert q)=\frac14\log_2\frac{1/4}{1/2}+\frac34\log_2\frac{3/4}{1/2} = \frac14(-1)+\frac34\log_2\frac32.$$
Numerically $\log_2(3/2)=0.584963$, so $D(p\Vert q)=-0.25+0.438722=0.188722$ bits. The value is positive as Gibbs' inequality requires. If instead the model assigns $q=(1/2,1/2)$ and the data follow $p=(3/4,1/4)$, the divergence is the same because the binary relabeling is symmetric in this single comparison.

## Counterexample

Relative entropy is not symmetric. With $p=(1/4,3/4)$ and $q=(1/2,1/2)$ we found $D(p\Vert q)=0.188722$ bits. Reversing the arguments gives
$$D(q\Vert p)=\tfrac12\log_2 2+\tfrac12\log_2\frac{2}{3}=0.5-0.292481=0.207519\text{ bits},$$
which is different. Thus treating KL divergence as a distance between distributions can produce inconsistent answers.

### Common mistake

Two common mistakes are expecting $D(p\Vert q)$ to be symmetric and writing $D(p\Vert q)$ without checking the absolute continuity condition $p\ll q$. If $p$ puts positive mass where $q$ puts zero, the divergence is infinite rather than a large finite number.

## Related concepts

This lesson builds on entropy and mutual information and leads to Jensen's inequality, the data-processing inequality and Sanov's large-deviation theorem.
