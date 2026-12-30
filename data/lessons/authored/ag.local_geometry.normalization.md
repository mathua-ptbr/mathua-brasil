# Normalization of curves and varieties

Normalization replaces a variety by its integral closure in its function field, producing a normal variety that is finite and birational over the original. For curves normalization is always a smooth curve and it separates branches at singular points. The difference between the original curve and its normalization is measured by delta invariants and by the drop from arithmetic genus to geometric genus.

## Definitions and hypotheses

Let $X$ be an irreducible affine variety over a field $k$ with coordinate ring $A=k[X]$ and fraction field $K=k(X)$. An element $b\in K$ is integral over $A$ if it satisfies a monic polynomial equation
$$b^m+a_{m-1}b^{m-1}+\dots+a_0=0,\qquad a_i\in A.$$
The integral closure $\overline{A}=\{b\in K:b\text{ integral over }A\}$ is a normal domain, and the normalization of $X$ is the affine variety $X^\nu$ with coordinate ring $\overline{A}$.

**Definition.** A ring $A$ is normal if it is integrally closed in its fraction field. A variety is normal when all its local rings are integrally closed domains. For a curve over an algebraically closed field, normal is equivalent to smooth. Normalization comes with a finite birational morphism $\nu:X^\nu\to X$. At a singular point $P\in X$ the fiber $\nu^{-1}(P)$ is finite and its cardinality equals the number of analytic branches through $P$.

## Theorem and proof

**Theorem.** Let $C$ be an irreducible affine plane curve over an algebraically closed field. Then its normalization $C^\nu$ is a smooth affine curve and the normalization map $\nu:C^\nu\to C$ is finite and birational. If $C$ has arithmetic genus $p_a(C)$ and total delta invariant $\delta(C)=\sum_{P\in C}\delta_P$, where $2\delta_P$ is the drop in dimension of the local ring from its normalization, then
$$g(C)=p_a(C)-\delta(C)$$
is the geometric genus of $C$. For a plane curve of degree $d$, $p_a(C)=(d-1)(d-2)/2$.

**Proof sketch.** The integral closure of a finitely generated domain in its fraction field is again finitely generated and module-finite over the original ring by the theorem of Emmy Noether and the Krull-Akizuki theorem in dimension one. Localizing at a maximal ideal gives semi-local normal rings, each of whose localizations is a discrete valuation ring, hence smooth. The normalization is birational because it has the same fraction field $K$, and finite because the coordinate ring is module-finite. At each singular point the local conductor ideal measures the defect; the sum of lengths of normalization quotients gives $2\delta_P$, and the genus formula follows from Riemann-Roch compared on $C$ and $C^\nu$. This derivation explains why normalization does not change the function field but removes singularities.

## Worked example and failure modes

**Worked example.** Let $C=V(y^2-x^3)\subset\mathbb{A}^2_k$ over an algebraically closed field of characteristic not equal to 2 or 3. The coordinate ring $A=k[x,y]/(y^2-x^3)$ sits inside $K=k(t)$ via $x=t^2$ and $y=t^3$. The element $t=y/x\in K$ satisfies the monic equation $t^2-x=0$ with $x\in A$, so $t$ is integral over $A$. Hence $\overline{A}=k[t]$ and the normalization map is
$$\nu:\mathbb{A}^1_k\to C,\qquad t\mapsto(t^2,t^3).$$
It is finite because $k[t]$ is generated as an $A$-module by 1 and $t$: every power $t^n$ with $n\ge2$ lies in $A=k[t^2,t^3]$, so $A+tA=k[t]$. The map is bijective on points yet not an isomorphism.

**Counterexample.** The normalization map need not be an isomorphism. For the cusp above, $A=k[t^2,t^3]$ is a proper subring of $\overline{A}=k[t]$, and the inverse expression $t=y/x$ is not a regular function on $C$ at the origin. Another example is the node $V(y^2-x^2(x+1))$: its normalization has two distinct preimages over the singular origin, separating the two analytic branches, so normalization is not injective on points at singularities.

**Common mistake.** Students often think normalization changes the singular points by deleting them or by changing the function field. Normalization is birational and keeps the same function field; it replaces a singular point by finitely many smooth points, one for each branch. For a cusp there is one branch and the normalization map is bijective on points, while for a node the two branches produce two distinct points over the singularity.

## Related concepts

This lesson builds on smooth points, local rings and function fields. It feeds geometric genus of singular curves, Riemann-Roch and the study of valuations on function fields of curves.
