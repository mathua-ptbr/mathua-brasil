# Covariant functors

A covariant functor transports objects and morphisms from one category to another while preserving identities and composition. It is the categorical notion of a structure-preserving map between categories and it turns diagrams in the source into diagrams in the target. This lesson defines covariant functors, counts them on discrete categories, thin categories and one-object categories and proves the basic composition law.

## Definition and notation

A **covariant functor** $F:\mathcal{C}\to\mathcal{D}$ assigns an object $F(x)$ of $\mathcal{D}$ to every object $x$ of $\mathcal{C}$ and a morphism $F(f):F(x)\to F(y)$ to every morphism $f:x\to y$ in $\mathcal{C}$. It satisfies $F(1_x)=1_{F(x)}$ for every object and $F(g\circ f)=F(g)\circ F(f)$ for every composable pair. A functor from a category to itself is an **endofunctor**.

## Functoriality and discrete categories

A functor from the discrete category on $n$ objects has no composition equations to check beyond preserving the identity of each object. It is therefore determined by an arbitrary choice of one of the $m$ objects in a target discrete category for each of the $n$ source objects, giving $m^n$ functors. More generally, functoriality means that every commuting diagram in the source maps to a commuting diagram in the target because the two composites of a diagram are sent to the two composites in the target.

## Functors between thin categories

When source and target are thin categories, a functor exists exactly when the buyer's map on objects is order-preserving: $x\le y$ implies $F(x)\le F(y)$. The morphism sending condition is automatic because each nonempty hom-set is a singleton and the unique arrow must map to the unique arrow. The number of order-preserving maps from a chain of $m$ elements to a chain of $n$ elements is the binomial coefficient $\binom{m+n-1}{m}$.

## Functors between one-object categories

A one-object category is a monoid and a covariant functor between one-object categories is a monoid homomorphism preserving the identity and multiplication. For cyclic groups $C_m$ and $C_n$ viewed as one-object categories, a homomorphism is determined by the image of the generator, which may be any element of $C_n$ whose order divides both $m$ and $n$. The number of such elements is $\gcd(m,n)$, so there are $\gcd(m,n)$ covariant functors $C_m\to C_n$.

## Theorem and proof sketch

**Theorem.** Covariant functors preserve isomorphisms and commute with composition of functors.

- Proof. Let $F:\mathcal{C}\to\mathcal{D}$ be a functor and let $f:x\to y$ have inverse $g:y\to x$. Then $F(g)\circ F(f)=F(g\circ f)=F(1_x)=1_{F(x)}$ and similarly $F(f)\circ F(g)=1_{F(y)}$, so $F(f)$ is an isomorphism with inverse $F(g)$. If $F:\mathcal{C}\to\mathcal{D}$ and $G:\mathcal{D}\to\mathcal{E}$ are functors, then $(G\circ F)(1_x)=G(1_{F(x)})=1_{G(F(x))}$ and $(G\circ F)(g\circ f)=G(F(g)\circ F(f))=G(F(g))\circ G(F(f))$, so $G\circ F$ is a functor.

## Worked example

A covariant functor from the discrete category on 3 objects to the discrete category on 4 objects has $4^3=64$ choices. The number of covariant functors from a chain of 3 elements to a chain of 4 elements is $\binom{3+4-1}{3}=\binom{6}{3}=20$. The number of functors from the cyclic group $C_6$ to the cyclic group $C_9$ viewed as one-object categories is $\gcd(6,9)=3$.

## Counterexample and common mistake

The forgetful functor from groups to sets is covariant, but the power-set construction $X\mapsto\mathcal{P}(X)$ is not covariant in the naive direct-image way for all functions: direct image preserves identity and unions, but direct image of a composition is the composite of direct images only in one order and inverse image is the contravariant construction. Mixing direct and inverse image breaks functoriality.

### Common mistake

A common error is to check only that $F$ sends morphisms to morphisms and forget the composition equation $F(g\circ f)=F(g)\circ F(f)$. For example, sending every object of a category to a fixed object and every morphism to a fixed nonidentity endomorphism of that object fails functoriality because identities must map to identities.

## Related concepts

This lesson builds on categories and composition. It leads to contravariant functors, natural transformations, functor categories and equivalence of categories.
