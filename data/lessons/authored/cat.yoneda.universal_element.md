# Universal elements

A universal element is an element of a representable functor at a representing object. It packages the entire natural isomorphism between the functor and a hom functor into a single element, generalizing the notion of a universal arrow. This lesson defines universal elements, counts them for representable functors on sets and groupoids and explains how they detect natural isomorphisms.

## Definition and notation

Let $F:\mathcal{C}\to\mathbf{Set}$ be a functor. A **universal element** of $F$ is a pair $(c,u)$ consisting of an object $c$ of $\mathcal{C}$ and an element $u\in F(c)$ such that for every object $x$ and every element $a\in F(x)$ there is a unique morphism $f:c\to x$ with $F(f)(u)=a$. Equivalently, the map $\operatorname{Hom}(c,x)\to F(x)$ given by $f\mapsto F(f)(u)$ is a bijection for every $x$.

## Universal elements of representable functors

A pair $(c,u)$ is a universal element exactly when $F$ is represented by $c$ and $u$ corresponds to the identity $1_c$ under the Yoneda bijection. For the functor $F(X)=X^m$ of $m$-tuples on finite sets and an object $A$ with $n$ elements, $F(A)$ consists of all $m$-tuples of elements of $A$. Such an element is universal exactly when $n=m$ and the tuple lists all $n$ elements without repetition, so $F(A)$ contains $n!$ universal elements when $n=m$ and none otherwise.

## Universal elements as isomorphisms

For the covariant hom functor $F=\operatorname{Hom}(A,-)$, an element $u\in F(B)=\operatorname{Hom}(A,B)$ is universal exactly when $u$ is an isomorphism $A\to B$. Indeed the induced map $\operatorname{Hom}(B,X)\to\operatorname{Hom}(A,X)$ is precomposition with $u$, which is a bijection for all $X$ exactly when $u$ is invertible. Thus in finite sets the universal elements in $\operatorname{Hom}(A,B)$ are exactly the bijections from $A$ to $B$, numbering $n!$ when $|A|=|B|=n$ and 0 otherwise.

## Universal elements in groupoids

In a connected groupoid every morphism between two objects is an isomorphism. If a connected groupoid has $n$ objects and exactly $k$ isomorphisms between any two objects, then all $k$ elements of $\operatorname{Hom}(A,B)$ are isomorphisms and each is a universal element of $\operatorname{Hom}(A,-)$ lying in $\operatorname{Hom}(A,B)$. Hence there are $k$ such universal elements.

## Theorem and proof sketch

**Proposition.** A pair $(c,u)$ with $u\in F(c)$ is a universal element of $F$ if and only if the induced natural transformation $\operatorname{Hom}(c,-)\Rightarrow F$ is a natural isomorphism.

- Proof. Define $\alpha_x:\operatorname{Hom}(c,x)\to F(x)$ by $\alpha_x(f)=F(f)(u)$. Functoriality of $F$ gives naturality: for $g:x\to y$, $F(g)(\alpha_x(f))=F(g)(F(f)(u))=F(g\circ f)(u)=\alpha_y(g\circ f)$. If $\alpha_x$ is a bijection for every $x$, then $(c,u)$ satisfies the universal property by definition. Conversely, if $(c,u)$ is universal, each $\alpha_x$ is a bijection, hence $\alpha$ is a natural isomorphism by the componentwise criterion for natural isomorphisms. If $\alpha$ is a natural isomorphism, then $(c,u)$ is universal because the inverse at each object provides the unique factorization.

## Worked example

In $\mathbf{Set}$ let $F(X)=X^3$ and let $A$ have 3 elements. Then $F(A)=A^3$ has $3^3=27$ elements and exactly $3!=6$ of them are universal elements because they are the tuples listing all elements of $A$ once. If $A$ has 4 elements, $F(A)$ has 64 elements and none is universal since $4\ne3$. In a connected groupoid with 4 objects and 2 isomorphisms between every pair, there are 2 universal elements of $\operatorname{Hom}(A,-)$ in $\operatorname{Hom}(A,B)$ for fixed $A,B$.

## Counterexample and common mistake

The functor $F(X)=\mathcal{P}(X)$ on finite sets has no universal element. At a set $A$ with $n$ elements, $F(A)$ has $2^n$ elements, but for any $u\in\mathcal{P}(A)$ the induced map $\operatorname{Hom}(A,X)\to\mathcal{P}(X)$ takes values only in subsets whose cardinality is at most the cardinality of the image of $u$ and it cannot hit all subsets of $X$ when $X$ has more than $n$ elements. Thus not every element of a set-valued functor is universal.

### Common mistake

A common mistake is to think that every element of $F(c)$ is a universal element. Universality requires the induced hom-set maps to be bijections for all objects. For a representable functor the Yoneda bijection identifies natural transformations with all elements of $F(c)$, but only those corresponding to natural isomorphisms are universal elements.

## Related concepts

This lesson builds on representable functors and universal properties. It leads to the Yoneda lemma, adjunctions via universal arrows and the category of elements.
