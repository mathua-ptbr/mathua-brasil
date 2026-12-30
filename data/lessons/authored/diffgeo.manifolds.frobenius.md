# Frobenius theorem and distributions

The Frobenius theorem characterizes when a smooth subbundle of the tangent bundle integrates to a foliation. The test is closure of brackets, or equivalently a Pfaffian exterior derivative condition.

## Definition

A rank-$k$ distribution $D$ on a smooth $n$-manifold $M$ is a smooth rank-$k$ subbundle of $TM$. A local frame $X_1,\dots,X_k$ spans $D$. The distribution is involutive if $[X_i,X_j]\in\Gamma(D)$ for all $i,j$ for every local frame. An integral manifold $L$ satisfies $T_pL=D_p$ for all $p\in L$. If $D$ is the common kernel of independent 1-forms $\omega^1,\dots,\omega^{n-k}$, the Pfaffian condition is
$$d\omega^a\wedge\omega^1\wedge\cdots\wedge\omega^{n-k}=0.$$

## Theorem and proof

**Theorem.** Frobenius theorem: a smooth constant-rank distribution $D$ is integrable if and only if it is involutive. In local coordinates adapted to $D$,
$$D=\operatorname{span}\{\partial_{x^1},\dots,\partial_{x^k}\},$$
and the integral manifolds are the slices $x^{k+1}=\text{const},\dots,x^n=\text{const}$. The Pfaffian condition is equivalent to involutivity.

**Proof sketch.** If $X,Y$ are tangent to an integral manifold $L$, their commutator is tangent to $L$ in local coordinates on $L$, so integrability implies involutivity. Conversely, choose a local frame $X_1,\dots,X_k$ of an involutive $D$. Use the flows of the frame fields to construct adapted coordinates: set $x^1=t$ along the flow of $X_1$ and complete to coordinates $x^2,\dots,x^n$. Involution ensures the coordinate vector fields commute on $D$ and span the slices $x^{k+1},\dots,x^n$ constants. In the Pfaffian formulation, apply the Cartan lemma to $d\omega^a\wedge\omega^1\wedge\cdots\wedge\omega^{n-k}=0$ to find local functions $y^a$ with $\omega^a=\sum_b A^a_b\,dy^b$; their level sets are the integral leaves.

## Worked example

On $\mathbb R^3$ the horizontal planes $D=\operatorname{span}\{\partial_x,\partial_y\}$ are involutive because $[\partial_x,\partial_y]=0$, and integrate to the slices $z=\text{const}$. By contrast let $X=\partial_x$ and $Y=\partial_y+x\partial_z$. Then
$$[X,Y]f=\partial_x(f_y+xf_z)-\partial_y f_x-x\partial_zf_x=f_z,$$
so $[X,Y]=\partial_z\notin D$. If a vector field $aX+bY$ equaled $\partial_z$, the $\partial_y$ component would force $b=0$ and then the $\partial_x$ component would force $a=0$, impossible. Thus $D$ is not involutive and has no integral surfaces.

## Counterexample

Take $D=\ker(dz-y\,dx)$ on $\mathbb R^3$. Here $\omega=dz-y\,dx$ and $d\omega=dx\wedge dy$, so
$$d\omega\wedge\omega=dx\wedge dy\wedge dz\ne0.$$
A local frame is $\partial_y$ and $\partial_x+y\partial_z$; their bracket is $\partial_z$, and $\omega(\partial_z)=1$, so the bracket leaves $D$. This contact distribution is not integrable.

## Common misconceptions

A smooth nonzero 1-form does not always define surfaces; the Pfaffian condition involves $d\omega$. Also, checking brackets for one frame pair is insufficient: every pair of sections of $D$ must close up.

## Related concepts

Builds on the Lie derivative and closed and exact forms, with transversality as a related prerequisite. It is the geometric basis of involutivity in Lie theory.
