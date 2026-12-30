# Essential spectrum

The essential spectrum records the part of the spectrum stable under compact perturbations. For bounded operators on Hilbert spaces it is the complement of the Fredholm domain, and for normal or self-adjoint operators it is detected by Weyl sequences of orthonormal vectors.

## Essential spectrum via Weyl sequences

Let $H$ be a Hilbert space and $T\in B(H)$. For self-adjoint or normal $T$, a scalar $\lambda$ belongs to the essential spectrum $\sigma_{\mathrm{ess}}(T)$ iff there exists a Weyl sequence: a sequence $(x_n)$ in $H$ with $\|x_n\|=1$, $x_n\rightharpoonup0$ weakly and $\|(T-\lambda I)x_n\|\to0$. For a general bounded operator one defines the essential spectrum as the complement of the Fredholm domain, $\sigma_{\mathrm{ess}}(T)=\{\lambda\in\mathbb{C}:T-\lambda I\text{ is not Fredholm}\}$; for normal and self-adjoint operators the two descriptions agree.

## Theorem

The essential spectrum is invariant under compact perturbations: $\sigma_{\mathrm{ess}}(T+K)=\sigma_{\mathrm{ess}}(T)$ for every compact $K$.

### Proof sketch

**Proof sketch:** Atkinson's theorem makes Fredholmness equivalent to invertibility in the Calkin algebra $B(H)/K(H)$, so adding a compact operator does not change the coset of $T-\lambda I$ modulo compacts. The Weyl sequence description follows by taking orthonormal vectors in the infinite-dimensional or nonclosed spectral subspace detected by non-Fredholmness.

## Constructing Weyl sequences for nearly constant diagonal operators

On $\ell^2$ let $A$ be diagonal with entries $a+c/n$, where $c>0$. The diagonal operator with entries $c/n$ is compact and is a compact perturbation of zero, so $A$ differs from $aI$ by a compact operator. Hence $\sigma_{\mathrm{ess}}(A)=\{a\}$. An explicit Weyl sequence is $e_n$: it has norm 1, converges weakly to 0 and satisfies $\|(A-aI)e_n\|=c/n\to0$.

## Worked example

To make this error at most $1/m$ one needs $c/n\le1/m$, which is equivalent to $n\ge cm$; the smallest integer index is $cm$. With $c=9$ and $m=6$ the smallest index is 54. This makes the compact-perturbation intuition quantitative and shows how the Weyl sequence escapes to infinity.

## Essential spectra of shifts and infinite-multiplicity eigenvalues

The unilateral shift $S$ on $\ell^2$ has essential spectrum the unit circle $\{\zeta:|\zeta|=1\}$. The scaled shift $rS$ has essential spectrum the circle of radius $r$, so for a real point $k>r$ the distance to that circle is $k-r$; with $r=8$ and $k=21$ the distance is 13. On the other hand, if a diagonal operator has the value $a/k$ repeated infinitely many times for every $k\ge1$, then each $a/k$ is an eigenvalue of infinite multiplicity and hence belongs to the essential spectrum, together with the accumulation point 0. The points of this essential spectrum at least $1/d$ satisfy $a/k\ge1/d$, that is $k\le ad$; with $a=7$ and $d=4$ there are 28 such points. Infinite multiplicity promotes an eigenvalue into the essential spectrum, while isolated eigenvalues of finite multiplicity stay outside it.

## Counterexample

The compact diagonal operator $K=\operatorname{diag}(1/n)$ on $\ell^2$ has spectrum $\{0\}\cup\{1/n:n\ge1\}$. Each nonzero $1/n$ is an isolated eigenvalue of multiplicity one, so $K-\lambda I$ is Fredholm there and those points are not in the essential spectrum. The essential spectrum of $K$ is only $\{0\}$. This refutes the claim that the essential spectrum always equals the spectrum; compact perturbations remove isolated finite-multiplicity eigenvalues from the essential spectrum.

### Common mistake

Forgetting that essential spectrum concerns Fredholmness or infinite multiplicity rather than every eigenvalue, or assuming it changes under a compact perturbation. Also in the Weyl sequence criterion one needs $x_n\rightharpoonup0$ weakly, not merely $\|x_n\|=1$ and $\|(T-\lambda)x_n\|\to0$; without weak convergence ordinary eigenvectors would also be detected.

## Related concepts

This lesson builds on Riesz-Schauder theory, Fredholm operators and compact perturbations. It prepares Fredholm index and the spectral theory of perturbations and Schrodinger operators.
