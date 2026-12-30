# Pushouts

A pushout is the colimit of a span $Y\leftarrow Z\to X$; in sets it glues two sets along a common subset or along the images of a shared set. Pushouts are dual to pullbacks and underlie amalgamation, attachment and quotient constructions. This lesson defines pushouts, counts them in sets and thin categories and computes pushouts involving a surjection and an injection.

## Definition and notation

In a category $\mathcal{C}$, a **pushout** of morphisms $f:Z\to X$ and $g:Z\to Y$ is an object $P$ with morphisms $i_X:X\to P$ and $i_Y:Y\to P$ satisfying $i_X\circ f=i_Y\circ g$, universal among such cocones: for every $Q$ with maps $j_X:X\to Q$ and $j_Y:Y\to Q$ satisfying $j_X\circ f=j_Y\circ g$, there is a unique $v:P\to Q$ with $v\circ i_X=j_X$ and $v\circ i_Y=j_Y$.

## Pushouts as gluings

In $\mathbf{Set}$ the pushout of a span is obtained from the disjoint union $X\sqcup Y$ by identifying $f(z)$ with $g(z)$ for every $z\in Z$ and then taking the quotient by the generated equivalence relation. If $f$ and $g$ are inclusions of an $a$-element set and a $b$-element set whose images overlap in $c$ elements, the pushout is the union with the overlap identified, of cardinality $a+b-c$.

## Pushouts in thin categories

In a thin category a pushout of two arrows out of $Z$ is their join when it exists, the least object receiving morphisms from both. In a chain with $n$ objects the join is the maximum and the number of ordered pairs of objects with maximum equal to the $c$-th object is $c^2-(c-1)^2=2c-1$. In a product of chains of $a$ and $b$ elements the join is coordinatewise and the count for the top element is $(2a-1)(2b-1)$.

## Pushouts of surjections and injections

Let $f:Z\to X$ be a surjection with $|Z|=z$ and $|X|=x$ and let $g:Z\to Y$ be an injection with $|Y|=y$. In the pushout all $z$ elements of $g(Z)$ are identified with their images in $X$ and distinct elements of $Z$ that have the same image under $f$ cause their images in $Y$ to be identified as well. The surviving elements are the $x$ elements of $X$ and the $y-z$ elements of $Y$ outside $g(Z)$, giving $x+y-z$ elements.

## Theorem and proof sketch

**Theorem.** Pushouts are unique up to unique isomorphism and when products and coproducts exist a pushout can be constructed as the coequalizer of the two composites $Z\to X\to X\sqcup Y$ and $Z\to Y\to X\sqcup Y$.

- Proof. Let $i_X:X\to X\sqcup Y$ and $i_Y:Y\to X\sqcup Y$ be the coproduct inclusions. Form the two maps $a=i_X\circ f$ and $b=i_Y\circ g$ from $Z$ to $X\sqcup Y$ and let $q:X\sqcup Y\to Q$ be their coequalizer. Then $q\circ i_X\circ f=q\circ i_Y\circ g$, so $q\circ i_X$ and $q\circ i_Y$ form a cocone. Any cocone $j_X,j_Y$ satisfying $j_X\circ f=j_Y\circ g$ determines by the coproduct property a unique map $h:X\sqcup Y\to Q$ with $h\circ i_X=j_X$ and $h\circ i_Y=j_Y$; the compatibility condition says $h\circ a=h\circ b$, so by coequalizer universality $h$ factors uniquely through $Q$. Hence $Q$ is a pushout. Uniqueness follows from uniqueness of colimits.

## Worked example

In $\mathbf{Set}$ let two 5-element sets overlap in 2 elements. Their pushout has $5+5-2=8$ elements. In a chain with 7 objects, the number of ordered pairs whose pushout is the 4-th object is $2\cdot4-1=7$. For a surjection $Z\to X$ with $|Z|=5$ and $|X|=2$ and an injection $Z\to Y$ with $|Y|=8$, the pushout has $2+8-5=5$ elements.

## Counterexample and common mistake

The pushout of two monomorphisms in sets is not simply their union as sets if the maps are not inclusions into a common ambient set. One must first take the disjoint union and then identify points according to the span. Ignoring the tagging can collapse points that should remain distinct.

### Common mistake

A common mistake is to compute a pushout of a span by taking the intersection of the images, which is the dual pullback intuition. For the span with $Z=\{*\}$, $X=\{0\}$, $Y=\{1\}$, $f(*)=0$, $g(*)=1$, the pushout of sets is a single point, not the empty intersection. Pushouts identify the two images of every element of $Z$.

## Related concepts

This lesson builds on pullbacks and coproducts. It leads to amalgamated free products, adjunction spaces, gluing schemes along open subsets and cocompleteness of presheaf categories.
