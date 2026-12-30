# Euler class and Gauss-Bonnet

The Euler class is the top characteristic class of an oriented real vector bundle. It obstructs nowhere-zero sections and, for the tangent bundle, integrates to the Euler characteristic.

## Definition

Let $E\to M$ be an oriented real vector bundle of even rank $r=2k$ over a closed oriented $n$-manifold, with Euler class $e(E)\in H^r(M;\mathbb Z)$. It can be defined via the Pfaffian of the curvature form of an oriented metric connection or as the primary obstruction to a nowhere-zero section. For the tangent bundle of a closed oriented even-dimensional Riemannian manifold, the Gauss-Bonnet-Chern theorem identifies
$$e(TM)=\left[\frac{1}{(2\pi)^k}\operatorname{Pf}(\Omega)\right]\in H^r(M;\mathbb R)$$
with the top Chern class of the complexified tangent bundle in the complex case. For an oriented odd-rank real bundle the Euler class is two-torsion and vanishes rationally because reversing orientation of the fibers changes its sign.

## Theorem and proof

**Theorem.** The Euler class satisfies naturality $f^*e(E)=e(f^*E)$, the Whitney product formula $e(E\oplus F)=e(E)\cup e(F)$ when both bundles are oriented and ranks add appropriately, and $e(E)=0$ if $E$ admits a nowhere-zero section. For a closed oriented surface of genus $g$,
$$\int_\Sigma e(T\Sigma)=\chi(\Sigma)=2-2g.$$
More generally for a closed oriented even-dimensional manifold $M$, $\int_M e(TM)=\chi(M)$. For a closed nonorientable surface the ordinary integral Euler class is replaced by twisted coefficients or by a Stiefel-Whitney class $w_2$ modulo 2.

**Proof sketch.** Over the sphere bundle $S(E)$ of an oriented rank-$r$ bundle, the pullback of the Euler class is the obstruction to a section of the sphere bundle; by obstruction theory the primary obstruction lies in $H^r(M;\mathbb Z)$, and a globally nonvanishing section trivializes the sphere bundle so the class vanishes. For a Whitney sum of oriented bundles the sphere bundle construction factors through the join, giving the multiplicative Euler class. Chern-Weil proof of Gauss-Bonnet: for a closed oriented even-dimensional Riemannian manifold, the Pfaffian of the curvature matrix of the Levi-Civita connection is a closed $r$-form whose de Rham class is $e(TM)$; its integral equals the Euler characteristic by the Gauss-Bonnet-Chern theorem, proved by locally integrating over a triangulation using the Gauss-Bonnet formula on geodesic simplices. In dimension two the Pfaffian reduces to $K\,dA$, recovering the classical Gauss-Bonnet theorem.

## Worked example

For a closed orientable surface of genus $g=2$, the Euler characteristic is
$$\chi=2-2g=2-4=-2,$$
so $\int_\Sigma e(T\Sigma)=-2$. For $g=3$ the value is $2-6=-4$, and for the sphere $g=0$ it is 2. For a compact orientable surface of genus 1 with 2 boundary components, the Euler characteristic is $2-2\cdot1-2=-2$, and the tangent bundle Euler number relative to the boundary gives the same value.

## Counterexample

On a nonorientable surface such as the real projective plane $\mathbb{RP}^2$ there is no integral Euler class of the tangent bundle with ordinary integer coefficients because the tangent bundle is not orientable; one uses the twisted Euler class or $w_2$. Also, the Euler class of an oriented odd-rank real bundle vanishes rationally: orientation reversal changes its sign, and the fiber dimension is odd so the rational class must be zero.

## Common misconceptions

The Euler class is not defined for nonorientable real bundles without twisted coefficients, and for odd-rank real bundles it vanishes rationally. Also, vanishing of the Euler class is necessary but not sufficient in general for a nowhere-zero section when the rank is smaller than the dimension of the base; obstruction theory has higher obstructions in general, though for the top-rank case on a closed oriented manifold the Euler class is the primary obstruction.

## Related concepts

Builds on characteristic classes, Gauss-Bonnet and Chern classes. It leads to Poincare-Hopf, index theory and the Gauss-Bonnet-Chern theorem in higher dimensions.
