# Characteristic classes introduction

Characteristic classes assign cohomology classes to bundles in a natural way and measure global twisting. Chern, Stiefel-Whitney, Pontryagin and Euler classes are the main examples, distinguished by coefficient ring and degree.

## Definition

A characteristic class is a natural assignment of a cohomology class to each smooth vector bundle over a manifold, invariant under bundle isomorphism and compatible with pullback: $c(f^*E)=f^*c(E)$ for smooth maps $f$. For a complex vector bundle $E$ of rank $r$ the Chern classes are $c_i(E)\in H^{2i}(M;\mathbb Z)$ for $i=1,\dots,r$, with $c_0(E)=1$ and $c_i(E)=0$ for $i>r$. For a real vector bundle the Stiefel-Whitney classes satisfy $w_i(E)\in H^i(M;\mathbb Z_2)$ for $i=0,\dots,r$, and the Pontryagin classes satisfy $p_i(E)\in H^{4i}(M;\mathbb Z)$ for $2i\le r$ in the oriented real case. The Euler class $e(E)\in H^r(M;\mathbb Z)$ is defined for an oriented real bundle of rank $r$.

## Theorem and proof

**Theorem.** Chern classes satisfy naturality, the Whitney sum formula
$$c(E\oplus F)=c(E)c(F)$$
with total classes multiplied in cohomology, and the normalization that for the tautological line bundle over $\mathbb{CP}^1$ the first Chern class evaluates to 1 on the fundamental class. For a complex vector bundle of rank $r$ the total Chern class has exactly $r+1$ homogeneous components $c_0,\dots,c_r$. The degree of $c_i$ is $2i$ and the degree of $p_i$ is $4i$. Topological and analytic characteristic classes agree under the de Rham/Chern-Weil comparison; in particular $c_r(E)=e(E)$ for a complex bundle viewed as an oriented real bundle of rank $2r$.

**Proof sketch.** The classifying space construction $BU(r)$ represents complex rank-$r$ bundles up to isomorphism, and $H^*(BU(r);\mathbb Z)=\mathbb Z[c_1,\dots,c_r]$ with $|c_i|=2i$; pulling back universal classes along classifying maps gives natural classes and uniqueness. Splitting principle: after pulling back to a flag bundle, $E$ splits into line bundles $L_1\oplus\cdots\oplus L_r$; the total Chern class is $\prod_i(1+c_1(L_i))$, which immediately gives the Whitney sum formula by adding line bundles and shows that all components above degree $r$ vanish. The normalization fixes the generator on $\mathbb{CP}^1$. The degree statements follow from the grading of $H^{2i}$ and $H^{4i}$. Euler class is the top Chern class of a complex bundle because the transition matrices lie in $\mathrm{GL}(r,\mathbb C)\subset\mathrm{SO}(2r)$ and the Pfaffian equals the determinant.

## Worked example

A complex rank-three vector bundle has total Chern class $c(E)=1+c_1+c_2+c_3$, so it has $3+1=4$ homogeneous components including the constant term. The third Chern class $c_3$ lies in $H^6(M;\mathbb Z)$, so its cohomology degree is $2\cdot3=6$. For a real vector bundle of rank 5, the Pontryagin class $p_2$ lies in $H^8(M;\mathbb Z)$ because $4\cdot2=8$. On $\mathbb{CP}^1\cong S^2$, the tautological complex line bundle has $c_1$ pairing with the fundamental class equal to 1, while the trivial line bundle has $c_1=0$.

## Counterexample

Characteristic classes are not a complete invariant of vector bundles. The tangent bundle $TS^2$ is nontrivial, yet all its Stiefel-Whitney classes vanish because $w_1(TS^2)=0$ and $w_2(TS^2)$ reduces the Euler characteristic 2 modulo 2, which is zero. The integral Euler class $e(TS^2)$ is nonzero and distinguishes the bundle, showing that one must use the correct class and coefficient ring. Also, a nonzero class can vanish after pullback along a map that kills the relevant cohomology.

## Common misconceptions

Characteristic classes do not classify all bundles; they are invariants with relations and torsion phenomena. Also, Chern classes have degree $2i$, Pontryagin classes degree $4i$ and Stiefel-Whitney classes degree $i$, so their degree rules differ. The total class multiplies under direct sums, not adds componentwise for higher classes.

## Related concepts

Builds on principal bundles, vector bundles and functoriality. It leads directly to Chern classes, Euler class and Chern-Weil theory.
