# Equivalence of categories

An equivalence of categories identifies two categories that have the same objects and morphisms up to coherent isomorphism. Unlike an isomorphism of categories, it does not require strict inverse functors, only quasi-inverses with natural isomorphisms. This lesson defines equivalences, relates them to fully faithful essentially surjective functors, counts equivalences of discrete categories and groupoids and studies quasi-inverse pairs.

## Definition and notation

An **equivalence of categories** is a functor $F:\mathcal{C}\to\mathcal{D}$ for which there exists a functor $G:\mathcal{D}\to\mathcal{C}$ and natural isomorphisms $\eta:1_{\mathcal{C}}\Rightarrow G\circ F$ and $\varepsilon:F\circ G\Rightarrow 1_{\mathcal{D}}$. The functor $G$ is a **quasi-inverse** of $F$. An equivalence is stricter than an isomorphism of categories because $GF$ and $FG$ need only be naturally isomorphic to identities, not equal.

## Equivalence of categories as fully faithful essentially surjective

A functor is an equivalence if and only if it is fully faithful and essentially surjective. For discrete categories, a functor is fully faithful exactly when it is injective on objects and essentially surjective exactly when it is surjective on objects. Hence an equivalence between discrete categories is exactly a bijection on objects, so it exists only when the numbers of objects agree and then there are $n!$ equivalences.

## Quasi-inverses and unit counit

Given an equivalence $F$ between discrete categories on $n$ objects and $n$ objects, a quasi-inverse $G$ must be a functor whose composite with $F$ is naturally isomorphic to the identity. Since the categories are discrete, natural isomorphisms are identities, so $G\circ F=1$ and $F\circ G=1$ strictly. Thus $G$ is the inverse bijection of $F$. Each of the $n!$ bijections yields exactly one ordered pair $(F,G)$, so there are $n!$ quasi-inverse pairs.

## Equivalences of groupoids and skeletons

A skeleton of a groupoid has one object per connected component and automorphism group equal to the automorphism group of any object in that component. If a groupoid has $c$ connected components and each component has a one-object skeleton with $k$ automorphisms, the skeleton has $c$ objects and no morphisms between distinct objects, so it has $ck$ morphisms in total. The original groupoid is equivalent to this skeleton.

## Theorem and proof sketch

**Proposition.** Equivalence of categories is an equivalence relation on small categories and a functor is an equivalence exactly when it is fully faithful and essentially surjective.

- Proof. Reflexivity is witnessed by the identity functor and the identity natural transformations. Symmetry follows by reversing the roles of $F$ and its quasi-inverse $G$ and transitivity follows by composing quasi-inverses in reverse order and composing the natural isomorphisms. For the characterization, an equivalence gives bijections on hom-sets via conjugation with the natural isomorphisms, proving full faithfulness and essential surjectivity follows because every object is isomorphic to its image under $F\circ G$. The converse constructs a quasi-inverse by choosing for each target object an isomorphic image and using full faithfulness to define it on morphisms.

## Worked example

For discrete categories on 3 objects, there are $3!=6$ equivalences from the category to itself and 6 quasi-inverse pairs. Between discrete categories on 3 and 4 objects there are 0 equivalences. A groupoid with 3 connected components and 2 automorphisms per object in each component has a skeleton with 3 objects and $3\cdot2=6$ morphisms.

## Counterexample and common mistake

A functor between discrete categories that is merely surjective on objects need not be an equivalence: a map from a 4-element set onto a 2-element set is not injective, so it is not fully faithful. Conversely a functor that is injective on objects but misses one object is not essentially surjective. Both conditions are needed.

### Common mistake

A common mistake is to assume that an equivalence of categories requires an isomorphism of categories with strict inverse functors. Many natural equivalences are not strict isomorphisms. For example, the category of finite-dimensional vector spaces over a field is equivalent to its opposite via the dual-space functor, witnessed by the natural isomorphisms $X\cong X^{**}$ and $V\cong V^{**}$; these are not identity functors, yet they give an equivalence of categories.

## Related concepts

This lesson builds on fully faithful and essentially surjective functors. It leads to skeletons, adjoint equivalences and the categorical view of classifying objects up to equivalence.
