# Distributions

A distribution on an open subset of Euclidean space is a continuous linear functional on the test functions. Distributions extend functions, include Dirac delta and its derivatives, support differentiation of arbitrary order and carry a well-defined notion of order and support.

## Definition and regular distributions

Let $\Omega\subseteq\mathbb{R}^n$ be open. A **distribution** on $\Omega$ is a linear map $T:C_c^\infty(\Omega)\to\mathbb{C}$ that is continuous in the following sense: for every compact $K\subset\Omega$ there exist a constant $C_K\ge0$ and an integer $k_K\ge0$ such that $|T(\varphi)|\le C_K\sum_{|\alpha|\le k_K}\sup_K|\partial^\alpha\varphi|$ for every $\varphi\in C_c^\infty(\Omega)$ with support in $K$. Every locally integrable function $f\in L^1_{\mathrm{loc}}(\Omega)$ defines a regular distribution $T_f(\varphi)=\int_\Omega f\varphi$.

## Theorem

The Dirac delta at a point $x_0\in\Omega$ is $\delta_{x_0}(\varphi)=\varphi(x_0)$, which is linear and continuous of order 0.

### Proof sketch

**Proof of continuity for $\delta_{x_0}$:** $|\delta_{x_0}(\varphi)|=|\varphi(x_0)|\le\sup_K|\varphi|$ for any compact $K$ containing $x_0$.

## Worked example

For the two-point distribution $T=a\delta_0+b\delta_1$ with $a=3$ and $b=1$ and test function $\varphi(x)=x^2+10$, the action is $T(\varphi)=3\varphi(0)+1\varphi(1)=3\cdot10+11=41$.

## Order, multi-index derivatives and support

Every distribution has a local **order**, the least integer $k$ allowed in the continuity estimate. Derivatives raise order: if $T$ has order $k$ then $\partial^\alpha T$ has order at most $k+|\alpha|$, and the directional derivative is defined by $(\partial_jT)(\varphi)=-T(\partial_j\varphi)$. The distribution $D^\alpha\delta_0$ has order $|\alpha|$, where $|\alpha|=\alpha_1+\cdots+\alpha_n$ is the total degree of the multi-index. A multi-index $(k_1,k_2)=(0,4)$ in $\mathbb{R}^2$ therefore gives $D^{(0,4)}\delta_0$ of order $0+4=4$. The **support** of $T$ is the complement of the largest open set on which $T$ vanishes: $x\notin\operatorname{supp}T$ iff there is a neighborhood $U$ of $x$ with $T(\varphi)=0$ for all $\varphi\in C_c^\infty(U)$. The support of $\delta_{x_0}$ is the singleton $\{x_0\}$, the support of $\delta_0-\delta_1$ is $\{0,1\}$, and a finite linear combination of point-supported distributions has finite support.

## Operations on distributions

Distributions form a vector space containing $C_c^\infty(\Omega)$ with the pairing $T_f(\varphi)=\int f\varphi$. Multiplication by a smooth function $f$ is defined by $(fT)(\varphi)=T(f\varphi)$ and satisfies the product rule $(fT)'=f'T+fT'$. Differentiating the delta distribution gives $\delta'(\varphi)=-\varphi'(0)$: for $\varphi(x)=a x^2+b x+c$ with $a=-4$, $b=12$ and $c=-12$, $\varphi'(0)=12$, so $\delta'(\varphi)=-12$. The product $f\delta_0$ equals $f(0)\delta_0$ because $(f\delta_0)(\varphi)=\delta_0(f\varphi)=f(0)\varphi(0)$. Distributions cannot in general be multiplied by one another: the product $\delta_0^2$ is not defined, because there is no consistent way to evaluate a product of two singular point-supported objects. Multiplication by smooth functions, differentiation, restriction to open subsets and convolution under support conditions are the well-defined operations.

## Counterexample

The function $f(x)=1/x$ on $\mathbb{R}$ is not locally integrable near 0, since $\int_{-1}^1|1/x|\,dx=\infty$, so it does not define a regular distribution by a Lebesgue integral. One can define a principal value distribution $\operatorname{PV}(1/x)(\varphi)=\lim_{\varepsilon\to0}\int_{|x|>\varepsilon}\varphi(x)/x\,dx$ for test functions, but this requires a limit construction and is not a regular distribution coming from an $L^1_{\mathrm{loc}}$ function. This shows that the map $f\mapsto T_f$ from locally integrable functions is not surjective onto all distributions.

### Common mistake

Treating a distribution as a pointwise function, for example writing $\delta(x)$ as infinity at 0 and zero elsewhere, or multiplying two deltas. Pointwise products of singular distributions are not defined in distribution theory; one works through pairing with test functions instead.

## Related concepts

This lesson builds on Test functions and Lebesgue integration. It prepares Distributional derivatives, Tempered distributions and the fundamental solutions of differential operators.
