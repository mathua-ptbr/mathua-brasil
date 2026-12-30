# Categorical products

A product of a family of objects is the universal object equipped with projections to each factor such that every cone factors uniquely through it. In sets it is the Cartesian product, in thin categories it is the meet and in categories of algebraic structures it is often the underlying product with componentwise operations. This lesson defines products, counts them in sets and thin categories and proves their universal property.

## Definition and notation

Let $\{A_i\}_{i\in I}$ be a family of objects in a category $\mathcal{C}$. A **product** is an object $P$ together with morphisms $\pi_i:P\to A_i$ such that for every object $X$ and every family of morphisms $g_i:X\to A_i$ there is a unique morphism $g:X\to P$ with $\pi_i\circ g=g_i$ for all $i$. The maps $\pi_i$ are the **projections**.

## Universal property and finite products

In the category of sets the product of $n$ sets each of cardinality $k$ is the Cartesian product of $n$-tuples, having $k^n$ elements. The projections recover each coordinate. The universal property states that a family of maps from a set $X$ into the factors is the same thing as a single map from $X$ into the product.

## Morphisms into a product

By the universal property, a morphism from a set $X$ of cardinality $a$ into a product of $n$ sets each of cardinality $k$ corresponds to an $n$-tuple of morphisms $X\to A_i$. There are $k^a$ maps from $X$ to each factor, so the number of maps into the product is $(k^a)^n=k^{an}$. Equivalently the product has $k^n$ elements and a map from $X$ chooses one element for each of the $a$ points, also giving $(k^n)^a=k^{an}$.

## Products in thin categories

In a thin category at most one morphism exists between any two objects, so a product of two objects is simply their greatest lower bound or meet. In a chain with $n$ objects the meet is the minimum and the number of ordered pairs $(x,y)$ with minimum equal to the $c$-th object is $(n-c+1)^2-(n-c)^2=2(n-c)+1$. In a product of chains of $a$ and $b$ elements the meets are coordinatewise, so the count for the bottom element is $(2a-1)(2b-1)$.

## Theorem and proof sketch

**Theorem.** Products are unique up to unique isomorphism and a morphism into a product is determined by its projections.

- Proof. Suppose $(P,\pi_i)$ and $(P',\pi'_i)$ are both products. Applying the universal property of $P$ to the cone $(P',\pi'_i)$ gives a unique $u:P'\to P$ with $\pi_i\circ u=\pi'_i$. Applying the property of $P'$ to $(P,\pi_i)$ gives a unique $v:P\to P'$ with $\pi'_i\circ v=\pi_i$. Then $\pi_i\circ(u\circ v)=\pi'_i\circ v=\pi_i$ and uniqueness of the factorization of $(P,\pi_i)$ through $P$ gives $u\circ v=1_P$. Symmetrically $v\circ u=1_{P'}$, so $u$ is an isomorphism. If $f,g:X\to P$ satisfy $\pi_i\circ f=\pi_i\circ g$ for all $i$, then $f$ and $g$ are two factorizations of the same cone, so $f=g$.

## Worked example

In $\mathbf{Set}$, a product of 3 sets each of size 4 has $4^3=64$ elements. The number of functions from a 2-element set into this product is $(4^3)^2=4^6=4096$. In a thin category from the product of a 3-element chain and a 4-element chain, the number of ordered pairs of objects whose categorical product is the bottom element is $(2\cdot3-1)(2\cdot4-1)=5\cdot7=35$.

## Counterexample and common mistake

The product in the category of groups is the direct product with componentwise multiplication, not the free product. The free product has the universal property of a coproduct, not a product. Confusing the two is a common source of error because both underlying constructions look like tuples or words in the underlying sets.

### Common mistake

A common mistake is to count a product of $n$ sets of size $k$ as $nk$ elements, which is the cardinality of the coproduct. A product is a choice of one element from each factor for a single element, giving $k^n$; a coproduct is a choice of one summand and one element in it, giving $nk$. Always match the formula to the projections universal property.

## Related concepts

This lesson builds on universal properties and initial and terminal objects. It leads to coproducts, pullbacks, limits of diagrams and preservation of limits by functors.
