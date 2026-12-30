# Cones and categorical limits

A cone over a diagram is a family of compatible morphisms from an apex to every object of the diagram. A limit is a universal cone, the best apex through which every other cone factors uniquely. Products, equalizers and pullbacks are special limits and cones package the compatibility conditions for arbitrary shapes. This lesson defines cones, counts them for discrete diagrams and cospans and proves uniqueness of limits.

## Definition and notation

Let $D:I\to\mathcal{C}$ be a diagram, that is, a functor from a small index category $I$ to $\mathcal{C}$. A **cone** over $D$ with apex $A$ is a family of morphisms $\lambda_i:A\to D(i)$ for objects $i$ of $I$ such that $D(u)\circ\lambda_i=\lambda_j$ for every morphism $u:i\to j$ in $I$. A **limit** is a cone $(L,\lambda_i)$ such that every cone $(A,\mu_i)$ factors uniquely through it: there is a unique $h:A\to L$ with $\lambda_i\circ h=\mu_i$ for all $i$.

## Cones over a diagram

For a discrete index category with $n$ objects and no nonidentity morphisms, a cone with apex $A$ into a diagram of $n$ sets each of size $k$ is simply an independent choice of a function $A\to D(i)$ for each $i$. If $|A|=a$, each function has $k^a$ choices, so the number of cones is $(k^a)^n=k^{an}$. Compatibility with morphisms of the index category would impose equations reducing this count.

## Cones over cospans

For a cospan $X\to Z\leftarrow Y$ of sets where the fibers of both maps over each of $c$ base points have sizes $p$ and $q$, a cone from a singleton apex is a pair of elements $(x,y)$ with the same image in $Z$. Over each base point there are $p\cdot q$ such pairs, so the number of cones is $cpq$. The universal such cone is the pullback.

## Limits of discrete diagrams

The limit of a discrete diagram of $n$ sets each of cardinality $k$ is their product, with cardinality $k^n$. Its elements are exactly the tuples choosing one element from each set and the projection maps give the limiting cone. More generally, limits over a diagram of sets are computed as compatible families of elements, one in each $D(i)$, agreeing along every morphism of the index category.

## Theorem and proof sketch

**Theorem.** Limits are unique up to unique isomorphism and a cone $(L,\lambda_i)$ is a limit exactly when every cone factors uniquely through it.

- Proof. Uniqueness is proved by the usual two-cone argument: if $(L,\lambda_i)$ and $(L',\lambda'_i)$ are limits, the universal property of $L$ applied to $L'$ gives $u:L'\to L$ with $\lambda_i\circ u=\lambda'_i$ and the property of $L'$ gives $v:L\to L'$ with $\lambda'_i\circ v=\lambda_i$. Then $\lambda_i\circ u\circ v=\lambda_i$ and $\lambda'_i\circ v\circ u=\lambda'_i$ and uniqueness of factorizations gives $u\circ v=1_L$ and $v\circ u=1_{L'}$. The characterization statement is simply the definition of a limit cone.

## Worked example

In $\mathbf{Set}$ a cone from a 2-element apex into a discrete diagram of 3 sets each of size 4 has $(4^2)^3=4^6=4096$ choices. A cone from a singleton into a cospan with 3 base points and fibers of sizes 2 and 5 has $3\cdot2\cdot5=30$ choices. The limit of a discrete diagram of 4 sets each of size 3 has $3^4=81$ elements.

## Counterexample and common mistake

Not every cone is a limiting cone. For a discrete diagram of 2 sets each with 3 elements, a cone from a singleton is a pair of elements, of which there are 9. These singleton cones are the elements of the product, but only the projection cone from the 9-element product is the limit; choosing a particular pair as the apex gives a cone that is not universal because most other pairs do not factor through it.

### Common mistake

A common mistake is to define a limit only for discrete diagrams and forget the compatibility equations for non-discrete shapes. For a cospan, a candidate cone requires $f\circ \lambda_X=g\circ \lambda_Z$, not just arbitrary maps into the three objects. Omitting the equations gives a cone over the wrong diagram, namely the discrete one.

## Related concepts

This lesson builds on universal properties and products. It leads to colimits, completeness and cocompleteness of categories and preservation of limits by functors.
