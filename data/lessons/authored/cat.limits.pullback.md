# Pullbacks

A pullback is a limit of a cospan $X\to Z\leftarrow Y$; in sets it is the fiber product consisting of pairs of points with the same image in $Z$. Pullbacks generalize products and equalizers and encode base change and intersection. This lesson defines pullbacks, computes their cardinalities in sets and in thin categories and studies pullback along an inclusion.

## Definition and notation

In a category $\mathcal{C}$, a **pullback** of morphisms $f:X\to Z$ and $g:Y\to Z$ is an object $P$ with morphisms $p_1:P\to X$ and $p_2:P\to Y$ satisfying $f\circ p_1=g\circ p_2$, universal among such commutative squares: for every $Q$ with $q_1:Q\to X$ and $q_2:Q\to Y$ satisfying $f\circ q_1=g\circ q_2$, there is a unique $u:Q\to P$ with $p_1\circ u=q_1$ and $p_2\circ u=q_2$.

## Pullbacks as fiber products

In $\mathbf{Set}$ the pullback is $X\times_Z Y=\{(x,y):f(x)=g(y)\}$. If $f$ and $g$ map into a $c$-element set and the fiber over each base point has size $p$ for $f$ and size $q$ for $g$, then over each of the $c$ base points there are $p\cdot q$ pairs, so the pullback has $cpq$ elements.

## Pullbacks in thin categories

In a thin category a pullback of two arrows into $Z$ is simply their meet when it exists, because the universal property asks for the greatest object mapping to both. In a chain with $n$ objects a pullback of two objects is their minimum. The number of ordered pairs of objects with minimum equal to the $c$-th object is $(n-c+1)^2-(n-c)^2=2(n-c)+1$.

## Pullbacks along inclusions

If $f:X\to Z$ is a map whose fiber over every point of a set $Z$ with $m$ elements has size $f_0$ and $Y\subseteq Z$ has $y$ elements, then the pullback of $f$ along the inclusion $Y\hookrightarrow Z$ is the preimage $f^{-1}(Y)\subseteq X$. It has $y$ base points each contributing a fiber of size $f_0$, so its cardinality is $f_0 y$.

## Theorem and proof sketch

**Proposition.** Pullbacks are unique up to unique isomorphism and the pullback of two maps $f:X\to Z$ and $g:Y\to Z$ can be constructed as the equalizer of $f\circ\pi_1$ and $g\circ\pi_2$ on $X\times Y$ when products exist.

- Proof. Given a product $X\times Y$ with projections $\pi_1,\pi_2$, define two maps $X\times Y\to Z$ by $f\circ\pi_1$ and $g\circ\pi_2$. Their equalizer $e:P\to X\times Y$ gives maps $p_1=\pi_1\circ e$ and $p_2=\pi_2\circ e$ satisfying $f\circ p_1=g\circ p_2$. Any pair $q_1:Q\to X$, $q_2:Q\to Y$ with $f\circ q_1=g\circ q_2$ gives a unique map $Q\to X\times Y$ with components $q_1,q_2$ and the condition says this map equalizes $f\circ\pi_1$ and $g\circ\pi_2$, so it factors uniquely through $P$. Uniqueness of pullbacks follows from the general uniqueness of limits.

## Worked example

In $\mathbf{Set}$ let $Z$ have 3 elements and let both maps have fibers of size 2 over every point. The pullback has $3\cdot2\cdot2=12$ elements. In a chain with 10 objects, the number of ordered pairs whose pullback is the 3-rd object is $2(10-3)+1=15$. If a map $f:X\to Z$ with $|Z|=6$ has fibers of size 3 and $Y\subseteq Z$ has 4 elements, the pullback of $f$ along $Y\hookrightarrow Z$ has $3\cdot4=12$ elements.

## Counterexample and common mistake

Pullbacks do not generally commute with coproducts or with quotients and in categories of topological spaces the underlying set of a pullback need not carry the subspace topology in the naive way. Also a pullback square need not be a pushout square; the dual notion of a pushout glues rather than intersects.

### Common mistake

A common mistake is to assume a pullback exists in every category. The category of sets has all pullbacks, but other categories may fail to have them or may have pullbacks only for certain maps. Even when a pullback exists, its elements cannot be read from underlying sets unless the category is concrete and the forgetful functor preserves pullbacks.

## Related concepts

This lesson builds on products and equalizers. It leads to base change, fiber products of schemes, pullback squares and the pasting lemma for pullbacks.
