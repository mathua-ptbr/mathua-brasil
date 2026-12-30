# Tensor bundles and differential forms

Tensor bundles collect multilinear objects over a manifold, and differential forms are their alternating part. Alternation reduces components and makes wedge products and pullbacks computable.

## Definition

For a smooth $n$-manifold $M$, a tensor field of type $(r,s)$ is a smooth section of $(TM)^{\otimes r}\otimes(T^*M)^{\otimes s}$, whose fiber at $p$ has dimension $n^{r+s}$. A differential $k$-form is a smooth section of $\Lambda^kT^*M$, where the fiber consists of alternating $k$-linear maps on $T_pM$. In coordinates
$$\omega=\sum_{i_1<\cdots<i_k}\omega_{i_1\cdots i_k}\,dx^{i_1}\wedge\cdots\wedge dx^{i_k},$$
with skew-symmetric components. The exterior derivative $d:\Omega^k(M)\to\Omega^{k+1}(M)$ is defined by the standard alternating formula involving derivatives and Lie brackets.

## Theorem and proof

**Theorem.** The fiber $\Lambda^k(T_p^*M)$ has dimension $\binom nk$, which is zero for $k>n$. For forms of degrees $p$ and $q$,
$$\alpha\wedge\beta=(-1)^{pq}\beta\wedge\alpha.$$
The exterior derivative satisfies $d^2=0$ and $d(\alpha\wedge\beta)=d\alpha\wedge\beta+(-1)^p\alpha\wedge d\beta$, and smooth maps satisfy $F^*(d\alpha)=d(F^*\alpha)$.

**Proof sketch.** Choose a covector basis $e^1,\dots,e^n$. A basis of $\Lambda^k$ consists of increasing wedges $e^{i_1}\wedge\cdots\wedge e^{i_k}$ because repeats vanish and reordering changes only sign. Counting increasing $k$-tuples gives $\binom nk$. Swapping two adjacent one-forms gives a minus sign, so moving a $p$-form past a $q$-form gives $(-1)^{pq}$. In coordinates $d^2=0$ because partial derivatives commute, and naturality follows from the chain rule.

## Worked example

On $\mathbb R^4$ the space of 2-forms has basis size $\binom42=6$. On $\mathbb R^3$ take $\alpha=2\,dx+3\,dy$ and $\beta=4\,dx+5\,dy$. Then
$$\alpha\wedge\beta=(2\cdot5-3\cdot4)\,dx\wedge dy=(10-12)\,dx\wedge dy=-2\,dx\wedge dy.$$
The coefficient is the determinant of the $2\times2$ coefficient matrix.

## Counterexample

The tensor $dx\otimes dx$ is a nonzero symmetric 2-tensor, whereas $dx\wedge dx=0$ because forms are alternating. Also $dx^1\wedge dx^2=-dx^2\wedge dx^1$, so treating the wedge product as commutative is wrong. A $k$-form with $k>n$ is identically zero.

## Common misconceptions

Students often treat the components of a $k$-form as unrelated functions of all indices. Only increasing index tuples are independent. Another error is to omit the sign $(-1)^p$ in the graded Leibniz rule or the factor $(-1)^{pq}$ in graded commutativity.

## Related concepts

Builds on the cotangent bundle, multilinear tensor spaces and pullbacks. It leads to Lie derivatives, the Frobenius theorem and curvature forms on bundles.
