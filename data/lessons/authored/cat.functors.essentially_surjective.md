# Essentially surjective functors

Essential surjectivity relaxes surjectivity on objects to surjectivity up to isomorphism: every target object must be isomorphic to an object in the image. Together with fully faithfulness it characterizes equivalences of categories. This lesson defines essential surjectivity, counts essentially surjective functors between discrete categories and groupoids and proves the characterization of equivalences.

## Definition and notation

A functor $F:\mathcal{C}\to\mathcal{D}$ is **essentially surjective** if for every object $d$ of $\mathcal{D}$ there exists an object $c$ of $\mathcal{C}$ and an isomorphism $F(c)\cong d$. Essential surjectivity concerns isomorphism classes of objects rather than the objects themselves.

## Essential surjectivity up to isomorphism

For two discrete categories, isomorphisms are only identities, so essential surjectivity is ordinary surjectivity on objects. A functor from the discrete category on $n$ objects to the discrete category on $m$ objects is essentially surjective exactly when its object map is surjective and the number of such functors is the number of surjections from an $n$-element set onto an $m$-element set. This is $\sum_{i=0}^{m}(-1)^i\binom{m}{i}(m-i)^n$.

## Equivalences of discrete categories

A functor is an equivalence of categories when it is fully faithful and essentially surjective. Between discrete categories, fully faithful means injective on objects and essentially surjective means surjective on isomorphism classes, which in a discrete category are single objects. Hence an equivalence between discrete categories is exactly a bijection on objects, so it exists only when $n=m$ and then there are $n!$ equivalences.

## Essentially surjective functors into groupoids

Let $D$ be a disjoint union of $m$ connected groupoids each with $k$ objects. A functor from the discrete category on $n$ objects to $D$ chooses an object of $D$ for each source object. It is essentially surjective exactly when its induced function to the $m$ connected components is surjective, because objects in the same component are isomorphic. The count is therefore the number of surjections from $n$ objects onto $m$ components times $k^n$ choices of an object within the chosen component for each source object.

## Theorem and proof sketch

**Theorem.** A functor $F:\mathcal{C}\to\mathcal{D}$ is an equivalence of categories if and only if it is fully faithful and essentially surjective.

- Proof. Sketch. If $F$ is an equivalence with quasi-inverse $G$, natural isomorphisms $GF\cong 1_{\mathcal{C}}$ and $FG\cong 1_{\mathcal{D}}$ imply that $F$ is fully faithful, since conjugation by natural isomorphisms gives bijections on hom-sets. Essential surjectivity follows because every $d$ is isomorphic to $F(G(d))$. Conversely, if $F$ is fully faithful and essentially surjective, choose for each $d$ an object $c_d$ and an isomorphism $\varepsilon_d:F(c_d)\to d$. Fullness and faithfulness let one define $G$ on objects and morphisms so that the chosen isomorphisms form a natural isomorphism $FG\cong 1_{\mathcal{D}}$ and the other triangle gives $GF\cong 1_{\mathcal{C}}$.

## Worked example

For discrete categories, the number of essentially surjective functors from a 4-element discrete category to a 2-element discrete category is $2^4-2=14$, since there are 16 functions and two constant functions fail surjectivity. There are $4!=24$ equivalences from a 4-object discrete category to itself. For a groupoid consisting of 2 connected components with 3 objects each, an essentially surjective functor from a 3-object discrete category has $2^3-2=6$ surjective component maps and $3^3=27$ object choices within components, giving 162 functors.

## Counterexample and common mistake

A functor from the category with one object and trivial automorphism group to a category with two nonisomorphic objects cannot be essentially surjective: its image meets only one isomorphism class and misses the other. Essential surjectivity requires every isomorphism class of the target to be represented in the image up to isomorphism, so missing a class violates the condition.

### Common mistake

A common mistake is to define essential surjectivity as ordinary surjectivity on objects. In a groupoid with two isomorphic objects, a functor from a one-object category can be essentially surjective without being surjective on objects because its image object is isomorphic to the missed object. Table-of-objects surjectivity is too strong in the presence of nontrivial isomorphisms.

## Related concepts

This lesson builds on covariant functors and isomorphisms. It leads to equivalence of categories, skeletons and adjoint equivalences.
