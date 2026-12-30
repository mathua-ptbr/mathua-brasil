# Monads

A monad is an endofunctor equipped with unit and multiplication satisfying associativity and unit laws. Monads arise from adjunctions, model algebraic structures such as vector spaces or side effects in programming and organize categories of algebras. This lesson defines monads, analyzes the reader and writer monads on finite sets and counts the elements of iterated monad values.

## Definition and notation

A **monad** on a category $\mathcal{C}$ is a triple $(T,\eta,\mu)$ consisting of an endofunctor $T:\mathcal{C}\to\mathcal{C}$, a natural transformation $\eta:1_{\mathcal{C}}\Rightarrow T$ called the unit and a natural transformation $\mu:T^2\Rightarrow T$ called the multiplication, satisfying $\mu\circ T\mu=\mu\circ\mu T$ and $\mu\circ\eta T=1_T=\mu\circ T\eta$.

## Monads and the reader monad

For a fixed set $A$, the **reader monad** sends a set $X$ to $T(X)=X^A$, the set of functions from $A$ to $X$. The unit $\eta_X:X\to X^A$ sends $x$ to the constant function $a\mapsto x$ and the multiplication $\mu_X:(X^A)^A\to X^A$ sends $\Phi$ to the function $a\mapsto\Phi(a)(a)$. If $A$ has $a$ elements and $X$ has $n$ elements, then $T(X)$ has $n^a$ elements.

## Monad multiplication and iterated functor

The multiplication of the reader monad acts on $T(T(X))=(X^A)^A$. If $X$ has $n$ elements and $A$ has $a$ elements, then $T(X)$ has $n^a$ elements and $T(T(X))$ has $(n^a)^a=n^{a^2}$ elements. The monad laws say that evaluating nested reader functions at the diagonal is associative and that constant functions act as identities for this evaluation.

## Writer monads and finite monoids

For a finite monoid $M$ with $m$ elements, the **writer monad** sends a set $X$ to $T(X)=X\times M$, with the unit $x\mapsto(x,1_M)$ and multiplication $(x,a,b)\mapsto(x,ab)$ using the monoid multiplication. If $X$ has $n$ elements, then $T(X)$ has $nm$ elements and $T(T(X))=T(X\times M)$ has $n\cdot m^2$ elements.

## Theorem and proof sketch

**Proposition.** Every adjunction $F\dashv G$ produces a monad $T=G\circ F$ with unit $\eta:1\Rightarrow GF$ and multiplication $\mu=G\varepsilon F:GFGF\Rightarrow GF$. The reader and writer constructions satisfy the monad axioms directly.

- Proof. For an adjunction $F\dashv G$ with unit $\eta$ and counit $\varepsilon$, set $T=G\circ F$ and $\mu=G\varepsilon F$. The triangle identity $\varepsilon F\circ F\eta=1_F$ and its dual imply the monad unit laws $\mu\circ T\eta=1_T$ and $\mu\circ\eta T=1_T$ after applying $G$ and using naturality. The associativity law $\mu\circ T\mu=\mu\circ\mu T$ follows from naturality of $\varepsilon$ and the adjunction equations. For the reader monad, associativity of evaluation on the diagonal is immediate because the two nestings of a function of functions evaluate to the same value and constant functions satisfy both unit equations. For the writer monad, the monad laws are exactly the identity and associativity laws of the monoid $M$.

## Worked example

Take $A$ with 2 elements and $X$ with 3 elements. Then $T(X)=X^A$ has $3^2=9$ elements and $T(T(X))$ has $9^2=81=3^4$ elements. For the writer monad with a monoid $M$ of 5 elements and a set $X$ of 3 elements, $T(X)$ has 15 elements and $T(T(X))$ has $3\cdot25=75$ elements.

## Counterexample and common mistake

Not every endofunctor is a monad. For example the covariant power-set functor $\mathcal{P}$ on sets is a monad with unit singleton and multiplication union, but the functor $X\mapsto X\times2$ is not a monad on sets with the obvious product structure because there is no natural unit $X\to X\times2$. Having a functor alone does not provide the required natural transformations satisfying the laws.

### Common mistake

A common mistake is to think that the multiplication $\mu:T^2\Rightarrow T$ of a monad is the same as a multiplication on sets or on a monoid object. Here $\mu$ is a natural transformation flattening two layers of the functor; for the reader monad it evaluates a function of functions at the diagonal and for the writer monad it multiplies the monoid labels. Confusing $\mu$ with the monoid multiplication itself loses the naturality and size distinction.

## Related concepts

This lesson builds on adjoint functors and functor categories. It leads to Kleisli categories, Eilenberg-Moore categories, monad algebras and the theory of algebraic effects.
