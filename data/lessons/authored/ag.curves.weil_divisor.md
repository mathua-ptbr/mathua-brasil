# Weil divisors

A Weil divisor is a formal integer combination of points on a curve, recording zeros and poles of rational functions and intersections with other curves. The group of divisors carries a degree homomorphism, and divisors of rational functions form the subgroup of principal divisors. The quotient measures how functions fail to separate points, which is the first step toward linear systems and the Picard group.

## Definitions and hypotheses

Let $C$ be a smooth projective curve over an algebraically closed field $k$. A Weil divisor on $C$ is a formal finite sum
$$D=\sum_{P\in C} n_P P,\qquad n_P\in\mathbb{Z},$$
with only finitely many nonzero coefficients. The support of $D$ is the finite set $\{P:n_P\neq0\}$, the degree is $\deg D=\sum_P n_P$ and $D$ is effective, written $D\ge0$, when every $n_P\ge0$.

**Definition.** For a nonzero rational function $f\in k(C)^\times$ the principal divisor is
$$(f)=\sum_{P\in C} v_P(f)\,P,$$
where $v_P$ is the valuation at $P$. Two divisors are linearly equivalent when their difference is principal. The divisor class group is $\operatorname{Div}(C)/\operatorname{Prin}(C)$ and the degree-zero subclass is $\operatorname{Pic}^0(C)$. The divisor of a nonzero differential is defined analogously using local expressions.

## Theorem and proof

**Theorem.** Let $C$ be a smooth projective curve over an algebraically closed field. Then:
1. Every principal divisor has degree zero, so $\deg$ descends to a homomorphism $\operatorname{Pic}(C)\to\mathbb{Z}$.
2. A rational function $f$ is constant if and only if $(f)=0$.
3. If $C$ has genus $g\ge1$ then not every degree-zero divisor is principal; the quotient $\operatorname{Pic}^0(C)$ is a nontrivial abelian variety of dimension $g$.

**Proof sketch.** Degree zero of $(f)$ is the sum formula for valuations: total zeros equal total poles. If $(f)=0$ then $f$ has neither zeros nor poles, so the morphism $f:C\to\mathbb{P}^1$ has degree zero fibers over 0 and $\infty$; a nonconstant morphism from a projective curve to $\mathbb{P}^1$ is surjective and has positive degree equal to $[k(C):k(f)]$, a contradiction. Thus $f$ is constant. For the nontriviality of $\operatorname{Pic}^0$ in positive genus, one proves that on a genus $g$ curve a complete linear system of degree $d$ has dimension at most $d$ for $d$ small, and in particular no nonconstant function can have a single simple zero and pole when $g>0$; the Abel-Jacobi map then embeds $C$ into $\operatorname{Pic}^0(C)$ after fixing a base point. This derivation separates degree information from the finer equivalence class.

For the projective line the degree map is an isomorphism $\operatorname{Pic}(\mathbb{P}^1)\cong\mathbb{Z}$.

## Worked example and failure modes

**Worked example.** On $\mathbb{P}^1_k$ with coordinate $t=x_1/x_0$ let $a,b\in k$ be distinct finite points and consider $f(t)=(t-a)/(t-b)$. At $P=a$ the order is $v_a(f)=1$; at $P=b$ the order is $v_b(f)=-1$; the order at every other point, including infinity where $t\to\infty$ and $f\to1$, is zero. Hence
$$(f)=a-b,\qquad \deg(f)=1-1=0.$$
Thus $[a]\sim[b]$ in $\operatorname{Pic}(\mathbb{P}^1)$: any two rational points of the projective line are linearly equivalent.

**Counterexample.** On an elliptic curve $E$ of genus one, two distinct points $P,Q\in E$ are not linearly equivalent. If $(f)=P-Q$ for a nonconstant rational function, then $f$ would define a morphism $E\to\mathbb{P}^1$ whose fiber over 0 consists of the single point $P$ with multiplicity one, so its degree would be one. A degree-one morphism between smooth projective curves is an isomorphism, which would force $E\cong\mathbb{P}^1$ and contradict genus one. Thus degree zero does not imply principal.

**Common mistake.** A frequent mistake is to treat every effective divisor of the same degree as equivalent to any other. On $\mathbb{P}^1$ this happens to be true, but on a curve of genus $g\ge1$ the group $\operatorname{Pic}^0(C)$ is a $g$-dimensional family of classes, so a divisor of degree $d$ determines only its degree class in $\mathbb{Z}$, not a unique linear equivalence class. One must always keep track of the curve's genus.

## Related concepts

This lesson builds on valuations and smooth projective curves. It leads to Cartier divisors, linear equivalence, Riemann-Roch and the geometry of the Picard group.
