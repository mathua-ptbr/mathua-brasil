# Maximum-entropy distributions under moment constraints

The maximum-entropy principle selects the least informative distribution compatible with known moments. Under support and moment constraints the solution is an exponential-family distribution whose Lagrange multipliers encode the constraints.

## Maximum entropy principle and moment constraints

Given a set of distributions $\mathcal P$ satisfying normalization and expectation constraints $\mathbb E[f_i(X)]=c_i$, the maximum-entropy distribution maximizes $H(X)=-\sum p(x)\log_2 p(x)$ over $\mathcal P$. For finite discrete alphabets the optimum exists if $\mathcal P$ is nonempty. The Lagrangian has the form $L(p)=-\sum_x p(x)\log_2 p(x)+\lambda_0(\sum_x p(x)-1)+\sum_i\lambda_i(\sum_x p(x)f_i(x)-c_i)$, and setting derivatives to zero gives the exponential-family form
$$p(x)\propto 2^{\sum_i\lambda_i f_i(x)}.$$
The multipliers are chosen to satisfy the constraints, and the maximum is unique because entropy is strictly concave.

## Discrete distributions: uniform and geometric

With only normalization on a finite set of size $n$ all multipliers vanish and the uniform distribution maximizes entropy with $H=\log_2 n$. For nonnegative integers $\{0,1,2,\dots\}$ with prescribed mean $\mu$ the maximum entropy distribution is geometric with parameter $1/(1+\mu)$:
$$p(k)=\frac{1}{1+\mu}\left(\frac{\mu}{1+\mu}\right)^k,\qquad H=(1+\mu)\log_2(1+\mu)-\mu\log_2\mu.$$
For $\mu=1$ this gives $p(k)=2^{-(k+1)}$ and $H=2$ bits. The geometric distribution is the discrete analogue of the exponential distribution for a mean constraint.

## Continuous distributions: uniform, exponential and Gaussian

On a bounded interval $[a,b]$ the maximum-entropy density is uniform with $h=\log_2(b-a)$. On $[0,\infty)$ with mean $\mu$ it is exponential with density $e^{-x/\mu}/\mu$ and $h=\log_2(e\mu)$. On $\mathbb R$ with mean $\mu$ and variance $\sigma^2$ it is Gaussian $N(\mu,\sigma^2)$ with $h=\tfrac12\log_2(2\pi e\sigma^2)$. Each case follows from the exponential-family form with the support indicator and the corresponding moment or support constraints; KL divergence to the maximizer certifies optimality by Gibbs' inequality.

## Theorem

Among distributions satisfying normalization and moment constraints $\mathbb E[f_i(X)]=c_i$, entropy is maximized by an exponential-family law
$$p(x)\propto 2^{\sum_i\lambda_i f_i(x)}$$
with multipliers chosen to meet the constraints. Setting the derivative of the Lagrangian to zero gives $\log_2 p(x)=\text{const}+\sum_i\lambda_i f_i(x)$ on the support, and strict concavity of entropy makes the maximizer unique. The uniform, geometric, exponential and Gaussian laws are the instances for their respective support and moment constraints.

## Worked example

Take a geometric distribution with mean $\mu=3$. Its maximum entropy is
$$H=(1+3)\log_2 4-3\log_2 3=4\cdot 2-3\cdot 1.584963=8-4.754889=3.245112\text{ bits}.$$
The geometric probabilities are $p(k)=\tfrac14(\tfrac34)^k$ for $k=0,1,2,\dots$ with mean $\mu=(1-p)/p=3$. For comparison, a uniform distribution on five points has entropy $\log_2 5=2.321928$ bits but does not match a geometric tail constraint, while an exponential density with mean 4 has differential entropy $\log_2(4e)=2+1.442695=3.442695$ bits. A Gaussian with variance 4 has $h=\tfrac12\log_2(8\pi e)=3.047096$ bits.

## Counterexample

There is no uniform maximum-entropy distribution on the countably infinite nonnegative integers. If one assigns equal probability to every nonnegative integer, total mass cannot sum to one. The geometric distribution maximizes entropy under a finite mean constraint, and without any mean constraint the supremum of entropy over distributions on the countable set is infinite because one can spread mass over an arbitrarily large finite prefix. Claiming that finite support uniform extends directly to infinite countable support is false.

### Common mistake

A common mistake is to apply the Gaussian maximum-entropy form to a variable supported on $[0,\infty)$, where the Gaussian assigns negative values and is not feasible. Another error is to maximize entropy without enforcing the expectation constraints and then quote the uniform distribution; the moment constraints are precisely what produce the geometric, exponential or Gaussian forms.

## Related concepts

This lesson builds on KL divergence and Gibbs' inequality and leads to maximum-entropy modeling, exponential families and Sanov's theorem.
