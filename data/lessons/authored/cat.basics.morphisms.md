# Monomorphisms and epimorphisms

Monomorphisms and epimorphisms are the categorical versions of injective and surjective maps. They are defined by cancellation rather than by inspecting elements, so they make sense in any category. In the category of sets they coincide with injections and surjections and that concrete setting supplies finite counts for practice.

## Definition and notation

A morphism $f:x\to y$ is a **monomorphism** when $f\circ g=f\circ h$ implies $g=h$ for every pair of morphisms $g,h:z\to x$. It is an **epimorphism** when $g\circ f=h\circ f$ implies $g=h$ for every pair $g,h:y\to z$. A morphism that is both a monomorphism and an epimorphism is called a **bimorphism**. In a concrete category these are left-cancellable and right-cancellable morphisms respectively.

## Monomorphisms and left cancellation

In $\mathbf{Set}$, a function $f:X\to Y$ is a monomorphism exactly when it is injective. If $f(x_1)=f(x_2)$ for distinct $x_1,x_2$, take two maps from a singleton into $X$ with values $x_1$ and $x_2$; composing with $f$ gives the same map, violating left cancellation. Conversely, injectivity gives left cancellation immediately. The number of monomorphisms from an $a$-element set to a $b$-element set is the falling factorial $b(b-1)\cdots(b-a+1)$.

## Epimorphisms and right cancellation

In $\mathbf{Set}$, a function is an epimorphism exactly when it is surjective. If $f$ omits a point $y\in Y$, two maps $Y\to\{0,1\}$ that differ only at $y$ have equal composites with $f$, violating right cancellation. Conversely, surjectivity gives right cancellation. The number of epimorphisms from an $n$-element set onto a $k$-element set is counted by inclusion-exclusion as $\sum_{i=0}^{k}(-1)^i\binom{k}{i}(k-i)^n$.

## Monomorphisms and epimorphisms in finite sets

In $\mathbf{Set}$ the bimorphisms are exactly the bijections. A map that is both injective and surjective is bijective and any bijection is both. Between an $n$-element set and an $m$-element set a bijection exists only when $n=m$ and then there are $n!$ bijections. In a general category this coincidence can fail: a monomorphism need not be an epimorphism and a bimorphism need not be an isomorphism.

## Theorem and proof sketch

**Proposition.** Every split monomorphism is a monomorphism and every split epimorphism is an epimorphism.

- Proof. Suppose $f:x\to y$ has a left inverse $r:y\to x$ with $r\circ f=1_x$. If $f\circ g=f\circ h$, compose on the left with $r$ to obtain $r\circ f\circ g=r\circ f\circ h$, hence $g=h$. Thus $f$ is a monomorphism. The dual argument shows that a morphism with a right inverse is an epimorphism.

## Worked example

In $\mathbf{Set}$, take $a=3$ and $b=5$. The number of monomorphisms from a 3-element set to a 5-element set is $5\cdot 4\cdot 3=60$. The number of epimorphisms from a 5-element set to a 3-element set is counted by inclusion-exclusion: $3^5-3\cdot 2^5+3\cdot 1^5=243-96+3=150$.

## Counterexample and common mistake

The inclusion $\mathbb{Z}\hookrightarrow\mathbb{Q}$ in the category of rings with unital ring homomorphisms is an epimorphism but not a surjection: any ring homomorphism out of $\mathbb{Q}$ is determined by its values on $\mathbb{Z}^{-1}$, so it is right-cancellable. Thus in categories outside $\mathbf{Set}$, epimorphism cannot be tested by checking surjectivity on underlying sets.

### Common mistake

A frequent error is to assume that every monomorphism splits. The inclusion of the even integers $2\mathbb{Z}\hookrightarrow\mathbb{Z}$ is injective and hence a monomorphism in abelian groups, but it has no retraction: a group homomorphism $r:\mathbb{Z}\to2\mathbb{Z}$ with $r(2k)=2k$ for all $k$ would have to satisfy $r(1)\cdot2=2$, forcing $r(1)=1$, which is not in the image $2\mathbb{Z}$.

## Related concepts

This lesson builds on categories and composition. It leads to isomorphisms and split morphisms, equalizers and the duality between monomorphisms and epimorphisms in opposite categories.
