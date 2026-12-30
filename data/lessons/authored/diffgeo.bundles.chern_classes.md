# Chern classes and Chern-Weil theory

Chern classes are the characteristic classes of complex vector bundles. Their total class factors into linear factors over formal Chern roots, reducing computations to symmetric polynomials.

## Definition

For a complex vector bundle $E$ of rank $r$ the Chern classes are $c_i(E)\in H^{2i}(M;\mathbb Z)$ for $0\le i\le r$, with $c_0(E)=1$ and $c_i(E)=0$ for $i>r$. The total Chern class is
$$c(E)=1+c_1(E)+\cdots+c_r(E).$$
Under the splitting principle there are formal Chern roots $x_1,\dots,x_r$ such that
$$c(E)=\prod_{i=1}^r(1+x_i).$$
Thus $c_1=\sum_i x_i$, $c_2=\sum_{i<j}x_ix_j$ and the top class $c_r=x_1\cdots x_r$. Chern-Weil theory realizes $c_i(E)$ as differential forms built from the curvature of any Hermitian connection: $\det(I+\frac{i}{2\pi}F)=\sum_i c_i(E)$.

## Theorem and proof

**Theorem.** Chern classes satisfy naturality $f^*c_i(E)=c_i(f^*E)$, the Whitney sum formula $c(E\oplus F)=c(E)c(F)$, the vanishing $c_i(E)=0$ for $i>\operatorname{rank}E$, and the duality $c_i(E^*)=(-1)^i c_i(E)$. The top Chern class equals the Euler class of the underlying oriented real bundle. For a line bundle the first Chern class is the complete invariant, with $c_1(L_1\otimes L_2)=c_1(L_1)+c_1(L_2)$. On a complex manifold the Chern classes of the tangent bundle are computed from the Chern roots of the holomorphic tangent space.

**Proof sketch.** The splitting principle says that for any complex vector bundle $E$ there is a pullback $\pi:\mathrm{Flag}(E)\to M$ inducing an injection in cohomology such that $\pi^*E$ splits as a direct sum of line bundles $L_1\oplus\cdots\oplus L_r$. Define $x_i=c_1(L_i)$; then the Whitney sum formula for line bundles gives $c(\pi^*E)=\prod_i(1+x_i)$, and this characterizes the Chern classes because $\pi^*$ is injective. Chern-Weil construction: for a connection with curvature $F$, the invariant polynomial $\det(I+t\frac{i}{2\pi}F)$ is closed by the Bianchi identity and its de Rham class is independent of the connection; expanding in $t$ gives the classes $c_i$. Naturality follows from functoriality of pullback and of curvature. Dualizing a complex bundle replaces transition matrices by inverse transpose; the determinant expansion produces the alternating sign $(-1)^i$. For a complex line bundle the transition functions are $U(1)$ and the classification by $H^2(M;\mathbb Z)$ is the exponential exact sequence, so $c_1$ is complete.

## Worked example

Let a rank-three complex vector bundle have Chern roots 2,3,5. Then
$$c_1=2+3+5=10,$$
$$c_2=2\cdot3+2\cdot5+3\cdot5=6+10+15=31,$$
and
$$c_3=2\cdot3\cdot5=30.$$
Thus the total class is the product $(1+x_1)(1+x_2)(1+x_3)$ with coefficients $1+10t+31t^2+30t^3$, where $x_1=2$, $x_2=3$ and $x_3=5$. For the dual bundle, $c_1(E^*)=-10$ and $c_2(E^*)=31$ while $c_3(E^*)=-30$ because $c_i(E^*)=(-1)^ic_i(E)$.

## Counterexample

For a complex line bundle $L$, $c_1(L^*)=-c_1(L)$, so the first Chern class is not invariant under duality. For example on $S^2$ the tautological line bundle $O(1)$ has $c_1$ evaluating to 1 while its dual $O(-1)$ evaluates to $-1$. Also, for a real bundle there are no Chern classes in $H^{2i}(M;\mathbb Z)$ until one complexifies the bundle or uses Pontryagin and Stiefel-Whitney classes.

## Common misconceptions

The total Chern class of a direct sum is the product of total classes, not the sum of individual total classes; higher-degree cross terms encode the mixed classes. Also, Chern classes of a complex line bundle are complete, but for higher rank the individual classes do not capture every isomorphism class of bundle.

## Related concepts

Builds on characteristic classes, curvature forms and complex analysis. It leads to the splitting principle, Riemann-Roch and Chern-Weil topological invariants.
