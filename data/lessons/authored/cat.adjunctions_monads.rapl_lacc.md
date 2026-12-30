# Right adjoints preserve limits

Right adjoints preserve limits and left adjoints preserve colimits. This fundamental theorem explains why forgetful functors create or preserve limits and why free functors preserve coproducts. This lesson states and proves the preservation theorem, applies it to products and coproducts in sets and computes images of pullbacks under right adjoints and left adjoints.

## Definition and notation

Let $F:\mathcal{C}\to\mathcal{D}$ be left adjoint to $G:\mathcal{D}\to\mathcal{C}$. Then $G$ preserves all limits that exist in $\mathcal{D}$ and $F$ preserves all colimits that exist in $\mathcal{C}$. Equivalently, limits in $\mathcal{D}$ that exist are carried by $G$ to limits in $\mathcal{C}$, while colimits in $\mathcal{C}$ that exist are carried by $F$ to colimits in $\mathcal{D}$. In particular $G$ preserves products, pullbacks and terminal objects, while $F$ preserves coproducts, pushouts and initial objects.

## Right adjoints preserve limits

A right adjoint $R:\mathbf{Set}\to\mathbf{Set}$ that sends a $k$-element set to a set of $m$ elements preserves the $n$-fold product of a $k$-element set. That product has $k^n$ elements and its image under $R$ is isomorphic to the $n$-fold product of an $m$-element set, which has $m^n$ elements. The preservation theorem guarantees the isomorphism without needing to know the internal definition of $R$.

## Left adjoints preserve colimits

A left adjoint $L:\mathbf{Set}\to\mathbf{Set}$ that sends a $k$-element set to a set of $m$ elements preserves the $n$-fold coproduct of a $k$-element set. That coproduct has $nk$ elements and its image is the coproduct of $n$ copies of an $m$-element set, with $nm$ elements. Thus preservation of coproducts determines the image cardinality from the image of one summand.

## Preservation of pullbacks

The exponential functor $R(Y)=Y^2$ on sets, sending $Y$ to the set of functions from a two-element set to $Y$, is right adjoint to the product functor $X\mapsto X\times2$. Therefore $R$ preserves limits, including pullbacks. If a pullback $P$ has fibers of sizes $p$ and $q$ over each of $c$ base points, then $|P|=cpq$ and $|R(P)|=|P^2|=(cpq)^2$.

## Theorem and proof sketch

**Theorem.** If $F\dashv G$, then $G$ preserves all limits and $F$ preserves all colimits.

- Proof. Let $D:I\to\mathcal{D}$ be a diagram with limit cone $(L,\lambda_i)$ and let $G:\mathcal{D}\to\mathcal{C}$ be right adjoint to $F$. To show $(G(L),G(\lambda_i))$ is a limit of $G\circ D$, let $(X,\mu_i)$ be any cone over $G\circ D$ in $\mathcal{C}$. By the adjunction, the morphisms $\mu_i$ correspond to morphisms $\mu_i^{\flat}:F(X)\to D(i)$ in $\mathcal{D}$ forming a cone over $D$. The limit property of $L$ gives a unique morphism $h^{\flat}:F(X)\to L$ with $\lambda_i\circ h^{\flat}=\mu_i^{\flat}$ for all $i$. Under the adjunction this corresponds to a unique $h:X\to G(L)$ with $G(\lambda_i)\circ h=\mu_i$, showing that $(G(L),G(\lambda_i))$ is limiting. The colimit statement is dual and uses the same adjunction bijection in the opposite direction.

## Worked example

Let $R:\mathbf{Set}\to\mathbf{Set}$ be a right adjoint sending a 2-element set to a 4-element set. The product of 3 copies of a 2-element set has $2^3=8$ elements and its image under $R$ is isomorphic to the product of 3 copies of a 4-element set, which has $4^3=64$ elements. Let $L:\mathbf{Set}\to\mathbf{Set}$ be a left adjoint sending a 3-element set to a 2-element set; the coproduct of 4 copies of a 3-element set has 12 elements and its image has $4\cdot2=8$ elements. For $R(Y)=Y^2$ applied to a pullback of cardinality $2\cdot3\cdot2=12$, the image has $12^2=144$ elements.

## Counterexample and common mistake

A left adjoint does not generally preserve limits and a right adjoint does not generally preserve colimits. The free group functor from sets to groups is a left adjoint and preserves coproducts, but it does not preserve products: the free group on $A\times B$ is not the product of the free groups on $A$ and $B$. Dually the forgetful functor from groups to sets is a right adjoint and preserves products, but it fails to preserve coproducts because the underlying set of a free product is much larger than the disjoint union of underlying sets.

### Common mistake

A common mistake is to assert that any functor preserving products also preserves all limits. Products alone do not enforce equalizers or pullbacks; a functor can preserve finite products and still fail to preserve equalizers. The right-adjoint theorem is stronger because it uses the full hom-set adjunction, not just preservation of one shape of limits.

## Related concepts

This lesson builds on adjunctions, limits and colimits. It leads to continuous functors, geometric morphisms, exactness conditions in abelian categories and the adjoint functor theorem.
