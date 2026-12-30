# Initial and terminal objects

An initial object has exactly one morphism to every object, while a terminal object has exactly one morphism from every object. These are the empty limit and empty colimit and they anchor universal constructions such as products and coproducts. This lesson defines initial and terminal objects, counts morphisms from and into them and discusses uniqueness up to isomorphism versus actual nonuniqueness.

## Definition and notation

In a category $\mathcal{C}$, an object 0 is **initial** if for every object $x$ there is exactly one morphism $0\to x$. An object 1 is **terminal** if for every object $x$ there is exactly one morphism $x\to 1$. An object that is both initial and terminal is called a **zero object**. Initial and terminal objects are dual notions under passage to the opposite category.

## Initial and terminal objects

In the thin category of a product partial order on chains of $a$ and $b$ elements, the bottom element is initial and the top element is terminal. Since the category is thin, there is exactly one morphism from the initial object to each of the $ab$ objects, so there are $ab$ morphisms out of the initial object in total. Likewise there are $ab$ morphisms into the terminal object in total.

## Morphisms out of an initial object

The defining property quantifies over all objects: for each object $x$ the hom-set from the initial object is a singleton. In a thin category this is automatic for the bottom element because comparability holds in one direction and thinness limits the hom-set to one element. In a general category the existence of the unique morphism is a genuine universal property and need not follow from thinness.

## Uniqueness and nonuniqueness of initial objects

Any two initial objects are isomorphic and the isomorphism between them is unique, but a category can have many initial objects that are all isomorphic to one another. The indiscrete category on $n$ objects has exactly one morphism between every ordered pair of objects. Every object has a unique morphism to every other object, so every one of the $n$ objects is initial and also terminal.

## Theorem and proof sketch

**Proposition.** If 0 and $0'$ are both initial objects, then there is a unique isomorphism $0\to0'$. Dually, any two terminal objects are uniquely isomorphic.

- Proof. By initiality of 0 there is a unique morphism $f:0\to0'$ and by initiality of $0'$ there is a unique morphism $g:0'\to0$. The composite $g\circ f:0\to0$ is an endomorphism of 0. By initiality of 0 the only morphism from 0 to itself is the identity $1_0$, so $g\circ f=1_0$. Similarly $f\circ g=1_{0'}$, so $f$ and $g$ are inverse isomorphisms. Uniqueness follows because any isomorphism between initial objects is in particular a morphism between them and such a morphism is unique. The terminal case is dual.

## Worked example

In the product of a 3-element chain and a 4-element chain viewed as a thin category, there are $3\cdot4=12$ objects. The bottom element is initial, with 12 morphisms out of it in total. The top element is terminal, with 12 morphisms into it in total. In the indiscrete category on 5 objects, all 5 objects are initial and all 5 are terminal.

## Counterexample and common mistake

The category of sets has the empty set as initial object and any singleton as terminal object. The empty set is not terminal because for a nonempty set $X$ there is no function from $X$ to the empty set. A singleton is not initial because there is no function from a singleton to the empty set; consequently the category of sets has no zero object.

### Common mistake

A common mistake is to assume that an initial object must be unique as an object. Initial objects are unique only up to unique isomorphism; in the indiscrete category on $n>1$ objects all objects are initial. Also the phrase 'the initial object' can hide the fact that the unique isomorphism class is what is unique.

## Related concepts

This lesson builds on universal properties and opposite categories. It leads to products and coproducts, zero objects in additive categories and the empty limit and colimit.
