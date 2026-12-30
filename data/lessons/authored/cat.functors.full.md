# Full functors

A full functor is surjective on every hom-set: every morphism between the images of two objects comes from a morphism in the source. Together with faithfulness, fullness characterizes embeddings of categories up to equivalence. This lesson defines fullness, counts full functors between chains and discrete categories and distinguishes fullness from essential surjectivity.

## Definition and notation

A functor $F:\mathcal{C}\to\mathcal{D}$ is **full** when for every pair of objects $x,y$ the map $F_{x,y}:\operatorname{Hom}(x,y)\to\operatorname{Hom}(F(x),F(y))$ is surjective. It is **fully faithful** when every $F_{x,y}$ is bijective. Fullness does not require $F$ to be injective on objects or on morphisms; it only requires that target morphisms between images lift to source morphisms.

## Fullness as surjectivity on hom-sets

In a thin category every hom-set has at most one morphism, so a functor between thin categories is full exactly when the induced order-preserving map does not skip any comparability: whenever $F(x)\le F(y)$ in the target, there must be a morphism $x\to y$ in the source. When the source and target are chains, this makes a full functor a surjective monotone map. The number of surjective monotone maps from an $m$-element chain onto an $n$-element chain is $\binom{m-1}{n-1}$.

## Fully faithful functors between chains

A functor between thin categories is fully faithful exactly when it is order-reflecting: $F(x)\le F(y)$ implies $x\le y$. In chains this forces the map to be strictly increasing, hence injective on objects. A strictly increasing map from an $m$-element chain into an $n$-element chain is determined by choosing $m$ of the $n$ target elements, so the number is $\binom{n}{m}$ when $n\ge m$ and 0 otherwise.

## Fullness on discrete categories

If the source category is discrete, every hom-set between distinct objects is empty and every endomorphism set has only the identity. In a discrete target the same holds, so for every pair of objects the induced map on hom-sets is a bijection between empty sets or between singleton identity sets. Hence every functor from a discrete category to a discrete category is full and there are $m^n$ such functors from $n$ objects to $m$ objects.

## Theorem and proof sketch

**Proposition.** A functor between thin categories is fully faithful if and only if its underlying map on objects is an order-embedding and for chains this is equivalent to being strictly increasing.

- Proof. Let $F$ be a functor between thin categories. If $F$ is fully faithful and $F(x)\le F(y)$, then there is a unique morphism $F(x)\to F(y)$ in the target, which must be the image of a morphism $x\to y$ by fullness. Hence $x\le y$, so $F$ reflects order. Conversely if $F$ reflects order, then $F(x)\le F(y)$ holds exactly when $x\le y$, so each hom-set map is a bijection between a singleton and a singleton or between two empty sets. For a total chain, order reflection forces $x<y$ to imply $F(x)<F(y)$, since $F(x)=F(y)$ would make both $x\le y$ and $y\le x$ true, contradicting distinctness.

## Worked example

A monotone surjection from a 5-element chain onto a 3-element chain is determined by choosing two cut points among the 4 gaps, giving $\binom{4}{2}=6$. A fully faithful functor from a 3-element chain to a 5-element chain is determined by choosing 3 of the 5 elements in increasing order, giving $\binom{5}{3}=10$. A functor from a discrete category on 4 objects to a discrete category on 3 objects has $3^4=81$ choices and all are full.

## Counterexample and common mistake

A full functor need not be faithful and need not be injective on objects. The functor from the one-object category of the cyclic group of order 2 to the one-object trivial group sends both group elements to the identity; it is full because the target endomorphism set is a singleton and it hits it, but it is not faithful since the two source elements collapse. This shows fullness alone is weak.

### Common mistake

A common mistake is to think that fullness implies surjectivity on objects. Fullness is only about morphisms between images. Take a source category with one object and only its identity morphism and a target category with two objects $a,b$, where $b$ is not isomorphic to $a$ and there are no morphisms between $a$ and $b$. The functor sending the source object to $a$ is full because the only source hom-set is the singleton identity and it maps bijectively onto the singleton identity of $a$. It is not surjective on objects and not essentially surjective. Essential surjectivity must be checked separately.

## Related concepts

This lesson builds on faithful functors and covariant functors. It leads to fully faithful functors, equivalences of categories and the characterization of fully faithful functors as embeddings reflecting isomorphisms.
