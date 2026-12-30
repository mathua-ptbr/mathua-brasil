# Gelfand transform

The Gelfand transform represents a commutative unital Banach algebra as continuous functions on its space of characters. It is a contractive algebra homomorphism whose norm equals the spectral radius and whose kernel is the radical of the algebra.

## Characters and the Gelfand transform

Let $\mathbb{A}$ be a commutative unital complex Banach algebra with identity 1. A **character** is a nonzero algebra homomorphism $\varphi:\mathbb{A}\to\mathbb{C}$, so $\varphi(ab)=\varphi(a)\varphi(b)$ and $\varphi(\alpha a+\beta b)=\alpha\varphi(a)+\beta\varphi(b)$. Every character satisfies $\varphi(1)=1$ and $\|\varphi\|=1$: if $|\varphi(a)|>\|a\|$ then $1-a/\varphi(a)$ is invertible by the Neumann series, while $\varphi(1-a/\varphi(a))=0$, impossible for a unital homomorphism. The **maximal ideal space** is $\Delta(\mathbb{A})=\{\varphi\text{ character}\}$ with the weak-star topology inherited from the algebraic dual. The **Gelfand transform** is $\Gamma:\mathbb{A}\to C(\Delta(\mathbb{A}))$, $\Gamma(a)(\varphi)=\varphi(a)$. It is a unital algebra homomorphism and is contractive: $\|\Gamma(a)\|_\infty\le\|a\|$. For $\mathbb{A}=\mathbb{C}^3$ the characters are the three coordinate evaluations; the element $(13,8,-12)$ has Gelfand transform value 13 at the first coordinate character.

## Theorem

In a commutative unital complex Banach algebra, $\|\Gamma(a)\|_\infty=\sup_{\varphi\in\Delta(\mathbb{A})}|\varphi(a)|=\rho(a)$ for every $a\in\mathbb{A}$.

## Gelfand transform norm and spectral radius

### Proof sketch

**Proof sketch:** for any character $\varphi$ the value $\varphi(a)$ belongs to $\sigma(a)$. Indeed, putting $\lambda=\varphi(a)$, the element $a-\lambda1$ maps to 0 and cannot be invertible because a character sends an invertible element to a nonzero scalar. Hence $|\varphi(a)|\le\rho(a)$. Conversely, for every $\lambda\in\sigma(a)$ the element $a-\lambda1$ is not invertible, so it generates a proper ideal contained in a maximal ideal $M$; in a commutative unital Banach algebra $M$ is closed and $\mathbb{A}/M\cong\mathbb{C}$ by Gelfand-Mazur, producing a character $\varphi$ with $\ker\varphi=M$ and $\varphi(a)=\lambda$. Therefore the supremum of $|\varphi(a)|$ over characters equals $\rho(a)$.

## Worked example

For the element $(8,14,-8)\in\mathbb{C}^3$ the norm is $\max(8,14,8)=14$.

## Radical and finite-dimensional examples

The kernel of the Gelfand transform is the **radical** $\operatorname{rad}(\mathbb{A})=\bigcap_{\varphi\in\Delta(\mathbb{A})}\ker\varphi$, equal to the set of elements with $\rho(a)=0$ in the commutative case. In the finite-dimensional algebra $\mathbb{A}=\mathbb{C}[x]/(x^n)$ of dimension $n$, the element $x$ is nilpotent: $x^n=0$. Any character $\varphi$ satisfies $\varphi(x)^n=\varphi(x^n)=0$, so $\varphi(x)=0$; hence the only character is evaluation at 0 and $\Gamma(p)$ is the constant term of $p$. The kernel is the ideal $(x)$ spanned by $x,x^2,\dots,x^{n-1}$, which has dimension $n-1$. For $n=59$ the radical has dimension 58. This algebra is local: every element with zero constant term is nilpotent, while elements with nonzero constant term are invertible by the Neumann series, so the ideal $(x)$ is the unique maximal ideal.

## Counterexample

On the noncommutative algebra $M_2(\mathbb{C})$ there are no nonzero algebra homomorphisms to $\mathbb{C}$. The kernel of such a homomorphism would be a proper two-sided ideal, but the only two-sided ideals of $M_2(\mathbb{C})$ are 0 and the whole algebra. A nonzero homomorphism with zero kernel would be injective, which is impossible for dimension reasons. Hence $\Delta(M_2(\mathbb{C}))$ is empty and the Gelfand transform is the zero map, showing that the Gelfand transform does not capture the spectrum of a noncommutative Banach algebra.

### Common mistake

Thinking that the Gelfand transform is isometric for every commutative Banach algebra. The norm inequality $\|\Gamma(a)\|_\infty\le\|a\|$ can be strict for general commutative Banach algebras; equality of spectral radius with the norm comes from the C-star identity, not from commutativity alone. Also do not confuse the radical with the set of nilpotent elements in infinite dimensions.

## Related concepts

This lesson builds on Spectrum of an element, Spectral radius formula and Banach algebras. It prepares Characters and maximal ideals, Gelfand-Naimark theorem and the functional calculus on commutative algebras.
