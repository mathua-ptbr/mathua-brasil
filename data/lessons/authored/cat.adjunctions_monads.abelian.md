# Additive functors and abelian categories

Abelian categories are additive categories in which every morphism has a kernel and a cokernel and every monomorphism and epimorphism is normal. Vector spaces over a field are the prototypical abelian category. Additive functors preserve finite direct sums and zero objects and exactness is measured by kernels and cokernels. This lesson defines additive functors and abelian categories, computes cardinalities of biproducts, kernels and pullbacks over finite fields and proves rank-nullity.

## Definition and notation

An **additive category** is a category enriched over abelian groups in which every finite family of objects has a biproduct. An **abelian category** is an additive category in which every morphism has a kernel and a cokernel and every monomorphism is the kernel of some morphism. An **additive functor** between additive categories preserves addition on hom-sets and finite biproducts. The category $\mathrm{Vect}_k$ of vector spaces over a field $k$ is abelian.

## Additive functors and biproducts

An additive functor preserves finite biproducts, hence sends a direct sum of objects to a direct sum of their images. Over a finite field with $q$ elements, a $k$-dimensional vector space has $q^k$ elements and the direct sum of $n$ copies of a $k$-dimensional space has dimension $nk$. Its cardinality is therefore $q^{nk}$.

## Kernels and rank-nullity

In the category of vector spaces over a field, the kernel of a linear map $f:V\to W$ is the equalizer of $f$ and the zero map and rank-nullity gives $\dim\ker f=\dim V-\operatorname{rank} f$. If $\dim V=n$ over a finite field with $q$ elements and $\operatorname{rank} f=r$, then the kernel has dimension $n-r$ and cardinality $q^{n-r}$. The dimension of the target space does not affect the kernel size once the rank is known, as long as the map exists.

## Pullbacks in vector spaces

In an abelian category pullbacks exist and are computed using kernels. Let $f:V\to W$ be a surjective linear map with $\dim V=v$ and $\dim W=w$ and let $g:U\to W$ be any linear map with $\dim U=u$. The pullback consists of pairs $(v,u)$ with $f(v)=g(u)$. For each of the $q^u$ elements of $U$ there are $|\ker f|=q^{v-w}$ choices of preimage in $V$, so the pullback has cardinality $q^u\cdot q^{v-w}=q^{u+v-w}$.

## Theorem and proof sketch

**Theorem (rank-nullity for abelian categories in vector spaces).** For a linear map $f:V\to W$ over a finite field with $q$ elements, $|\ker f|=q^{\dim V-\operatorname{rank} f}$ and the sequence $0\to\ker f\to V\to\operatorname{im}f\to0$ is an exact sequence in an abelian category.

- Proof. The first isomorphism theorem identifies $V/\ker f$ with the image of $f$, which has dimension $r=\operatorname{rank} f$. Hence $\dim V=\dim\ker f+r$, so $\dim\ker f=n-r$. An $m$-dimensional vector space over a field with $q$ elements has $q^m$ elements because a vector is a choice of $m$ coordinates in $\mathbb{F}_q$, so $|\ker f|=q^{n-r}$. The equalizer of $f$ and 0 is precisely the kernel and the quotient by the kernel is the coequalizer of $f$ and 0, so the sequence of a kernel followed by the coimage is exact in the abelian category sense.

## Worked example

Over $\mathbb{F}_2$, let $V$ have dimension 5, $W$ have dimension 4 and let $f:V\to W$ have rank 3. Then $\dim\ker f=5-3=2$ and $|\ker f|=2^2=4$. The direct sum of 3 copies of a 2-dimensional space over $\mathbb{F}_3$ has dimension 6 and cardinality $3^6=729$. For a surjection $f:V\to W$ with $\dim V=4$, $\dim W=2$ over $\mathbb{F}_2$ and $g:U\to W$ with $\dim U=3$, the pullback has dimension $3+4-2=5$ and cardinality $2^5=32$.

## Counterexample and common mistake

Not every additive category is abelian. The category of torsion-free abelian groups is additive but does not have all cokernels and the category of finitely generated free abelian groups is additive but lacks kernels. Without kernels and cokernels one cannot form exact sequences, so the abelian axioms cannot be relaxed to additivity alone.

### Common mistake

A common mistake is to assume that a functor preserving direct sums is automatically exact. The functor $X\mapsto X\oplus X$ on vector spaces is exact, but the functor $X\mapsto X\otimes A$ is right exact and preserves direct sums while failing to preserve kernels in general. Additivity and preservation of biproducts do not imply preservation of all limits or exactness.

## Related concepts

This lesson builds on functors, limits and adjunctions. It leads to exact sequences, homological algebra, derived functors, Ext and Tor and the Freyd-Mitchell embedding theorem.
