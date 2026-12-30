# Kan extensions

Kan extensions generalize limits, colimits, adjoints and restriction of scalars by extending a functor along another functor. The left Kan extension is defined by a universal natural transformation and computed as a colimit over a comma category; the right Kan extension is its dual and computed as a limit. This lesson defines Kan extensions, computes them along the functor from a discrete category to the terminal category and counts natural transformations in examples.

## Definition and notation

Let $K:\mathcal{C}\to\mathcal{D}$ and $F:\mathcal{C}\to\mathcal{E}$ be functors. A **left Kan extension** of $F$ along $K$ is a functor $L:\mathcal{D}\to\mathcal{E}$ with a natural transformation $\eta:F\Rightarrow L\circ K$ universal among such pairs: for every $G:\mathcal{D}\to\mathcal{E}$ and natural transformation $\alpha:F\Rightarrow G\circ K$ there is a unique natural transformation $\beta:L\Rightarrow G$ with $\beta_K\circ\eta=\alpha$. The **right Kan extension** is the dual notion with $\varepsilon:R\circ K\Rightarrow F$.

## Left Kan extension as colimit

Let $K:D_n\to\mathbf{1}$ be the unique functor from the discrete category on $n$ objects to the terminal category and let $F:D_n\to\mathbf{Set}$ assign a $k$-element set to each object. The left Kan extension of $F$ along $K$ evaluated at the unique object is the colimit of $F$, which is the coproduct of $n$ copies of a $k$-element set. Hence it has $nk$ elements.

## Right Kan extension as limit

With the same $K$ and $F$, the right Kan extension of $F$ along $K$ at the unique object is the limit of $F$, namely the product of $n$ copies of a $k$-element set. It has $k^n$ elements. For $n=3$ and $k=2$, the right Kan extension has $2^3=8$ elements while the left Kan extension has 6 elements.

## Kan extensions and natural transformations

Kan extensions can be characterized by natural isomorphisms of functor categories: $\operatorname{Nat}(LF,G)\cong\operatorname{Nat}(F,G\circ K)$ for left Kan extensions. Counting natural transformations on discrete categories illustrates the adjunction. If $F:D_n\to\mathbf{Set}$ assigns a $k$-element set to each object and $G$ is constant with value an $m$-element set, then a natural transformation $F\Rightarrow G$ is an independent function from a $k$-element set to an $m$-element set at each of the $n$ objects, giving $(m^k)^n=m^{kn}$ transformations.

## Theorem and proof sketch

**Proposition.** Left Kan extensions along functors into the terminal category are colimits and right Kan extensions along such functors are limits; both are unique up to unique isomorphism.

- Proof. Let $K:\mathcal{C}\to\mathbf{1}$. A left Kan extension of $F:\mathcal{C}\to\mathcal{E}$ along $K$ is a functor $L:\mathbf{1}\to\mathcal{E}$, equivalently an object $L(*)$ of $\mathcal{E}$, together with a natural transformation $\eta:F\Rightarrow L\circ K$, which is a cocone from $F$ to $L(*)$. Universality says that for every object $E$ and cocone $\alpha:F\Rightarrow E$ there is a unique morphism $L(*)\to E$ compatible with $\eta$ and $\alpha$. This is precisely the universal property of a colimit. The right Kan statement is identical with cones and limits. Uniqueness of Kan extensions follows from the uniqueness of universal objects or directly by the standard two-extension argument.

## Worked example

Let $D$ be discrete on 4 objects and $F:D\to\mathbf{Set}$ assign a 3-element set to each object. The left Kan extension along $D\to\mathbf{1}$ has $4\cdot3=12$ elements at the unique object and the right Kan extension has $3^4=81$ elements. If $G$ is constant with a 2-element set, the number of natural transformations $F\Rightarrow G$ is $(2^3)^4=8^4=4096$, which also counts maps from $F$ to $G$ and matches the universal property of the left Kan extension applied to $G$.

## Counterexample and common mistake

Kan extensions do not always exist for arbitrary functors between large categories; existence requires certain colimits or limits to exist in the target, such as cocompleteness for left Kan extensions along small functors. Even in complete categories, the pointwise formula involves comma categories and may produce large objects if the index category is large, so set-theoretic care is needed.

### Common mistake

A common mistake is to confuse left Kan extension with restriction along $K$. Restriction sends a functor on $\mathcal{D}$ to its composite with $K$, going in the opposite direction to extension. Kan extension is left or right adjoint to restriction, not the same operation; keeping the direction of the natural transformation in the universal property distinguishes left from right.

## Related concepts

This lesson builds on adjunctions, limits and colimits. It leads to density theorems, derived functors, sheafification and the construction of free categories and monads.
