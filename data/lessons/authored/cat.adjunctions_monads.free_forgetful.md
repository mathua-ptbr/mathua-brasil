# Free-forgetful adjunctions

Free constructions are left adjoints to forgetful functors and the adjunction says that a map out of a free object is the same as a choice of images for its generators. The free vector space functor from sets to vector spaces over a finite field gives a completely finite example with explicit cardinalities. This lesson defines free-forgetful adjunctions, counts linear maps out of free vector spaces and verifies the adjunction bijection on finite sets.

## Definition and notation

Let $F:S\mapsto F(S)$ be the functor sending a set $S$ to the vector space with basis $S$ over a field $k$ and let $U$ be the forgetful functor from vector spaces to sets. The **free-forgetful adjunction** $F\dashv U$ is witnessed by the natural bijection $$\operatorname{Hom}_{\mathrm{Vect}}(F(S),V)\cong\operatorname{Hom}_{\mathbf{Set}}(S,U(V)),$$ sending a linear map to its restriction to the basis elements and a function to its unique linear extension.

## Free vector spaces and forgetful functor

If the field has $q$ elements and $S$ has $n$ elements, the free vector space $F(S)$ has dimension $n$ over $k$, hence has $q^n$ elements. For example over $\mathbb{F}_2$ on a 3-element set, the free vector space has $2^3=8$ elements, including the zero vector. The unit of the adjunction is the inclusion $S\to U(F(S))$ sending each element to itself as a basis vector.

## Linear maps from a free vector space

A linear map from $F(S)$ to a vector space $V$ is determined by its values on the basis $S$ and conversely any assignment $S\to V$ extends uniquely to a linear map. If $\dim V=m$ over $\mathbb{F}_q$, then $|V|=q^m$, so there are $(q^m)^n=q^{mn}$ linear maps $F(S)\to V$. The adjunction bijection converts this count into the number of arbitrary functions from the $n$-element set $S$ to the $q^m$-element underlying set of $V$, which is also $(q^m)^n$.

## Nonzero elements and the unit

The image of the unit $\eta_S:S\to F(S)$ consists of the $n$ basis vectors, which are nonzero. The whole free vector space has $q^n$ elements, so it has $q^n-1$ nonzero elements. The extra nonzero elements outside the image of the unit are linear combinations of basis vectors. Over $\mathbb{F}_2$ on a 2-element set, the free space has 4 elements and 3 nonzero elements, while the unit image has only the 2 basis vectors.

## Theorem and proof sketch

**Theorem.** The free vector space functor $F$ is left adjoint to the forgetful functor $U$ and the unit $\eta_S:S\to U(F(S))$ is the canonical inclusion of a basis.

- Proof. For any finite set $S$ and vector space $V$, map a linear transformation $T:F(S)\to V$ to its restriction $T\circ\eta_S\in\operatorname{Hom}_{\mathbf{Set}}(S,U(V))$. Given a function $f:S\to U(V)$, there is a unique linear extension $\widetilde{f}:F(S)\to V$ defined on finite linear combinations by $\widetilde{f}(\sum c_s s)=\sum c_s f(s)$. Uniqueness follows because the basis elements span $F(S)$ and linearity makes $\widetilde{f}$ well-defined. The two constructions are inverse, proving the bijection; naturality in $S$ and $V$ is immediate from the definitions of precomposition and postcomposition.

## Worked example

Over $\mathbb{F}_3$, let $S$ have 2 elements and let $V$ have dimension 2. Then $|V|=3^2=9$ and there are $9^2=81$ linear maps from the 2-dimensional free vector space to $V$. The free vector space on $S$ has $3^2=9$ elements and 8 nonzero elements. The image of the unit contains the 2 basis vectors.

## Counterexample and common mistake

A forgetful functor need not have a left adjoint in every category. For example the forgetful functor from fields to sets fails to have a left adjoint because there is no free field on an arbitrary set of generators: adding two generators in a field is required to be invertible and field axioms involve inverses for all nonzero elements, which cannot be freely generated without equations that destroy freeness.

### Common mistake

A common mistake is to count linear maps out of a free vector space by arbitrary functions on the vector space rather than on the basis. A linear map is determined by its values on a basis, giving $|V|^n$ maps; arbitrary functions on the whole $q^n$-element space would number $|V|^{q^n}$, which is much larger. The adjunction uses the generating set $S$, not the entire free vector space.

## Related concepts

This lesson builds on adjoint functors and concrete categories. It leads to free groups, free modules, free algebras, monads from adjunctions and universal algebra.
