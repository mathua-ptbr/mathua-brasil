# Polynomial maps and morphisms

A morphism between affine varieties is a map whose coordinate functions are regular polynomial functions. These maps compose and include isomorphisms between varieties, and they turn the category of affine varieties into the opposite of the category of finitely generated reduced algebras. This contravariance is practical: to prove two varieties are not isomorphic it often suffices to compare their coordinate rings.

## Definitions and hypotheses

Let $X\subset\mathbb{A}^n_k$ and $Y\subset\mathbb{A}^m_k$ be affine algebraic sets. A polynomial map $F:X\to Y$ is a map of the form
$$F(P)=(f_1(P),\dots,f_m(P))$$
where $f_1,\dots,f_m\in k[x_1,\dots,x_n]$ and $F(X)\subset Y$. A morphism of affine varieties is such a polynomial map. It is an isomorphism if there exists a polynomial map $G:Y\to X$ with $G\circ F=\operatorname{id}_X$ and $F\circ G=\operatorname{id}_Y$.

**Definition.** A dominant morphism $F:X\to Y$ is one whose image is Zariski dense in $Y$. For affine varieties over a field, dominance is equivalent to injectivity of $F^*:k[Y]\to k[X]$. The degree of a dominant morphism between integral affine curves is the field extension degree $[k(X):F^*k(Y)]$.

## Theorem and proof

**Theorem.** The contravariant functor $X\mapsto k[X]$ gives an anti-equivalence between affine varieties over $k$ and finitely generated reduced $k$-algebras. Every morphism $F:X\to Y$ induces a $k$-algebra homomorphism
$$F^*:k[Y]\to k[X],\qquad \bar{g}\mapsto \bar{g}\circ F,$$
and every $k$-algebra homomorphism $\varphi:k[Y]\to k[X]$ arises from a unique morphism $F:X\to Y$.

**Proof sketch.** Choose generators of $k[Y]$ represented by polynomial functions $g_1,\dots,g_m$. Given $\varphi$ set $f_i=\varphi(\bar{g}_i)\in k[X]$, lift each $f_i$ to a polynomial $\tilde{f}_i\in k[x_1,\dots,x_n]$ and define $F(P)=(\tilde{f}_1(P),\dots,\tilde{f}_m(P))$. The quotient relations of $Y$ hold on $F(P)$ because $\varphi$ respects the defining ideal, so $F(X)\subset Y$. Uniqueness follows because two morphisms with the same pullback agree on all coordinate functions and hence on all points. Composition of morphisms corresponds to reversed composition of algebra maps, which is exactly contravariance. This derivation reduces geometric isomorphism questions to algebra presentations.

The degree of a morphism is multiplicative under composition of dominant maps because field extension degrees multiply in towers.

## Worked example and failure modes

**Worked example.** Define $F:\mathbb{A}^1_k\to\mathbb{A}^2_k$ by $F(t)=(t^2,t^3)$. Its image lies in the cusp $C=V(y^2-x^3)$ because $t^6-t^6=0$. The induced map $F^*:k[C]\to k[t]$ sends $\bar{x}\mapsto t^2$ and $\bar{y}\mapsto t^3$. The subalgebra $k[t^2,t^3]$ is strictly smaller than $k[t]$ because $t$ is not a polynomial in $t^2$ and $t^3$. Hence $F$ is not an isomorphism onto its image even though it is bijective away from the singular origin.

**Counterexample.** Over $\mathbb{F}_p$ the Frobenius morphism $Fr:\mathbb{A}^1\to\mathbb{A}^1$ defined by $t\mapsto t^p$ is bijective on the $p$ points of the affine line. It is not an isomorphism because $Fr^*:k[t]\to k[t]$ sends $t\mapsto t^p$ and is not surjective: $t$ is not a polynomial in $t^p$. Bijectivity on points therefore does not imply an isomorphism of varieties.

**Common mistake.** A student may try to invert $F(t)=(t^2,t^3)$ by writing $t=y/x$ and treating $y/x$ as a regular function on the cusp. The quotient $y/x$ is only a rational function and has a pole or indeterminate value at the origin. Regularity requires the inverse to come from a polynomial in the coordinate ring $k[t^2,t^3]$, which no element provides.

## Related concepts

This lesson builds on coordinate rings and category basics. It connects to rational maps and birational equivalence, blowups and the study of singular curves.
