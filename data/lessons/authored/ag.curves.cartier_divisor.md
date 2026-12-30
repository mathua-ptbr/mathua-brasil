# Cartier divisors and line bundles

Cartier divisors describe divisors locally by single rational functions, making them compatible with line bundles and local trivializations. On a smooth curve they agree with Weil divisors, but on singular varieties Weil divisors can fail to be Cartier because a local ring may not be factorial. The line bundle associated with a divisor turns linear equivalence into isomorphism of invertible sheaves.

## Definitions and hypotheses

Let $X$ be a smooth projective curve over an algebraically closed field $k$. A Cartier divisor on $X$ is given by a cover $\{U_i\}$ of $X$ and rational functions $f_i\in k(X)^\times$ such that $f_i/f_j$ is a regular nowhere-zero function on $U_i\cap U_j$. Two such data define the same Cartier divisor when they differ by a global unit on every overlap.

**Definition.** The Cartier divisor represented by $\{(U_i,f_i)\}$ is locally the divisor of $f_i$; on a smooth curve this agrees with the Weil divisor $\sum_P v_P(f_i)P$ on each $U_i$. The associated line bundle $\mathcal{O}_X(D)$ has transition functions $g_{ij}=f_j/f_i$ and local sections multiplying by $f_i$. A Cartier divisor is principal if it is globally represented by a single rational function, and effective if its local defining functions satisfy $f_i\in\mathcal{O}_{U_i}$.

## Theorem and proof

**Theorem.** Let $C$ be a smooth projective curve over an algebraically closed field. Then:
1. Cartier divisors on $C$ coincide with Weil divisors, and the degree homomorphism extends to this group.
2. There is a bijection between linear equivalence classes of Cartier divisors and isomorphism classes of invertible sheaves (line bundles) on $C$.
3. The degree of $\mathcal{O}_C(D)$ equals $\deg D$, and $H^0(C,\mathcal{O}_C(D))\cong L(D)=\{f\in k(C)^\times:\operatorname{div}(f)+D\ge0\}\cup\{0\}$.
4. For the projective line, every line bundle is isomorphic to $\mathcal{O}_{\mathbb{P}^1}(n)$ for a unique integer $n$, and $h^0(\mathbb{P}^1,\mathcal{O}(n))=n+1$ for $n\ge0$ and 0 for $n<0$.

**Proof sketch.** On a smooth curve every local ring is a discrete valuation ring, hence a principal ideal domain. A Weil divisor supported at a finite set of points gives local equations $t_P^{n_P}$ on small neighborhoods, and these define a Cartier divisor by choosing a finite open cover separating the points. The transition functions of a Cartier divisor satisfy the cocycle relation, so they glue a line bundle; conversely a line bundle with chosen local trivializations yields transition functions and hence local rational equations defining a Cartier divisor. Linear equivalence corresponds to multiplying by a global rational function, which is an isomorphism of the associated line bundles. Sections of $\mathcal{O}(D)$ are rational functions whose poles are bounded by $D$, which gives $L(D)$. On $\mathbb{P}^1$ the divisor $n\cdot[\infty]$ gives $\mathcal{O}(n)$ with sections homogeneous polynomials of degree $n$, dimension $n+1$. This derivation shows how divisor arithmetic becomes sheaf cohomology.

## Worked example and failure modes

**Worked example.** On $\mathbb{P}^1_k$ take the Cartier divisor $D=3[\infty]$, defined on the chart $x_0\neq0$ by the function 1 and on the chart $x_1\neq0$ by the function $t^3$ where $t=x_1/x_0$. The transition ratio $t^3$ is regular and nonzero away from $x_1=0$, matching the local description. The line bundle is $\mathcal{O}_{\mathbb{P}^1}(3)$, and
$$H^0(\mathbb{P}^1,\mathcal{O}(3))\cong\langle 1,t,t^2,t^3\rangle$$
has dimension $4=3+1$. A Cartier divisor $D=[P]+[Q]$ of degree two has section space of dimension three, spanned by rational functions with poles at most simple at $P,Q$ and bounded at infinity.

**Counterexample.** On a singular curve a Weil divisor need not be Cartier. For the nodal cubic $C=V(y^2-x^2(x+1))$ at the origin, the local ring $\mathcal{O}_{C,0}$ is not a unique factorization domain and its maximal ideal $(x,y)$ has height one but is not principal. Because the local class group is nontrivial, a Weil divisor supported at the node cannot be prescribed by a single local equation: the ideal $(x,y)$ defines a coherent rank-one sheaf that is not invertible locally, so the corresponding Weil divisor is not Cartier. Smoothness is the hypothesis that makes Weil and Cartier agree.

**Common mistake.** Students often assume every Weil divisor is Cartier on every variety and therefore every rank-one reflexive sheaf is a line bundle. On smooth curves the equality holds, but on singular curves or higher-dimensional singular varieties the local class group can be nonzero. Also one must remember $\mathcal{O}(D)$ has global sections only when $D$ is effective or has sufficiently large degree; a negative-degree divisor has no nonzero sections on a projective curve.

## Related concepts

This lesson builds on Weil divisors and local rings. It leads to linear systems, Riemann-Roch, Serre duality and sheaf cohomology of line bundles on curves.
