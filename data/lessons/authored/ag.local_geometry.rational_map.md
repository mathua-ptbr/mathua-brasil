# Rational maps and birational equivalence

Rational maps are the maps of algebraic geometry that are allowed to be undefined on a proper closed subset. They are built from ratios of polynomials and often have indeterminate loci where numerator and denominator vanish simultaneously. A rational map with a rational inverse is a birational equivalence, and two irreducible varieties are birational exactly when they share a function field.

## Definitions and hypotheses

Let $X$ be an irreducible variety over $k$ and let $Y\subset\mathbb{P}^m_k$ be projective. A rational map $f:X\dashrightarrow Y$ is given on a dense open subset $U\subset X$ by homogeneous polynomials
$$f(P)=[f_0(P):\dots:f_m(P)]$$
not all vanishing on $U$, modulo multiplication by a common nonzero rational function.

**Definition.** Two rational maps $f,g:X\dashrightarrow Y$ are equal if they agree on a nonempty open subset of $X$. A rational map is dominant when its image is dense in $Y$. A dominant rational map $f:X\dashrightarrow Y$ is birational if there exists a dominant rational map $g:Y\dashrightarrow X$ with $g\circ f=\operatorname{id}_X$ and $f\circ g=\operatorname{id}_Y$ as rational maps. The indeterminacy locus of $f$ is the closed subset where all coordinate representatives vanish.

## Theorem and proof

**Theorem.** For irreducible varieties $X$ and $Y$ over $k$, a dominant rational map $f:X\dashrightarrow Y$ induces an injective $k$-field homomorphism $f^*:k(Y)\to k(X)$, and $f$ is birational if and only if $f^*$ is an isomorphism. Consequently two irreducible varieties are birational precisely when they have isomorphic function fields over $k$.

**Proof sketch.** A rational function $h\in k(Y)$ is represented locally by a quotient of homogeneous polynomials on $Y$; pulling back its coefficients along $f$ produces a rational function $f^*h\in k(X)$, defined on the preimage of the domain of $f$ and $h$. If $f^*h=0$ then $h$ vanishes on a dense open subset of the image of $f$, hence on all of $Y$ by density, so $h=0$. Thus $f^*$ is injective. If $f$ has a rational inverse $g$, then $(g\circ f)^* = f^*\circ g^*$ and $(f\circ g)^*=g^*\circ f^*$ are identities, so $f^*$ is an isomorphism. Conversely an isomorphism of function fields lets one express generating coordinates of $X$ as rational functions of coordinates of $Y$ and conversely, defining inverse rational maps. This derivation establishes the exact correspondence between birational geometry and function fields.

Resolving the indeterminacy of a rational map on a surface is accomplished by a sequence of point blowups, each step replacing an indeterminate point by a projective exceptional divisor.

## Worked example and failure modes

**Worked example.** Define the rational map $f:\mathbb{A}^2_k\dashrightarrow\mathbb{P}^1_k$ by $[x:y]$ and let $C$ be the cusp $V(y^2-x^3)$. On the open subset $x\neq0$ of $C$ the parameter $t=y/x$ satisfies $t^2=y^2/x^2=x$ and $t^3=t\cdot x=y$, so $(x,y)=(t^2,t^3)$. The map $g:\mathbb{A}^1_k\to C$, $t\mapsto(t^2,t^3)$ is birational with rational inverse $(x,y)\mapsto y/x$ on $x\neq0$. Both function fields are $k(t)$, confirming birational equivalence.

**Counterexample.** The rational map $\mathbb{A}^2_k\dashrightarrow\mathbb{P}^1_k$, $(x,y)\mapsto[x:y]$, is undefined at the origin because both coordinates vanish. It cannot be extended to a morphism $\mathbb{A}^2_k\to\mathbb{P}^1_k$ defined by polynomials alone, since any polynomial pair $(f,g)$ representing the same map on a dense open set would have to satisfy $f y=g x$, forcing both to vanish at the origin after degree comparison. Thus a rational map is genuinely only partial, and birational modification such as blowing up the origin is needed to make it regular.

**Common mistake.** Students often treat a birational equivalence as an isomorphism. The normalization map $\mathbb{A}^1_k\to C$, $t\mapsto(t^2,t^3)$, is birational and bijective on points, yet it is not an isomorphism of varieties because its inverse $y/x$ is not regular at the cusp origin. Birational equivalence permits exceptional loci where the two varieties differ.

## Related concepts

This lesson builds on function fields of varieties. It prepares blowing up and exceptional divisors, resolution of singularities and normalization of curves.
