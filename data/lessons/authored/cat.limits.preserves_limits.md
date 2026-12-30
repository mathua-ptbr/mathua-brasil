# Preservation of limits

A functor preserves limits when it carries limiting cones to limiting cones. Right adjoints always preserve limits and many familiar functors such as products and hom functors preserve limits in one variance. This lesson defines preservation of limits, computes images of products and pullbacks under limit-preserving functors and proves the general preservation statement for representable functors.

## Definition and notation

A functor $F:\mathcal{C}\to\mathcal{D}$ **preserves limits** of a shape $I$ if whenever $(L,\lambda_i)$ is a limit of a diagram $D:I\to\mathcal{C}$, the image cone $(F(L),F(\lambda_i))$ is a limit of $F\circ D$ in $\mathcal{D}$. It **preserves all limits** if it preserves limits of every small shape. Dually, preservation of colimits is defined via cocones.

## Preservation of products

If $F$ preserves products, then for any objects $A,B$ the canonical map $F(A\times B)\to F(A)\times F(B)$ is an isomorphism. Consequently, if $F$ sends an $a$-element set $A$ to a set of $p$ elements and a $b$-element set $B$ to a set of $q$ elements, then $F(A\times B)$ has $pq$ elements. The cardinalities of $A$ and $B$ do not directly appear in the product formula except through the images under $F$.

## Preservation of powers

If $F$ preserves products and sends a $k$-element set to a set of $m$ elements, then it sends the $n$-fold product of a $k$-element set to the $n$-fold product of an $m$-element set. The $n$-fold product of a $k$-element set has $k^n$ elements, while its image has $m^n$ elements. This is why a functor preserving finite products satisfies $F(A^n)\cong F(A)^n$.

## Preservation of pullbacks

The functor $F(X)=X\times X$ on sets is the diagonal product functor and preserves limits because limits commute with limits. If a pullback $P$ of two maps over a $c$-element base has fibers of sizes $p$ and $q$ over each base point, then $|P|=cpq$ and $F(P)=P\times P$ has $(cpq)^2$ elements. This illustrates how a limit-preserving functor transports a limit cardinality by applying the same construction to the limit object.

## Theorem and proof sketch

**Theorem.** Every representable hom functor $\operatorname{Hom}(c,-):\mathcal{C}\to\mathbf{Set}$ preserves limits and every right adjoint preserves limits.

- Proof. For the hom functor, a limit cone $(L,\lambda_i)$ of $D$ gives a cone $\operatorname{Hom}(c,L)\to\operatorname{Hom}(c,D(i))$ by postcomposition. A cone from a set $X$ into $\operatorname{Hom}(c,D(i))$ is a family of functions $X\to\operatorname{Hom}(c,D(i))$, equivalently a family of morphisms $c\to D(i)$ indexed by $X$ and natural in $X$; the limit property of $L$ supplies a unique morphism $c\to L$ for each point of $X$, which is a unique function $X\to\operatorname{Hom}(c,L)$. Hence the image cone is limiting. For a right adjoint $G$ with left adjoint $F$, the adjunction bijection $\operatorname{Hom}(F(-),-)\cong\operatorname{Hom}(-,G(-))$ converts cones into cones and shows $G$ takes limiting cones to limiting cones.

## Worked example

If a limit-preserving functor $F$ sends a 3-element set to a 5-element set and a 4-element set to a 2-element set, then $F(A\times B)$ has $5\cdot2=10$ elements. A functor preserving products that sends a 2-element set to a set of 3 elements sends the product of 4 copies of a 2-element set to a set of $3^4=81$ elements. Applying $F(X)=X\times X$ to a pullback of cardinality $2\cdot3\cdot4=24$ gives a set of cardinality $24^2=576$.

## Counterexample and common mistake

A left adjoint does not generally preserve limits. The free group functor from sets to groups is a left adjoint and preserves coproducts, sending a disjoint union of generating sets to a free product, but it does not preserve products: the free group on a product of two sets is not the product of the free groups. Similarly the forgetful functor from groups to sets preserves limits but not all colimits.

### Common mistake

A common mistake is to assume that every functor preserves limits because it preserves identities and composition. Preservation of limits is an extra exactness condition. For example the functor $A\mapsto A\otimes\mathbb{Z}/2$ on abelian groups preserves finite direct sums and finite direct sums are finite products in abelian groups, but it does not preserve equalizers: the kernel of multiplication by 2 on $\mathbb{Z}$ is 0, while the kernel of multiplication by 2 on $\mathbb{Z}/2$ is $\mathbb{Z}/2$. Thus preserving products alone does not imply preserving all limits.

## Related concepts

This lesson builds on limits and adjunctions. It leads to right adjoints preserving limits, exact functors, sheaf conditions and the preservation of limits by the Yoneda embedding.
