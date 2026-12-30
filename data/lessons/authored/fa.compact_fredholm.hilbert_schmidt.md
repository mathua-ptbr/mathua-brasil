# Hilbert-Schmidt operators

Hilbert-Schmidt operators are bounded operators whose squared singular values form a summable series. They form a Hilbert space under a trace inner product and a two-sided ideal contained in the compact operators.

## Hilbert-Schmidt norm and trace

Let $H$ and $K$ be separable Hilbert spaces and let $T:H\to K$ be bounded. Choose an orthonormal basis $(e_i)$ of $H$. The Hilbert-Schmidt norm is $\|T\|_{HS}=(\sum_i\|Te_i\|^2)^{1/2}$, and $T$ is **Hilbert-Schmidt** when this sum is finite. The sum is independent of the basis because $\sum_i\|Te_i\|^2=\sum_{i,j}|\langle Te_i,f_j\rangle|^2$ for any orthonormal bases of both spaces, which is the sum of squares of all matrix entries. Equivalently $\|T\|_{HS}^2=\operatorname{tr}(T^*T)=\sum_n s_n(T)^2$. For diagonal singular values $a=12$, $b=15$ and $c=6$ the squared Hilbert-Schmidt norm is $144+225+36=405$. For the $2\times2$ matrix with entries $a=7$, $b=4$, $c=3$ and $d=1$ the squared norm is $49+16+9+1=75$. Hilbert-Schmidt operators form a Hilbert space with inner product $\langle S,T\rangle_{HS}=\operatorname{tr}(S^*T)$.

## Ideal property and operator norm bound

Every Hilbert-Schmidt operator is compact, since $\sum_i\|Te_i\|^2<\infty$ implies $\|Te_i\|\to0$ and $T$ is the norm limit of its finite-rank partial sums. The operator norm is dominated by the Hilbert-Schmidt norm: $\|T\|\le\|T\|_{HS}$, because for a unit vector $x$ the norm $\|Tx\|$ is at most $(\sum_i\|Te_i\|^2)^{1/2}$.

## Theorem

The Hilbert-Schmidt class is a two-sided ideal: if $S\in B(H)$ then $\|ST\|_{HS}\le\|S\|\|T\|_{HS}$ and $\|TS\|_{HS}\le\|T\|_{HS}\|S\|$. With $\|S\|=8$ and $\|T\|_{HS}=6$ the guaranteed upper bound is 48.

### Proof sketch

**Proof sketch:** $\|STe_i\|\le\|S\|\|Te_i\|$, so squaring and summing gives the first inequality; the second follows by applying the first to $ST^*$ and using $\|S^*\|=\|S\|$ and $\|T^*\|_{HS}=\|T\|_{HS}$. The inequalities are sharp for rank-one operators.

## Diagonal examples and compactness

For a diagonal operator $D=\operatorname{diag}(d_n)$ on $\ell^2$ the Hilbert-Schmidt condition is $\sum_n|d_n|^2<\infty$, and the squared Hilbert-Schmidt norm is $\sum_n|d_n|^2$. Every operator on a finite-dimensional Hilbert space is Hilbert-Schmidt because the sum has finitely many terms.

## Worked example

In infinite dimensions the compact diagonal operator $D=\operatorname{diag}(1/\sqrt n)$ satisfies $d_n\to0$ and is compact, but $\sum_n|d_n|^2=\sum_n1/n$ diverges, so it is not Hilbert-Schmidt. This shows that the inclusion $S_2(H)\subseteq K(H)$ is strict in infinite dimensions. The Hilbert-Schmidt class is closed under adjoints because $\|T^*\|_{HS}=\|T\|_{HS}$, which follows by summing the same matrix entries in the other order.

## Counterexample

On $\ell^2$ let $T=\operatorname{diag}(1/\sqrt n)$. Then $\|Te_n\|=1/\sqrt n\to0$, so $T$ is compact and is the norm limit of finite-rank truncations. However $\|T\|_{HS}^2=\sum_{n=1}^{\infty}1/n=\infty$, so $T$ is not Hilbert-Schmidt. This refutes the converse claim that every compact operator is Hilbert-Schmidt: compactness requires singular values to tend to zero, while Hilbert-Schmidt requires their squares to be summable.

### Common mistake

Confusing the Hilbert-Schmidt norm with the operator norm, or thinking compactness implies Hilbert-Schmidt summability. The inequality is $\|T\|\le\|T\|_{HS}$ and can be strict: the identity on $\mathbb{C}^2$ has operator norm 1 and Hilbert-Schmidt norm $\sqrt2$. Also the Hilbert-Schmidt norm is basis-independent only for complete orthonormal systems.

## Related concepts

This lesson builds on Compact operators and Hilbert spaces. It prepares Trace-class operators, Schatten classes and integral operator theory.
