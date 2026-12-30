# Presheaf categories

The category of presheaves on a category $\mathcal{C}$ is the functor category $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$. It is a complete and cocomplete category with a rich internal structure and the Yoneda embedding identifies $\mathcal{C}$ inside it. This lesson defines the presheaf category, counts its objects and morphisms in finite discrete cases and studies its natural isomorphisms.

## Definition and notation

The **presheaf category** on a small category $\mathcal{C}$ is the functor category $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ or more generally $[\mathcal{C}^{\mathrm{op}}, \mathcal{D}]$. Its objects are presheaves and its morphisms are natural transformations, composed componentwise. It is sometimes denoted $\widehat{\mathcal{C}}$ when the target is $\mathbf{Set}$.

## Objects of a presheaf category

If $\mathcal{C}$ is a discrete category on $n$ objects and the target is a discrete category on $m$ objects, then $\mathcal{C}^{\mathrm{op}}=\mathcal{C}$ and a presheaf is just a functor from the discrete $n$-object category to the discrete $m$-object category. Each of the $n$ objects chooses one of the $m$ target objects, so the presheaf category has $m^n$ objects.

## Morphisms of presheaves

Morphisms in a presheaf category are natural transformations. On a discrete source with $n$ objects, suppose two presheaves assign an $a$-element set and a $b$-element set to each object. A morphism chooses a function from an $a$-element set to a $b$-element set at each of the $n$ objects, with $b^a$ choices per object. Because the source is discrete there are no naturality conditions, so the number of morphisms is $(b^a)^n=b^{an}$.

## Isomorphisms of presheaves

Isomorphisms in a presheaf category are natural isomorphisms, which are natural transformations with every component invertible. On the discrete category with $n$ objects, if two presheaves assign an $a$-element set to each object, each component isomorphism is a bijection with $a!$ choices and the $n$ objects choose independently. Hence there are $(a!)^n$ natural isomorphisms between the two presheaves.

## Theorem and proof sketch

**Theorem.** The presheaf category $[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ is a category in which limits and colimits are computed pointwise and its isomorphisms are exactly the natural isomorphisms.

- Proof. Limits of presheaves can be formed by evaluating at each object and taking the limit in $\mathbf{Set}$, with compatible restriction maps inherited from the universal property; the dual construction works for colimits. Isomorphisms in any functor category are natural transformations with invertible components, because a natural inverse is equivalent to componentwise inverses. On a discrete category, the pointwise limit is simply a product and the pointwise colimit is a disjoint union, which recovers the finite cardinality formulas.

## Worked example

For a discrete category on 2 objects with target discrete on 3 objects, the presheaf category has $3^2=9$ objects. On a discrete category on 2 objects with presheaves assigning 2-element sets and target assigning 3-element sets per object, there are $(3^2)^2=3^4=81$ morphisms. If both presheaves assign 3-element sets to each of 2 objects, there are $(3!)^2=36$ natural isomorphisms.

## Counterexample and common mistake

A presheaf category is usually much larger than the original category. For a one-object category corresponding to a group $G$ of order $n$, presheaves into sets are $G$-sets; even the one-element trivial action and the regular action are nonisomorphic objects and there are infinitely many finite $G$-sets in general. The Yoneda embedding only captures the representable presheaves.

### Common mistake

A common mistake is to think that limits and colimits in a presheaf category must be computed using the Yoneda embedding rather than pointwise. While the Yoneda embedding is fully faithful and preserves limits, colimits of presheaves are computed pointwise and need not come from colimits in the original category without sheafification or other localization.

## Related concepts

This lesson builds on presheaves and functor categories. It leads to topos theory, sheaves, the Yoneda embedding and universal constructions in functor categories.
