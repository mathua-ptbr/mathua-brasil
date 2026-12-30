# Groupoids

A groupoid is a category in which every morphism is invertible, so its morphisms behave like symmetries between objects. Disjoint unions of groups, spaces with fundamental groupoids and equivalences all provide examples. This lesson defines groupoids, counts inverse pairs in finite groupoids and relates connected groupoids to automorphism groups.

## Definition and notation

A **groupoid** is a category $\mathcal{G}$ in which every morphism $f:x\to y$ has an inverse $f^{-1}:y\to x$ satisfying $f^{-1}\circ f=1_x$ and $f\circ f^{-1}=1_y$. Isomorphism classes of objects are the connected components of the groupoid. A groupoid with one object is a group. A connected groupoid with object $x$ is equivalent to the one-object groupoid with morphisms $\operatorname{Aut}(x)$.

## Groupoids and invertibility

Every morphism in a groupoid is an isomorphism. A disjoint union of $n$ copies of the one-object groupoid with $k$ morphisms forming a cyclic group of order $k$ has $nk$ morphisms in total. The subgroup of morphisms from an object to itself is a group and a groupoid with no morphisms between distinct objects is simply a disjoint collection of groups.

## Inverse pairs in finite groupoids

Inversion is an involution on the morphisms of a groupoid, pairing each morphism with its inverse. In a cyclic group of order $k$, the self-inverse elements are solutions of $g^2=1$: there is one such element when $k$ is odd and two when $k$ is even. The number of unordered inverse pairs is therefore $(k+1)/2$ for odd $k$ and $(k+2)/2$ for even $k$ per copy of the groupoid.

## Connected groupoids and automorphism groups

In a connected groupoid, for any objects $x$ and $y$ the set of isomorphisms $x\to y$ is a torsor for the automorphism group at $y$: fixing one isomorphism $h:x\to y$, every other is of the form $\alpha\circ h$ with $\alpha\in\operatorname{Aut}(y)$. If every object has $k$ automorphisms and there are $n$ objects, each of the $n^2$ ordered pairs of objects has $k$ morphisms, so the groupoid has $n^2k$ morphisms.

## Theorem and proof sketch

**Proposition.** A connected groupoid is equivalent to the group $\operatorname{Aut}(x)$ viewed as a one-object category and a groupoid is equivalent to a disjoint union of groups indexed by its connected components.

- Proof. Choose an object $x$. Sending $x$ to the one-object groupoid on $\operatorname{Aut}(x)$ and every other object $y$ to that same object defines a functor if for each $y$ one chooses an isomorphism $y\to x$ and uses the induced conjugation on hom-sets. This functor is fully faithful because hom-sets are nonempty torsors and is essentially surjective because every object is isomorphic to $x$. Applying the construction componenentwise gives an equivalence with the disjoint union of the automorphism groups.

## Worked example

Take a connected groupoid with 4 objects and 3 automorphisms at each object. Each of the 16 ordered pairs of objects has 3 morphisms, so there are $16\cdot3=48$ morphisms. A disjoint union of 5 copies of a cyclic group of order 7 has $5\cdot7=35$ morphisms and $5\cdot4=20$ unordered inverse pairs, because 7 is odd and each copy has $(7+1)/2=4$ pairs.

## Counterexample and common mistake

A category in which some morphism fails to be invertible is not a groupoid. The category of finite sets has the map from a two-element set to a one-element set collapsing both points; it cannot have an inverse because an inverse would have to distinguish the two points. Thus $\mathbf{Set}$ is far from being a groupoid.

### Common mistake

A common error is to assume that every object of a groupoid must have the same number of automorphisms. In a disconnected groupoid, one component can be a trivial group of order 1 and another a cyclic group of order 5. Only inside a single connected component are all automorphism groups isomorphic via conjugation along connecting isomorphisms.

## Related concepts

This lesson builds on isomorphisms and groups. It leads to equivalences of categories, skeletons, classifying groupoids and the groupoid form of the Yoneda and Cayley embeddings.
