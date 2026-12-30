# Hom functors

For a fixed object in a category, the morphisms out of it form a covariant functor to sets, while the morphisms into it form a contravariant functor to sets. These hom functors are the basic probes of category theory and the objects of the Yoneda embedding. This lesson defines both hom functors, describes their action on morphisms and computes the size of hom functors in finite categories and chains.

## Definition and notation

Let $\mathcal{C}$ be a locally small category and $c$ an object. The **covariant hom functor** $\operatorname{Hom}(c,-):\mathcal{C}\to\mathbf{Set}$ sends an object $x$ to $\operatorname{Hom}(c,x)$ and a morphism $f:x\to y$ to the function $f\circ(-):\operatorname{Hom}(c,x)\to\operatorname{Hom}(c,y)$. The **contravariant hom functor** $\operatorname{Hom}(-,c):\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$ sends $x$ to $\operatorname{Hom}(x,c)$ and a morphism $f:x\to y$ to precomposition $(-)\circ f:\operatorname{Hom}(y,c)\to\operatorname{Hom}(x,c)$.

## Covariant and contravariant hom functors

Both hom functors are functors because composition is associative and identities act trivially. For a finite category with $n$ objects, $k$ endomorphisms at each object and $m$ morphisms into a fixed object $c$ from each other object, the covariant hom functor at $c$ collects $k$ endomorphisms of $c$ and $m$ morphisms to each of the $n-1$ other objects. The total number of elements across all objects is therefore $k+(n-1)m$. The contravariant hom functor at $c$ has the same total when $m$ counts morphisms into $c$ from each other object.

## Hom functor action on morphisms

On morphisms, the covariant hom functor sends $f:x\to y$ to the map $f_*:g\mapsto f\circ g$. The contravariant hom functor sends $f:x\to y$ to $f^*:h\mapsto h\circ f$ in the opposite direction. Functoriality amounts to the identities $(g\circ f)_*=g_*\circ f_*$ and $(g\circ f)^*=f^*\circ g^*$. In a finite category these maps act between finite sets of morphisms and their injectivity or surjectivity encodes whether $f$ is a monomorphism or epimorphism.

## Hom functors on thin categories

In the thin category of a chain with $n$ objects numbered $1<\dots<n$, the hom-set $\operatorname{Hom}(c,y)$ is a singleton when $c\le y$ and empty otherwise. For the $i$-th object $c$, the covariant hom functor is nonempty at exactly the objects numbered $i,i+1,\dots,n$, so across all objects it has $n-i+1$ elements. This simple support pattern makes thin categories a clean laboratory for hom-functor calculations.

## Theorem and proof sketch

**Proposition.** The covariant hom functor preserves the composition order and identities and for every morphism $f:x\to y$ the induced map $f_*$ is injective exactly when $f$ is a monomorphism.

- Proof. If $f:x\to y$ and $g:y\to z$, then for $h:c\to x$ we have $(g\circ f)_*(h)=(g\circ f)\circ h=g\circ(f\circ h)=g_*(f_*(h))$, using associativity. Also $(1_x)_*(h)=1_x\circ h=h$. For the second claim, $f_*$ is injective when $f\circ g_1=f\circ g_2$ for parallel $g_1,g_2:c\to x$ implies $g_1=g_2$, which is the cancellation definition of a monomorphism for all test objects $c$. Conversely if $f_*$ is injective for every $c$, taking $c$ arbitrary gives left cancellation, so $f$ is a monomorphism.

## Worked example

In a finite category with 4 objects, 2 endomorphisms at each object and 3 morphisms from a fixed object $c$ to each other object, the covariant hom functor at $c$ has $2+3\cdot3=11$ elements across all objects. For the contravariant hom functor into a fixed $c$ with the same data, the count is also $2+3\cdot3=11$. In the chain category with 6 objects, the covariant hom functor at the 2-nd object has $6-2+1=5$ elements across all objects.

## Counterexample and common mistake

Representable functors need not have finite values in general. For example $\operatorname{Hom}_{\mathbf{Set}}(\{*\},-)$ is naturally isomorphic to the identity functor on sets and takes infinite values on infinite sets, so the finite counts above apply only to the finite categories stated. Even on a finite category the hom functor can have empty values, as happens when $c$ is not below a given object in a thin category.

### Common mistake

A common mistake is to define $\operatorname{Hom}(c,-)$ with the codomain fixed rather than the domain. The covariant hom functor fixes the domain $c$ and varies the codomain; the contravariant hom functor fixes the codomain $c$ and varies the domain. Swapping them reverses the direction of the induced maps on morphisms.

## Related concepts

This lesson builds on covariant and contravariant functors. It leads to representable functors, the Yoneda lemma, the Yoneda embedding and the definition of adjunction through hom-set bijections.
