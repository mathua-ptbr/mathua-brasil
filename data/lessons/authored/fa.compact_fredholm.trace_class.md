# Trace-class operators

Trace-class operators are the operators with summable singular values. They form a Schatten ideal, carry an absolutely convergent basis-independent trace and are the dual of the compact operators on a Hilbert space.

## Trace class operators and trace norm

Let $H$ be a separable Hilbert space and let $T\in B(H)$ have singular values $s_n(T)$. Then $T$ is **trace class** when $\|T\|_1=\sum_{n=1}^{\infty}s_n(T)<\infty$. The quantity $\|T\|_1$ is the trace norm. Every trace-class operator is compact and is the product of two Hilbert-Schmidt operators; conversely a product of two Hilbert-Schmidt operators is trace class. If $(e_n)$ is any orthonormal basis then $\operatorname{tr}(T)=\sum_n\langle Te_n,e_n\rangle$ converges absolutely and is independent of the basis, with $|\operatorname{tr}(T)|\le\|T\|_1$. For a diagonal trace-class operator with eigenvalues $a=3$, $b=5$ and $c=7$ the trace is $3+5+7=15$. The trace is linear, cyclic when the products are trace class and satisfies $\operatorname{tr}(T^*)=\overline{\operatorname{tr}(T)}$. The dual of the compact operators $K(H)$ is isometrically isomorphic to the trace-class operators under $S\mapsto\operatorname{tr}(ST)$.

## Geometric trace norm and the Schatten ideal

A trace-class diagonal operator with singular values $a,a/k,a/k^2,\ldots$ has trace norm the geometric series $a\sum_{n=0}^{\infty}k^{-n}=a/(1-1/k)=ak/(k-1)$ for $a>0$ and integer $k>1$. With $a=36$ and $k=4$ this is $36\cdot4/3=48$.

## Theorem

The trace norm is an ideal norm: if $S$ is bounded and $T$ is trace class then $\|ST\|_1\le\|S\|\|T\|_1$ and $\|TS\|_1\le\|T\|_1\|S\|$.

### Proof sketch

**Proof sketch:** use the dual characterization $\|T\|_1=\sup\{|\operatorname{tr}(AT)|:\|A\|\le1\}$; then $|\operatorname{tr}(AST)|\le\|SA\|\|T\|_1\le\|S\|\|T\|_1$. The trace norm is complete and satisfies the triangle inequality, so the trace-class operators form a Banach space in which finite-rank operators are dense.

## Rank-one traces and finite-dimensional checks

For $u,v\in H$ the rank-one operator $T(x)=\langle x,u\rangle v$ has a single nonzero singular value $\|u\|\|v\|$, so it is trace class with trace $\operatorname{tr}(T)=\langle v,u\rangle$.

## Worked example

For $u=(3,-2)$ and $v=(4,5)$ the trace is $3\cdot4+(-2)\cdot5=12-10=2$. In finite dimensions the trace of a matrix is the sum of its diagonal entries and equals the sum of its eigenvalues counted with algebraic multiplicity. For a self-adjoint trace-class operator the trace norm equals $\sum|\lambda_n|$, while for a general trace-class operator it equals the sum of singular values, which are the eigenvalues of $|T|=\sqrt{T^*T}$. The trace of a commutator $[A,B]=AB-BA$ is zero whenever $AB$ and $BA$ are trace class, because cyclicity gives equal traces.

## Counterexample

The diagonal operator $T=\operatorname{diag}(1/n)$ on $\ell^2$ is Hilbert-Schmidt because $\sum_n1/n^2=\pi^2/6<\infty$. Its trace norm is $\sum_n1/n=\infty$, so it is not trace class. Thus the inclusion $S_1(H)\subseteq S_2(H)$ is strict in infinite dimensions; summability of squares is weaker than summability of the singular values themselves. The trace of $T$ is not given by an absolutely convergent series in any orthonormal basis, so the basis-independent trace formula cannot be applied to it.

### Common mistake

Assuming every Hilbert-Schmidt operator is trace class, or that every compact operator has a finite trace. The hierarchy in infinite dimensions is $S_1\subseteq S_2\subseteq K$, with strict inclusions. Also do not apply the cyclic property of trace to products that are not trace class without justification.

## Related concepts

This lesson builds on Hilbert-Schmidt operators and Schatten ideals. It prepares Schatten classes, the trace formula for integral operators and Fredholm determinants.
