# Spectral theorem for normal operators

The spectral theorem for normal operators replaces the real-line spectral measure of a self-adjoint operator by a projection-valued measure on the complex plane. Normality gives orthogonal spectral projections, a functional calculus for continuous functions on the spectrum and a Hilbert-Schmidt trace formula in finite dimensions.

## Spectral theorem for normal operators

Let $H$ be a complex Hilbert space and let $T\in B(H)$ be normal, so $TT^*=T^*T$.

## Theorem

There is a unique projection-valued measure $E$ on the Borel subsets of $\mathbb{C}$ supported on the compact spectrum $\sigma(T)$ such that $T=\int_{\mathbb{C}}\lambda\,dE(\lambda)$. The spectral theorem is equivalent to the existence of a unitary equivalence between $T$ and multiplication by a bounded Borel function on a direct sum of measure spaces. For every continuous function $f:\sigma(T)\to\mathbb{C}$ the functional calculus satisfies $\|f(T)\|=\sup_{\lambda\in\sigma(T)}|f(\lambda)|$ and $\sigma(f(T))=f(\sigma(T))$. The operator norm is the largest spectral modulus: $\|T\|=\sup_{\lambda\in\sigma(T)}|\lambda|$. For a normal diagonal operator with eigenvalues $a=-8$, $b=14$ and $c=-5$ the norm is $\max(8,14,5)=14$.

### Proof sketch

**Proof sketch:** write $T=A+iB$ with $A=(T+T^*)/2$ and $B=(T-T^*)/(2i)$ self-adjoint and commuting; commuting self-adjoint operators have a joint spectral measure in the plane, and polynomial approximation on $\sigma(T)$ extends to continuous functions.

## Polynomial and functional calculus norms

For a normal operator the identity $\|f(T)\|=\sup_{\lambda\in\sigma(T)}|f(\lambda)|$ turns every norm computation into a supremum over the spectrum. In particular $\|T^k\|=\|T\|^k$ and $\|p(T)\|=\sup_{\lambda\in\sigma(T)}|p(\lambda)|$ for every polynomial $p$.

## Worked example

For a real-eigenvalue example with eigenvalues $a=5$ and $b=3$ and $p(z)=d z^2+c$ with $d=5$ and $c=9$, the values are $p(5)=5\cdot25+9=134$ and $p(3)=5\cdot9+9=54$, so the norm is 134. Over $\mathbb{C}$ the same formula uses the modulus $|p(\lambda)|$ at complex spectral points. Normality is necessary for this isometric functional calculus: a non-normal Jordan block can have a large off-diagonal entry that is invisible to eigenvalues. For bounded Borel functions the functional calculus extends from continuous functions by strong-operator limits.

## Frobenius norms and spectral diagonalization

In finite dimensions a normal operator is unitarily diagonalizable: there is an orthonormal basis of eigenvectors and $T=U\Lambda U^*$ with $U$ unitary and $\Lambda$ diagonal. Unitary conjugation preserves the Frobenius (Hilbert-Schmidt) norm, so $\|T\|_{HS}^2=\sum_i|\lambda_i|^2$, and it preserves the trace, so $\operatorname{tr}(T)=\sum_i\lambda_i$. For a normal operator with eigenvalues $a=7$, $b=-12$ and $c=-7$ the sum of squared moduli is $49+144+49=242$. Distinct eigenspaces are orthogonal, and the spectral projection onto an eigenvalue is the orthogonal projection onto its eigenspace. This finite-dimensional picture is the model for the general spectral theorem, where integrals replace finite sums and orthogonal spectral projections replace coordinate projections.

## Counterexample

Let $T=[[1,1],[0,1]]$ on $\mathbb{C}^2$. Its only eigenvalue is 1, so its spectrum is $\{1\}$ and the spectral radius is 1. However $T^*T=[[1,1],[1,2]]$ and $TT^*=[[2,1],[1,1]]$ differ, so $T$ is not normal, and $\|T\|=1$ but $T^2=[[1,2],[0,1]]$ has norm larger than 1. Thus the normal spectral norm formula $\|T^k\|=\|T\|^k$ fails for a non-normal matrix even though all eigenvalues are real.

### Common mistake

Thinking that every matrix with real eigenvalues is normal, or that the spectral theorem for normal operators applies to all bounded operators. Also forgetting that a normal operator may have complex eigenvalues anywhere in a compact subset of the complex plane, not only on the real line or unit circle.

## Related concepts

This lesson builds on Normal operators, Spectral theorem for bounded self-adjoint operators and functional calculus. It prepares Unitary operators, Stone's theorem and the spectral theory of both normal and non-normal operators.
