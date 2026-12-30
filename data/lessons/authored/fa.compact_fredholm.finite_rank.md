# Finite-rank approximation

A finite-rank operator has finite-dimensional range and is a finite sum of rank-one operators. Rank inequalities control products and sums, rank-one norms and traces have closed formulas, and on Hilbert spaces finite-rank operators approximate every compact operator in operator norm.

## Finite-rank operators and rank inequalities

An operator $T:X\to Y$ has **finite rank** when $\operatorname{ran}T$ is finite-dimensional, with $\operatorname{rank}T=\dim\operatorname{ran}T$. On a Hilbert space a rank-one operator is $T(x)=\langle x,u\rangle v$, and every finite-rank operator is a finite sum of such operators.

## Theorem

For bounded $A:Y\to Z$ and $B:X\to Y$ the rank inequality is $\operatorname{rank}(AB)\le\min(\operatorname{rank}A,\operatorname{rank}B)$.

### Proof sketch

Indeed $\operatorname{ran}(AB)\subseteq\operatorname{ran}A$, and $AB$ factors through the finite-dimensional space $\operatorname{ran}B$, so its rank is at most $\dim\operatorname{ran}B$.

## Worked example

With $r=7$ and $s=3$ the bound is $\min(7,3)=3$. For sums into an $n$-dimensional space, $\operatorname{rank}(A+B)\le\min(n,r+s)$ because $\operatorname{ran}(A+B)\subseteq\operatorname{ran}A+\operatorname{ran}B$ and that sum has dimension at most $r+s$. With $n=5$, $r=4$ and $s=3$ the bound is $\min(5,7)=5$. Both bounds are universal upper bounds and can be strict.

## Rank-one norms and traces

For $T(x)=\langle x,u\rangle v$ with $u,v\ne0$, Cauchy-Schwarz gives $\|Tx\|\le\|x\|\|u\|\|v\|$, and equality holds at $x=u/\|u\|$ because $T(u/\|u\|)=\|u\|v$. Hence $\|T\|=\|u\|\|v\|$. If $u=s(p,q)$ where $(p,q,h)$ is a Pythagorean triple and $v$ has length $t$, the norm is $sht$. With $s=9$, legs $p=-9$ and $q=-12$ of the triple $(9,12,15)$ give $\|u\|=9\cdot15=135$, and with $t=10$ the operator norm is 1350. The adjoint is $T^*(y)=\langle y,v\rangle u$, and when domain and codomain coincide the trace is $\operatorname{tr}(T)=\langle v,u\rangle$ because $T$ has a single nonzero matrix entry in an orthonormal basis beginning with $u/\|u\|$ and $v/\|v\|$. The rank-one operator is compact and belongs to every Schatten class, with operator norm equal to its trace norm.

## Finite-rank approximation and density questions

On a Hilbert space every compact operator is the operator-norm limit of its finite-rank singular value truncations. **Proof sketch:** for compact $T$ with singular values $s_n\to0$, the truncation $T_N=\sum_{n=1}^N s_n\langle\cdot,e_n\rangle f_n$ has rank at most $N$, and $\|T-T_N\|=\sup_{n>N}s_n\to0$. On a general Banach space the analogous statement is the approximation property, which is not automatic: Enflo constructed Banach spaces without it, so not every compact operator on an arbitrary Banach space is a norm limit of finite-rank operators. In finite dimensions every linear operator has finite rank at most $\dim X$ and its rank is the usual matrix rank. Finite-rank operators are dense in the compact operators in the operator norm on every Hilbert space, and they are closed under adjoints and finite linear combinations.

## Counterexample

In $\mathbb{R}^2$ let $A(x,y)=(x,0)$ and $B(x,y)=(0,y)$ be the orthogonal projections onto the coordinate axes. Both have rank 1, but $AB(x,y)=A(0,y)=(0,0)$, so $AB$ has rank 0. This refutes the claim that $\operatorname{rank}(AB)=\min(\operatorname{rank}A,\operatorname{rank}B)$ always holds; the inequality can be strict when the image of $B$ lies in the kernel of $A$.

### Common mistake

Treating rank bounds as equalities, or assuming that every compact operator on an arbitrary Banach space is an operator-norm limit of finite-rank operators. The first confuses an upper bound with exact rank; the second requires the approximation property and holds automatically on Hilbert spaces but not on every Banach space.

## Related concepts

This lesson builds on Compact operators and linear algebra rank. It prepares Riesz-Schauder theory, Hilbert-Schmidt operators and the singular value decomposition of compact operators.
