# Thin categories and monoids

A thin category has at most one morphism between any two objects, so its objects form a preorder and its composition is forced by transitivity. A one-object category is a monoid, linking category theory to algebra. This lesson describes both special cases, counts morphisms in finite preorders and counts functors between thin categories and cyclic monoids.

## Definition and notation

A category is **thin** when each hom-set $\operatorname{Hom}(x,y)$ has at most one element. A thin category whose objects satisfy $x\le y$ exactly when a morphism $x\to y$ exists is a preorder; the identity gives reflexivity and composition gives transitivity. A **monoid** is a category with one object. Its morphisms form a set with an associative binary operation and an identity element and functors between one-object categories are monoid homomorphisms.

## Thin categories as preorders

A finite thin category coming from a partial order has one morphism $x\to y$ for each comparable pair $x\le y$, including the identity pairs $x\le x$. For a chain of $n$ elements there are $n(n+1)/2$ morphisms. For a product of a chain with $a$ elements and a chain with $b$ elements, comparability is coordinatewise, so the number of comparable ordered pairs is $\frac{a(a+1)}{2}\cdot\frac{b(b+1)}{2}$.

## Functors between thin categories

A functor between thin categories preserves identities and composition, which is exactly the condition that it is order-preserving. An order-preserving map from a chain of $m$ elements to a chain of $n$ elements is a nondecreasing sequence of length $m$ with values in $\{1,\dots,n\}$. Stars-and-bars counting gives $\binom{m+n-1}{m}$ such maps. In particular every functor between thin categories is faithful, since each hom-set has at most one element.

## Monoids as one-object categories

Viewing a monoid or group as a one-object category turns monoid homomorphisms into functors. For cyclic groups $C_m$ and $C_n$, a group homomorphism $C_m\to C_n$ sends the generator to an element whose order divides both $m$ and $n$. The number of such elements and hence the number of functors, is $\gcd(m,n)$. This example shows that functor categories and the categorical language apply to ordinary algebra.

## Theorem and proof sketch

**Proposition.** A thin category is a preorder and a functor between thin categories is precisely a monotone map.

- Proof. Define $x\le y$ to mean that $\operatorname{Hom}(x,y)$ is nonempty. The identity morphism gives $x\le x$ and composition of a morphism $x\to y$ with one $y\to z$ gives $x\le z$, so $\le$ is a preorder. Because each hom-set has at most one element, there is nothing to check for equality of composites beyond associativity, which is inherited from the category axioms and is automatic for a relation. A functor $F$ preserves identities and composites, so $x\le y$ implies $F(x)\le F(y)$; conversely any monotone map extends uniquely to a functor by sending the unique arrow to the unique arrow.

## Worked example

A thin category from a chain of 4 elements has $4\cdot5/2=10$ morphisms. The product of a chain of 3 elements and a chain of 2 elements has $(3\cdot4/2)(2\cdot3/2)=6\cdot3=18$ morphisms. The number of order-preserving maps from a 3-element chain to a 4-element chain is $\binom{3+4-1}{3}=\binom{6}{3}=20$. Regard $C_6$ and $C_9$ as one-object categories; the number of functors $C_6\to C_9$ is $\gcd(6,9)=3$.

## Counterexample and common mistake

Not every category with few morphisms is thin. The one-object category whose endomorphisms are the cyclic group of order 3 has three morphisms from the object to itself, so it is a monoid but not a thin category. In a thin category the endomorphism monoid of each object is trivial, containing only the identity.

### Common mistake

A common error is to think that a preorder and a partial order coincide. The thin category associated to a preorder can have distinct isomorphic objects when $x\le y$ and $y\le x$ without $x=y$; its skeleton is the corresponding partial order. Confusing a thin category with an antisymmetric poset causes incorrect counts of morphisms and skeletons.

## Related concepts

This lesson builds on categories and composition and partial orders. It leads to groupoids, skeletons and the Yoneda embedding, which recovers a preorder as a category of presheaves on a small category.
