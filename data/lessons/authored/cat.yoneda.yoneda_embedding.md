# The Yoneda embedding

Every category embeds fully faithfully into its category of presheaves through the Yoneda embedding, which sends an object to its representable presheaf. This embedding turns abstract objects into concrete set-valued functors and is the categorical version of the Cayley representation. This lesson defines the embedding, computes its action on hom-sets and counts representable presheaves up to natural isomorphism.

## Definition and notation

The **Yoneda embedding** $y:\mathcal{C}\to[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ sends an object $A$ to the presheaf $y(A)=\operatorname{Hom}_{\mathcal{C}}(-,A)$ and a morphism $f:A\to B$ to the natural transformation $y(A)\Rightarrow y(B)$ given by postcomposition with $f$. The presheaf category $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ is also called the category of presheaves on $\mathcal{C}$.

## The Yoneda embedding and representable presheaves

The category of elements of $y(A)=\operatorname{Hom}(-,A)$ is the slice category over $A$: its objects are morphisms $x\to A$. In a finite category with $n$ objects, $k$ endomorphisms at each object and $m$ morphisms from each other object into $A$, this slice has $k+(n-1)m$ objects. This identifies the concrete data of a representable presheaf as the generalized elements of $A$.

## Fully faithful embedding and natural transformations

The Yoneda embedding is fully faithful: natural transformations $y(A)\Rightarrow y(B)$ are in bijection with morphisms $A\to B$. In the category of finite sets, a morphism $A\to B$ is a function and the number of natural transformations between the representable presheaves is $b^a$ where $|A|=a$ and $|B|=b$. The direction reverses twice because the hom functor is contravariant in its first variable and the natural transformation is covariant in the morphism.

## Representable presheaves up to isomorphism

Representable presheaves $y(A)$ and $y(B)$ are naturally isomorphic exactly when $A$ and $B$ are isomorphic. Hence the number of representable presheaves up to natural isomorphism equals the number of isomorphism classes of objects in the category. If a finite category has $n$ objects partitioned into isomorphism classes of size $k$ each, there are $n/k$ representable presheaves up to isomorphism, one for each class.

## Theorem and proof sketch

**Theorem.** The Yoneda embedding $y:\mathcal{C}\to[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ is fully faithful and an object $A$ is uniquely determined up to isomorphism by the representable presheaf $y(A)$.

- Proof. Full faithfulness is the Yoneda lemma applied to the presheaf $\operatorname{Hom}(-,B)$: natural transformations $\operatorname{Hom}(-,A)\Rightarrow\operatorname{Hom}(-,B)$ correspond bijectively to elements of $\operatorname{Hom}(A,B)$ by evaluating at $1_A$ and naturality recovers the transformation from the morphism. Faithfulness follows because two morphisms giving the same natural transformation agree on $1_A$ and fullness because every morphism $A\to B$ gives a natural transformation by postcomposition. If $y(A)\cong y(B)$, full faithfulness turns the natural isomorphism into a pair of morphisms $A\to B$ and $B\to A$ whose composites correspond to identity natural transformations, hence are identities, so $A\cong B$.

## Worked example

Let a finite category have 6 objects in isomorphism classes of size 2 each, so it has 3 representable presheaves up to isomorphism. If the category has 4 objects, 2 endomorphisms at each object and 3 morphisms from each other object into a fixed object $A$, the category of elements of $y(A)$ has $2+3\cdot3=11$ objects. In the presheaf category on finite sets, the number of natural transformations $y(A)\Rightarrow y(B)$ is $5^3=125$ when $|A|=3$ and $|B|=5$.

## Counterexample and common mistake

The Yoneda embedding is not essentially surjective in general. On finite sets let $F(X)$ be the set of subsets of $X$ of cardinality at most one; pullback makes $F$ a presheaf. If $F$ were representable by a finite set $A$, then $|F(X)|=|X|^{|A|}$ for every finite $X$. At a one-element set $X$, $F(X)$ has two elements, the empty set and the singleton, while $|X|^{|A|}=1$ for every $A$. Thus $F$ is not representable.

### Common mistake

A common mistake is to think that the Yoneda embedding is an isomorphism of categories. It is fully faithful but its essential image consists only of representable presheaves, a small subclass of all presheaves. On finite sets the presheaf of subsets of cardinality at most one is not representable, so the Yoneda embedding is not essentially surjective and hence not an isomorphism of categories.

## Related concepts

This lesson builds on the Yoneda lemma and presheaves. It leads to presheaf categories, the Cayley embedding of groups via Yoneda, the Dedekind-MacNeille completion and density of representables among presheaves.
