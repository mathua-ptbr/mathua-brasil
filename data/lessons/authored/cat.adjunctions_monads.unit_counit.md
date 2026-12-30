# Unit and counit of an adjunction

Every adjunction has a unit natural transformation from the identity to the composite right-left and a counit from the left-right composite to the identity. These transformations satisfy two triangle identities and allow one to define the adjunction without mentioning hom-sets. This lesson defines unit and counit, computes their targets for the product-exponential adjunction and explains how triangle identities work on discrete categories.

## Definition and notation

For an adjunction $F\dashv G$ with $F:\mathcal{C}\to\mathcal{D}$ and $G:\mathcal{D}\to\mathcal{C}$, the **unit** is a natural transformation $\eta:1_{\mathcal{C}}\Rightarrow G\circ F$ and the **counit** is a natural transformation $\varepsilon:F\circ G\Rightarrow 1_{\mathcal{D}}$. They satisfy the triangle identities $\varepsilon_{F(x)}\circ F(\eta_x)=1_{F(x)}$ and $G(\varepsilon_y)\circ\eta_{G(y)}=1_{G(y)}$ for all objects $x,y$.

## The unit natural transformation

For the adjunction $F(X)=A\times X$ and $G(Y)=Y^A$ on sets, $G(F(X))=(A\times X)^A$ is the set of functions from $A$ to $A\times X$. If $A$ has $a$ elements and $X$ has $x$ elements, then $A\times X$ has $ax$ elements and the target of the unit component has $(ax)^a$ elements. The component $\eta_X:X\to(A\times X)^A$ sends $x$ to the function $a\mapsto(a,x)$.

## The counit natural transformation

The counit component at $Y$ has source $F(G(Y))=A\times Y^A$ and target $Y$. If $A$ has $a$ elements and $Y$ has $y$ elements, then $Y^A$ has $y^a$ elements and the source of the counit has $a\cdot y^a$ elements. The component $\varepsilon_Y:A\times Y^A\to Y$ is evaluation, sending $(a,f)$ to $f(a)$.

## Triangle identities and discrete adjunctions

The triangle identities express that applying $F$ to the unit and then the counit recovers the identity on $F(x)$ and that the dual composite recovers the identity on $G(y)$. Between discrete categories on $n$ and $m$ objects, an adjunction is determined by a bijection on objects and its inverse. The unit and counit components are then all identities and the triangle identities hold automatically. Hence there are $n!$ adjoint functor pairs when $n=m$ and none otherwise.

## Theorem and proof sketch

**Proposition.** Given an adjunction via natural bijections $\varphi_{x,y}:\operatorname{Hom}(F(x),y)\to\operatorname{Hom}(x,G(y))$, defining $\eta_x=\varphi_{x,F(x)}(1_{F(x)})$ and $\varepsilon_y=\varphi_{G(y),y}^{-1}(1_{G(y)})$ yields natural transformations satisfying the triangle identities. Conversely unit and counit satisfying the triangle identities determine the adjunction bijection $f\mapsto G(f)\circ\eta_x$ with inverse $g\mapsto \varepsilon_y\circ F(g)$.

- Proof. Naturality of $\eta$ follows from naturality of $\varphi$ applied to the identity family on $F(x)$ and naturality of $\varepsilon$ follows from the inverse natural bijection. For the first triangle, $\varepsilon_{F(x)}\circ F(\eta_x)$ corresponds under $\varphi$ to $\varphi(\varepsilon_{F(x)}\circ F(\eta_x))=\varphi(\varepsilon_{F(x)})\circ\eta_x=1_{G(F(x))}\circ\eta_x=\eta_x$, which is the image of $1_{F(x)}$, so the composite is $1_{F(x)}$. The second triangle is dual. Conversely, given $\eta,\varepsilon$, the maps $f\mapsto G(f)\circ\eta_x$ and $g\mapsto\varepsilon_y\circ F(g)$ are inverse by the triangle identities and natural in $x,y$.

## Worked example

In $\mathbf{Set}$ with $|A|=2$, $|X|=3$ and $|Y|=4$, the target of the unit component has $(2\cdot3)^2=6^2=36$ elements. The source of the counit component has $2\cdot4^2=2\cdot16=32$ elements. Between discrete categories on 4 objects, there are $4!=24$ adjoint functor pairs, each with identity unit and counit.

## Counterexample and common mistake

The unit of an adjunction is not always an isomorphism. For the free-forgetful adjunction between sets and vector spaces over a field, the unit $X\to U(F(X))$ is the inclusion of a basis and is injective but not surjective when $X$ is nonempty, since the zero vector and linear combinations are not basis elements. Only when the adjunction is an equivalence are both unit and counit natural isomorphisms.

### Common mistake

A common mistake is to confuse the direction of the unit and counit. The unit goes from the identity on $\mathcal{C}$ to $G\circ F$, while the counit goes from $F\circ G$ to the identity on $\mathcal{D}$. Writing $\eta:F\circ G\Rightarrow1$ reverses the adjunction and generally describes an adjunction in the opposite direction.

## Related concepts

This lesson builds on adjoint functors and natural transformations. It leads to monads, the hom-set definition of adjunction, triangle diagrams and adjoint equivalences.
