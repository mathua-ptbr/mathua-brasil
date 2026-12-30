# Stone's theorem

Stone's theorem establishes a bijection between strongly continuous one-parameter unitary groups and self-adjoint operators. The self-adjoint generator is the infinitesimal motion of the group, and the spectral theorem converts the group into exponentials of the generator.

## One-parameter unitary groups and their generators

A **strongly continuous one-parameter unitary group** on a Hilbert space $H$ is a family $U(t)$, $t\in\mathbb{R}$, of unitary operators such that $U(s+t)=U(s)U(t)$ for all $s,t\in\mathbb{R}$, $U(0)=I$ and $t\mapsto U(t)x$ is continuous for every $x\in H$.

## Theorem

Stone's theorem states that there is a bijection between such groups and self-adjoint operators $A$ on $H$, given by $U(t)=e^{itA}$. The generator is defined by $Ax=\frac{1}{i}\lim_{t\to0}\frac{U(t)x-x}{t}$ on the domain of vectors for which the limit exists in norm. The domain $\operatorname{dom}A$ is dense and $A$ is self-adjoint.

### Proof sketch

**Proof sketch:** for a self-adjoint $A$ the spectral theorem and functional calculus define $U(t)=\int e^{it\lambda}\,dE(\lambda)$, which is unitary and strongly continuous with generator $A$. Conversely, a strongly continuous unitary group has a closed skew-symmetric generator $B$ obtained by differentiating at $t=0$; the spectral theory of unitary groups and the resolvent of $B$ produce a self-adjoint operator $A=iB$ with $U(t)=e^{itA}$. Equivalently, Stone's theorem follows from the spectral theorem for self-adjoint operators via the resolvent and Fourier inversion. The convention $e^{itA}$ makes the generator self-adjoint rather than skew-adjoint.

## Displacement bounds and spectral phases

For $x\in\operatorname{dom}A$ the function $t\mapsto U(t)x$ is differentiable with derivative $iU(t)Ax$, hence $\|U(t)x-x\|\le|t|\|Ax\|$ for all $t\in\mathbb{R}$.

## Worked example

With $t=7$ and $\|Ax\|=11$ the guaranteed upper bound is 77. The identity follows from $U(t)x-x=\int_0^t iU(s)Ax\,ds$ and the fact that $U(s)$ is an isometry. The spectrum of $U(t)$ is the image of the spectrum of $A$ under $\lambda\mapsto e^{it\lambda}$; in particular if $Ax=\lambda x$ then $U(t)x=e^{it\lambda}x$. If $A$ and $B$ are commuting self-adjoint generators then the product $W(t)=e^{itA}e^{itB}$ is a strongly continuous unitary group with generator the closure of $A+B$ on the common domain. On a common eigenvector with $Ax=\lambda x$ and $Bx=\mu x$, the generator $A+B$ has eigenvalue $\lambda+\mu$; with $\lambda=-7$ and $\mu=13$ this is 6.

## Generator norms and spectral representation

If the generator $A$ is bounded, then $\|A\|=\sup_{\lambda\in\sigma(A)}|\lambda|$ and $\|U(t)-I\|\le|t|\|A\|$. For a diagonal generator with eigenvalues $a=-9$, $b=12$ and $c=-5$ the norm is $\max(9,12,5)=12$. For an unbounded generator the operator norm is infinite, but $U(t)$ is still unitary of norm 1 for every $t$; the translation group $(U(t)f)(x)=f(x+t)$ on $L^2(\mathbb{R})$ has generator $i\,d/dx$ (or its self-adjoint convention depending on the sign) on $H^1(\mathbb{R})$, which is unbounded. Stone's theorem therefore separates boundedness of the generator from unitarity of the group. The group is norm continuous iff $A$ is bounded; strong continuity holds for every self-adjoint $A$ by the dominated convergence theorem applied to the spectral measure.

## Counterexample

Let $U(t)$ be the translation group $(U(t)f)(x)=f(x+t)$ on $L^2(\mathbb{R})$. For each fixed $f$ one has $\|U(t)f-f\|_2\to0$ as $t\to0$ by continuity of translation in $L^2$, so the group is strongly continuous. However $\|U(t)-I\|=2$ for every $t\ne0$: choose a high-frequency normalized exponential near the frequency where $e^{it\xi}=-1$, or use a shift of a function supported in two separated intervals. Thus the group is not norm continuous, and its generator is the unbounded operator $i\,d/dx$ rather than a bounded operator. Strong continuity is the correct hypothesis in Stone's theorem.

### Common mistake

Confusing strong continuity with norm continuity, or writing the generator as skew-adjoint instead of self-adjoint. With the standard physics convention $U(t)=e^{itA}$ the generator $A$ is self-adjoint; if one writes $U(t)=e^{tB}$ then $B$ is skew-adjoint. Also a strongly continuous unitary group can have an unbounded generator, as the translation group shows.

## Related concepts

This lesson builds on Spectral theorem for bounded self-adjoint operators, Projection-valued measures and Unbounded operators. It prepares the spectral theory of quantum dynamics, Hille-Yosida theory and Stone's theorem for representations of locally compact groups.
