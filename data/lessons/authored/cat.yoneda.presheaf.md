# Presheaves

A presheaf on a category is a contravariant functor into sets, so it assigns a set of sections to each object and restriction maps to each morphism. Presheaves appear as sheaves, as the values of the Yoneda embedding and as the objects of the functor category that realizes any category concretely. This lesson defines presheaves, counts them on discrete and thin categories and studies natural transformations between them.

## Definition and notation

A **presheaf** on a small category $\mathcal{C}$ with values in a category $\mathcal{D}$ is a functor $F:\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$. When $\mathcal{D}=\mathbf{Set}$, it assigns to each object $c$ a set $F(c)$ and to each morphism $f:c\to d$ a restriction map $F(f):F(d)\to F(c)$ satisfying $F(1_c)=1_{F(c)}$ and $F(g\circ f)=F(f)\circ F(g)$.

## Presheaves as contravariant functors

If $\mathcal{C}$ is a discrete category on $n$ objects, there are no nonidentity morphisms, so a presheaf into sets is just a choice of one set for each object. If each object chooses a subset from a fixed $k$-element set, then each object has $2^k$ choices and independence over the $n$ objects gives $(2^k)^n=2^{nk}$ presheaves. More generally a presheaf into a discrete category on $m$ objects has $m^n$ objects.

## Presheaves valued in a poset

A presheaf from a thin category $\mathcal{C}$ to a chain category $\mathcal{D}$ is a contravariant functor between thin categories, hence an order-reversing map. For a chain with $n$ elements as source and a chain with $m$ elements as target, order-reversing maps are in bijection with order-preserving maps by reversing the target. The number is therefore $\binom{n+m-1}{n}$.

## Natural transformations of presheaves

A morphism of presheaves is a natural transformation. On the discrete category with $n$ objects, suppose $F$ assigns a $k$-element set to each object and $G$ assigns an $m$-element set to each object. A natural transformation has a component function $F(i)\to G(i)$ at each object, giving $m^k$ choices per object and the discrete source has no naturality constraints. Hence there are $(m^k)^n=m^{kn}$ natural transformations from $F$ to $G$.

## Theorem and proof sketch

**Proposition.** Presheaves on $\mathcal{C}$ with values in $\mathcal{D}$ form a category with natural transformations as morphisms and the Yoneda embedding sends each object to a representable presheaf.

- Proof. Composition of natural transformations is componentwise composition of morphisms in $\mathcal{D}$, so associativity and identities follow from those of $\mathcal{D}$. For an object $A$ of $\mathcal{C}$, the assignment $x\mapsto\operatorname{Hom}_{\mathcal{C}}(x,A)$ is functorial because precomposition reverses arrows and preserves composition and identities. Thus it is a presheaf and a morphism $A\to B$ gives a natural transformation by postcomposition.

## Worked example

For a discrete category on 3 objects, choosing a subset of a fixed 2-element set at each object gives $(2^2)^3=4^3=64$ presheaves. The number of presheaves from a chain of 3 elements to a chain of 4 elements is $\binom{3+4-1}{3}=\binom{6}{3}=20$. On a discrete category on 2 objects, presheaves with 2-element values and 3-element values have $(3^2)^2=81$ natural transformations between them.

## Counterexample and common mistake

Not every presheaf is representable. The constant presheaf with value the empty set on a nonempty category is not representable because any representable presheaf has a section $1_A$ at $A$, so its value at $A$ is nonempty. The representable presheaves form a full subcategory of the presheaf category but do not exhaust it.

### Common mistake

A common mistake is to call presheaves covariant functors on $\mathcal{C}$. By convention a presheaf is contravariant, $F:\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$, so restriction maps go backwards along morphisms. Confusing presheaves with covariant functors reverses the order of composition in every restriction equation.

## Related concepts

This lesson builds on contravariant functors and functor categories. It leads to presheaf categories, sheaves on topological spaces, the Yoneda embedding and the category of elements.
