# Universal properties

A universal property characterizes an object by a bijection of hom-sets or by a unique factorization through a universal morphism. Products, coproducts, equalizers and terminal objects are all examples. This lesson states the universal property of products and coproducts in sets, counts their elements and explains how maps into a product correspond to tuples of maps.

## Definition and notation

Given a diagram $D$, a **cone** with apex $x$ is a family of morphisms $f_i:x\to D_i$ compatible with every arrow in the diagram. A **limit** is a terminal cone: for every cone $(g_i)$ with apex $y$ there is a unique morphism $u:y\to x$ with $f_i\circ u=g_i$ for all $i$. A **colimit** is the dual initial cocone. In particular a **product** is the limit of a discrete diagram and a **coproduct** is its colimit.

## Universal property of products

In $\mathbf{Set}$ the product of a family of sets $A_1,\dots,A_n$ is their Cartesian product, with projections to each factor. It satisfies the universal property that for every set $X$ and maps $g_i:X\to A_i$ there is a unique map $X\to\prod_i A_i$ whose $i$-th component is $g_i$. If each $A_i$ has $k$ elements, the product has $k^n$ elements because an element is an $n$-tuple choosing one element from each factor independently.

## Universal property of coproducts

In $\mathbf{Set}$ the coproduct of sets $A_1,\dots,A_n$ is their disjoint union, with canonical inclusions. For every set $Y$ and maps $h_i:A_i\to Y$ there is a unique map $\coprod_i A_i\to Y$ restricting to $h_i$ on each summand. If each $A_i$ has $k$ elements, the coproduct has $nk$ elements. This is the dual universal property to the product.

## Cones and maps into products

Forming a map from a set $X$ into a product of $n$ sets each of size $k$ is equivalent to giving $n$ maps from $X$ into a $k$-element set. If $|X|=a$, the product has $k^n$ elements and a map from $X$ into it chooses one of those elements at each of the $a$ points, so there are $(k^n)^a=k^{na}$ maps. The universal property is what turns the construction of a map into a tuple of coordinate maps.

## Theorem and proof sketch

**Theorem.** In any category, products are unique up to a unique isomorphism and a morphism into a product is determined by its components.

- Proof. Suppose $(P,p_i)$ and $(Q,q_i)$ are both products of the same diagram. By the universal property of $P$ applied to the cone $(Q,q_i)$ there is a unique $u:Q\to P$ with $p_i\circ u=q_i$. By the universal property of $Q$ applied to $(P,p_i)$ there is a unique $v:P\to Q$ with $q_i\circ v=p_i$. Then $p_i\circ(u\circ v)=q_i\circ v=p_i$, so $u\circ v$ and $1_P$ are both factorizations of the cone $(P,p_i)$ through $P$; uniqueness gives $u\circ v=1_P$. Similarly $v\circ u=1_Q$, so $u$ and $v$ are inverse isomorphisms. For the second claim, two maps $f,g:X\to P$ with $p_i\circ f=p_i\circ g$ for all $i$ are both factorizations of the same cone, hence $f=g$.

## Worked example

In $\mathbf{Set}$ the product of 3 sets each of size 4 has $4^3=64$ elements. A product of 3 sets each of size 4 has $3\cdot4=12$ elements as a coproduct. The number of maps from a 2-element set into the product is $64^2=4^6=4096$, while the number of maps from the coproduct into a 5-element set is $5^{12}$.

## Counterexample and common mistake

In the category of vector spaces over a field, the product and coproduct of two finite-dimensional spaces happen to be isomorphic as vector spaces, both being the direct sum. In the category of groups the coproduct is the free product, which is much larger than the direct product. This shows that the universal property must be checked in the specific category rather than assumed from underlying sets.

### Common mistake

A common error is to confuse a product with a coproduct when working with sets, counting $nk$ instead of $k^n$. In a product a tuple selects one element in each factor, giving $k^n$; in a coproduct one element is placed in one summand, giving $nk$. Remembering which universal property involves projections and which involves inclusions prevents the swap.

## Related concepts

This lesson builds on isomorphisms and split morphisms. It leads to categorical products, coproducts, limits, colimits and the universal properties that define adjoint functors.
