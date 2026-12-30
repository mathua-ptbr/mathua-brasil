# Lie derivative and flows

The Lie derivative measures change along the flow of a vector field. It is the directional derivative on functions, the Lie bracket on vector fields and is governed by Cartan's formula on forms.

## Definition

Let $X$ be a smooth vector field on a manifold $M$. Its flow is the local one-parameter family of diffeomorphisms $\varphi_t$ satisfying $\dot\varphi_t(p)=X(\varphi_t(p))$ and $\varphi_0(p)=p$. The Lie derivative of a function is $\mathcal L_Xf=X(f)$. For vector fields $Y$,
$$[X,Y](f)=X(Y(f))-Y(X(f)).$$
For a $k$-form $\omega$,
$$(\mathcal L_X\omega)(X_1,\dots,X_k)=X(\omega(X_1,\dots,X_k))-\sum_{i=1}^k\omega(X_1,\dots,[X,X_i],\dots,X_k).$$
A vector field is complete if its flow exists for all $t\in\mathbb R$.

## Theorem and proof

**Theorem.** Cartan's magic formula states
$$\mathcal L_X\omega=i_X\,d\omega+d(i_X\omega)$$
for every differential form $\omega$. The Lie derivative commutes with $d$ and satisfies $[\mathcal L_X,\mathcal L_Y]=\mathcal L_{[X,Y]}$. On a compact manifold every smooth vector field is complete; on a noncompact manifold compact support ensures completeness.

**Proof sketch.** Local existence and uniqueness of flows follow from the Picard-Lindelöf theorem in a coordinate chart, with smooth dependence on the initial point. Naturality under diffeomorphisms identifies the flow derivative of a vector field with the commutator. In coordinates Cartan's formula follows from the Leibniz rule for contractions and partial derivatives; both sides are natural, so the identity is global. On compact $M$ finitely many local flow intervals cover a neighborhood of $\{0\}\times M$, allowing extension to arbitrary time.

## Worked example

On $\mathbb R^2$ let $X=x\partial_y-y\partial_x$ and $f(x,y)=x^2+y^2$. Then
$$\mathcal L_Xf=X(f)=x(2y)-y(2x)=0,$$
so $f$ is constant along rotations. For a bracket example take $X=\partial_x$ and $Y=x\partial_y$. Then $[X,Y]f=f_{yx}+f_y+x f_{xy}-f_{xy}-x f_{xy}=f_y$, so $[X,Y]=\partial_y$.

## Counterexample

On $\mathbb R$ the vector field $X(x)=x^2\partial_x$ has flow $x(t)=x_0/(1-tx_0)$ starting from $x_0$. For $x_0>0$ the solution blows up at $t=1/x_0$, so $X$ is not complete. Compactness or compact support is a genuine hypothesis.

## Common misconceptions

Do not differentiate vector components and call the result a Lie derivative; that ignores frame variation and is not coordinate-invariant. Also, flows of noncomplete fields are only local. In Cartan's formula the contraction $i_X$ lowers degree by one and the two terms have different degrees until the exterior derivative is applied.

## Related concepts

Builds on tangent maps and flows. It is used in the Frobenius theorem, curvature and Cartan's structure equations on bundles.
