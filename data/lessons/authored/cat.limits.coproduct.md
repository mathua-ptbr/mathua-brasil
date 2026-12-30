# Categorical coproducts

A coproduct is the categorical dual of a product: it comes with inclusions from each summand and is characterized by a unique factorization of maps out of the family. In sets it is the disjoint union, in thin categories it is the join and in groups it is the free product. This lesson defines coproducts, counts them and their maps in sets and thin categories and proves their universal property.

## Definition and notation

Let $\{A_i\}_{i\in I}$ be a family of objects in a category $\mathcal{C}$. A **coproduct** is an object $C$ together with morphisms $\iota_i:A_i\to C$ such that for every object $Y$ and every family of morphisms $h_i:A_i\to Y$ there is a unique morphism $h:C\to Y$ satisfying $h\circ\iota_i=h_i$ for all $i$. The maps $\iota_i$ are the **inclusions** or injections into the coproduct.

## Universal property and coproducts in sets

In the category of sets the coproduct of a family of sets is their disjoint union, with the inclusions sending each set into its tagged copy. If there are $n$ sets each of cardinality $k$, the coproduct has $nk$ elements because elements from different summands remain distinct even when the sets themselves overlap as abstract sets.

## Morphisms out of a coproduct

A morphism from a coproduct of $n$ sets each of cardinality $k$ into an $m$-element set is uniquely determined by $n$ functions from a $k$-element set to the target. Each such function has $m^k$ choices and the choices are independent, so the number of morphisms is $(m^k)^n=m^{kn}$. Equivalently the coproduct has $nk$ elements and there are $m^{nk}$ functions from it to the target.

## Coproducts in thin categories

In a thin category a coproduct of two objects is their least upper bound or join. In a chain with $n$ objects join is maximum and the number of ordered pairs of objects with coproduct equal to the $c$-th object is $c^2-(c-1)^2=2c-1$. In a product of chains of $a$ and $b$ elements the join is coordinatewise and the count for the top element is $(2a-1)(2b-1)$.

## Theorem and proof sketch

**Theorem.** Coproducts are unique up to unique isomorphism and a morphism out of a coproduct is determined by its restrictions to the inclusions.

- Proof. The proof is the dual of the proof for products. If $(C,\iota_i)$ and $(C',\iota'_i)$ are coproducts, the universal property of $C$ applied to $(C',\iota'_i)$ gives a unique $u:C\to C'$ with $u\circ\iota_i=\iota'_i$ and the property of $C'$ applied to $(C,\iota_i)$ gives a unique $v:C'\to C$ with $v\circ\iota'_i=\iota_i$. Then $u\circ v$ and $1_{C'}$ both satisfy the same restrictions, so $u\circ v=1_{C'}$ and similarly $v\circ u=1_C$. If $f,g:C\to Y$ have $f\circ\iota_i=g\circ\iota_i$ for all $i$, both factorizations of the same cocone are equal.

## Worked example

In $\mathbf{Set}$ a coproduct of 4 sets each of size 3 has $4\cdot3=12$ elements. The number of functions from this coproduct into a 2-element set is $2^{12}=4096$. In the thin category of a chain with 5 objects, the number of ordered pairs whose coproduct is the 3-rd object is $2\cdot3-1=5$.

## Counterexample and common mistake

In the category of abelian groups the coproduct is the direct sum, which for two finite groups is their direct product. In the category of all groups the coproduct is the free product, which is infinite for two finite nontrivial groups. Thus the same adjective 'coproduct' yields different constructions in different categories and one must use the universal property rather than an assumed set formula.

### Common mistake

A common mistake is to compute a coproduct in sets as an intersection or as a union without tagging when the sets overlap. The union of two sets with nonempty intersection identifies common elements, which violates the universal property of the coproduct because the inclusions would not distinguish the two copies. The coproduct is always the disjoint union.

## Related concepts

This lesson builds on products and opposite categories. It leads to pushouts, colimits and preservation of colimits by left adjoints.
