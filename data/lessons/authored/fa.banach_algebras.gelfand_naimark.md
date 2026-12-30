# Gelfand-Naimark theorem

The commutative Gelfand-Naimark theorem identifies every commutative unital C-star algebra with $C(X)$ for a compact Hausdorff space $X$ of characters. The noncommutative theory represents a general C-star algebra faithfully on a Hilbert space, so both forms convert abstract algebra into concrete function or operator algebras.

## Commutative Gelfand-Naimark theorem

Let $\mathbb{A}$ be a commutative unital complex C-star algebra. Let $\Delta(\mathbb{A})$ be the set of nonzero complex algebra homomorphisms (characters) with the weak-star topology coming from the dual pairing between $\mathbb{A}$ and $\mathbb{A}^*$.

## Theorem

Then $\Delta(\mathbb{A})$ is a compact Hausdorff space and the Gelfand transform $\Gamma:\mathbb{A}\to C(\Delta(\mathbb{A}))$, $\Gamma(a)(\varphi)=\varphi(a)$, is an isometric $*$-isomorphism onto $C(\Delta(\mathbb{A}))$. The involution is respected: $\Gamma(a^*)(\varphi)=\varphi(a^*)=\overline{\varphi(a)}=\overline{\Gamma(a)(\varphi)}$.

### Proof sketch

**Proof sketch:** characters are continuous of norm 1 and the character space is weak-star compact by Alaoglu and closedness of the multiplicative relations. The Gelfand transform is an algebra homomorphism with $\|\Gamma(a)\|_\infty\le\|a\|$. The C-star identity upgrades this to equality: $\|\Gamma(a)\|_\infty^2=\|\Gamma(a^*a)\|_\infty\le\|a^*a\|=\|a\|^2$ etc., using that the Gelfand transform norm equals the spectral radius and that $a^*a$ is normal. Surjectivity onto $C(\Delta(\mathbb{A}))$ follows from the Stone-Weierstrass theorem applied to the closed self-adjoint subalgebra $\Gamma(\mathbb{A})$ which separates points and contains constants. The nonunital version identifies $\mathbb{A}$ with $C_0(X)$.

## Norm from character values and spectral radius

For a commutative unital C-star algebra the Gelfand transform norm equals the operator norm: $\|a\|=\sup_{\varphi\in\Delta(\mathbb{A})}|\varphi(a)|=\rho(a)$ for every $a\in\mathbb{A}$. The first equality is the isometric part of Gelfand-Naimark; the second is the standard identification of the Gelfand norm with the spectral radius. Because $a$ is normal in a commutative algebra, this is consistent with the general C-star fact $\|a\|=\rho(a)$ for normal elements.

## Worked example

For example in $\mathbb{A}=\mathbb{C}^3\cong C(\{1,2,3\})$ an element with coordinate values $8,14,-8$ has norm $\max(8,14,8)=14$. In $C(X)$ the norm is just the supremum norm of the function. The equality is a strict strengthening of the contractive inequality $\|\Gamma(a)\|_\infty\le\|a\|$ valid in a general commutative Banach algebra; the extra strength comes from the C-star identity and the fact that the involution makes the range closed under complex conjugation.

## Maximal ideals and finite-dimensional quotients

In $C(X)$ with $X$ compact Hausdorff, the characters are exactly the point evaluations $f\mapsto f(x)$ with $x\in X$. For each $x$ the evaluation kernel $M_x=\{f\in C(X):f(x)=0\}$ is a maximal ideal, the quotient $C(X)/M_x$ is isomorphic to $\mathbb{C}$ via evaluation and $M_x$ has codimension 1. If $X$ has $n$ points then $C(X)\cong\mathbb{C}^n$ has dimension $n$ and $M_x$ has dimension $n-1$; for $n=59$ the maximal ideal has dimension 58. These ideals are the closed maximal ideals of $C(X)$, and every proper closed ideal is contained in some $M_x$ by the character bijection from the Gelfand-Mazur theorem. In the noncommutative setting the Gelfand-Naimark-Segal construction represents $\mathbb{A}$ faithfully on a Hilbert space, and the Gelfand-Naimark theorem for general C-star algebras states that every C-star algebra is isometrically $*$-isomorphic to a norm-closed $*$-subalgebra of bounded operators on a Hilbert space.

## Counterexample

The algebra $M_2(\mathbb{C})$ is a unital C-star algebra, but it cannot be isomorphic to $C(X)$ for any compact Hausdorff space $X$, because $C(X)$ is commutative while $M_2(\mathbb{C})$ is not: the matrices $E_{12}$ and $E_{21}$ satisfy $E_{12}E_{21}\ne E_{21}E_{12}$. Thus the commutative Gelfand-Naimark theorem needs the hypothesis that $\mathbb{A}$ is commutative; noncommutative C-star algebras require Hilbert-space representation theory instead.

### Common mistake

Applying the commutative Gelfand-Naimark identification to a noncommutative C-star algebra, or treating the Gelfand transform as a $*$-isomorphism when the involution is ignored. Also in the nonunital case the target is $C_0(X)$ rather than $C(X)$ with an identity.

## Related concepts

This lesson builds on C-star algebras, Characters and maximal ideals and Gelfand transform. It prepares spectral theorems for normal operators, Stone's theorem and von Neumann algebras.
