# Isomorphisms and split morphisms

An isomorphism is a morphism with a two-sided inverse, the categorical notion of a reversible arrow. Split monomorphisms and split epimorphisms supply one-sided inverses and connect cancellation to retractions and sections. This lesson states the basic laws, counts split retractions in finite sets and studies inverse pairs in finite groupoids.

## Definition and notation

A morphism $f:x\to y$ is an **isomorphism** if there exists $g:y\to x$ with $g\circ f=1_x$ and $f\circ g=1_y$. Then $g$ is the inverse of $f$ and is unique. A **split monomorphism** is a morphism $i:x\to y$ with a retraction $r:y\to x$ satisfying $r\circ i=1_x$. A **split epimorphism** is a morphism $p:y\to x$ with a section $s:x\to y$ satisfying $p\circ s=1_x$.

## Isomorphisms and two-sided inverses

Being an isomorphism requires both inverse equations. In $\mathbf{Set}$ isomorphisms are bijections, so an isomorphism from an $n$-element set to an $m$-element set exists exactly when $n=m$ and then there are $n!$ choices. The inverse of an isomorphism is unique and isomorphisms are closed under composition: $(g\circ f)^{-1}=f^{-1}\circ g^{-1}$.

## Split monomorphisms and retractions

A split monomorphism is a monomorphism that is a section of some retraction. In $\mathbf{Set}$ every injection $i:X\to Y$ splits: choose a retraction $r$ that sends each point of $X$ back to itself and sends every element of $Y\setminus i(X)$ to any chosen element of $X$. If $|X|=a$ and $|Y|=b$, the number of pairs $(i,r)$ is $b(b-1)\cdots(b-a+1)\cdot a^{b-a}$. The injection $i$ is chosen first and then the $b-a$ remaining elements of $Y$ choose their images under $r$ freely.

## Inverse pairs in finite groupoids

In a groupoid every morphism is an isomorphism. For a disjoint union of $n$ copies of a one-object groupoid whose morphisms form a cyclic group of order $k$, inversion pairs each morphism with its inverse. The equation $g^2=1$ has one solution in a cyclic group of odd order and two solutions in a cyclic group of even order. Hence each copy has $(k+1)/2$ or $(k+2)/2$ unordered inverse pairs and $n$ copies multiply that count by $n$.

## Theorem and proof sketch

**Proposition.** A morphism is an isomorphism if and only if it is both a split monomorphism and a split epimorphism.

- Proof. If $f$ has inverse $g$, then $g$ is both a retraction and a section of $f$. Conversely, suppose $r\circ f=1_x$ and $f\circ s=1_x$ for the same morphism $f:x\to y$. Then $r=r\circ 1_y=r\circ(f\circ s)=(r\circ f)\circ s=1_x\circ s=s$. Thus the one-sided inverse is equal on both sides and $f$ has a two-sided inverse.

## Worked example

In $\mathbf{Set}$ take $|X|=2$ and $|Y|=4$. The injections $i:X\to Y$ number $4\cdot 3=12$. For each injection the two remaining points of $Y$ each choose one of the 2 points of $X$ as their image under $r$, giving $2^2=4$ retractions. Thus there are $12\cdot 4=48$ split-retraction pairs. In a cyclic group of order 6, inversion fixes the two elements of order at most 2 and pairs the other 4 elements into 2 pairs, giving 4 unordered inverse pairs or 12 across three disjoint copies.

## Counterexample and common mistake

In the category of topological spaces the inclusion of a closed interval into the plane is a monomorphism but not a split monomorphism: a continuous map from the plane onto the interval would contradict invariance of domain. So not every monomorphism in a category splits, even though every injection of sets does.

### Common mistake

A common error is to think that a morphism having a left inverse and a right inverse separately guarantees a two-sided inverse without checking that the two-sided equations use the same morphism. The proof above shows this is true for the same morphism $f$; however, a monomorphism that is not split has no left inverse at all and a bimorphism need not be an isomorphism in a general category.

## Related concepts

This lesson builds on monomorphisms and epimorphisms. It leads to groupoids, inverse pairs in finite categories and the definition of equivalent categories, which only require natural isomorphisms rather than strict inverses.
