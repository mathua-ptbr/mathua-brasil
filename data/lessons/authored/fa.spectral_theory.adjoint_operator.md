# Adjoint operators

The adjoint $T^*$ of a bounded operator on a Hilbert space is characterized by the inner product identity $\langle Tx,y\rangle=\langle x,T^*y\rangle$. It has the same norm as $T$, its kernel is the orthogonal complement of the range of $T$ and double adjunction returns $T$.

## Adjoint operators and the inner product identity

Let $H$ and $K$ be complex Hilbert spaces and let $T:H\to K$ be bounded.

## Theorem

For every $y\in K$ the map $x\mapsto\langle Tx,y\rangle$ is a bounded linear functional on $H$, so by the Riesz representation theorem there is a unique $T^*y\in H$ with $\langle Tx,y\rangle=\langle x,T^*y\rangle$ for all $x\in H$. The map $T^*:K\to H$ is linear and bounded.

### Proof sketch

**Proof of boundedness:** taking $x=T^*y/\|T^*y\|$ gives $\|T^*y\|^2=\langle T(T^*y),y\rangle\le\|T\|\|T^*y\|\|y\|$, so $\|T^*y\|\le\|T\|\|y\|$. The defining identity quantifies over all $x\in H$ and $y\in K$.

## Worked example

For the $2\times2$ matrix $A$ with entries $a,b,c,d$ and vectors $x=(u,v)$, $y=(r,s)$, the left side is $(au+bv)r+(cu+dv)s$. With $a=1$, $b=2$, $c=3$, $d=4$, $u=5$, $v=-1$, $r=2$, $s=6$ we get $Ax=(3,11)$ and $\langle Ax,y\rangle=3\cdot2+11\cdot6=72$, which equals $\langle x,A^*y\rangle$.

## Kernels, ranges and annihilators

For a bounded operator $T:H\to K$ the adjoint satisfies $\ker T^*=(\operatorname{ran}T)^\perp$ and $\overline{\operatorname{ran}T^*}=(\ker T)^\perp$. **Proof:** $y\in\ker T^*$ iff $T^*y=0$ iff $\langle x,T^*y\rangle=0$ for all $x$ iff $\langle Tx,y\rangle=0$ for all $x$ iff $y\perp\operatorname{ran}T$. The second identity follows by taking orthogonal complements, or by applying the first to $T^*$. If $T$ is a linear map from $\mathbb{C}^n$ to $\mathbb{C}^m$ of rank $r$, then $T^*$ maps $\mathbb{C}^m$ to $\mathbb{C}^n$ with the same rank $r$, so $\dim\ker T^*=m-r$. With $n=10$, $m=8$ and $r=1$ this gives $\dim\ker A^*=8-1=7$. Notice that the identity for the range uses the closure: without closed range, $\operatorname{ran}T$ need not equal $(\ker T^*)^\perp$.

## Norm, double adjoint and positivity

The adjoint satisfies $(T^*)^*=T$, $(S+T)^*=S^*+T^*$, $(\lambda T)^*=\overline{\lambda}T^*$ and $(TS)^*=S^*T^*$ whenever the compositions are defined. The operator norm satisfies $\|T^*\|=\|T\|$, and $\|T^*T\|=\|T\|^2$. **Proof sketch:** $\|T^*\|\le\|T\|$ was shown above; applying it to $T^*$ and using $T^{**}=T$ gives equality. For the product, $\|T^*T\|\le\|T^*\|\|T\|=\|T\|^2$, while $\|Tx\|^2=\langle Tx,Tx\rangle=\langle x,T^*Tx\rangle\le\|x\|\|T^*T\|\|x\|$ gives the reverse inequality after taking suprema over unit vectors. With $\|A\|=r=11$ the value of $\|A^*A\|$ is $11^2=121$. These identities require the Hilbert-space inner product; on a Banach space the dual operator lives on $X^*$ and has a different algebraic structure.

## Counterexample

Let $D=\operatorname{diag}(1/n)$ on $\ell^2$. Its range is dense but not closed, and its adjoint is $D^*=D$ with $\ker D^*=\{0\}$. The orthogonal complement of $\ker D^*$ is all of $\ell^2$, while $\operatorname{ran}D$ is a proper dense subspace. This refutes the claim $\operatorname{ran}T=(\ker T^*)^\perp$; the correct identity has the closure on the left, $\overline{\operatorname{ran}T^*}=(\ker T)^\perp$.

### Common mistake

Assuming that the range equality holds without taking closures, or using the transpose without complex conjugation on a complex Hilbert space. Also forgetting that boundedness of $T$ is needed for $T^*$ to be defined on all of $K$; an unbounded operator has an adjoint only on a possibly smaller domain.

## Related concepts

This lesson builds on bounded operators and the Riesz representation theorem. It prepares Self-adjoint operators, Normal operators, Symmetric operators and domain conditions and the spectral theorem.
