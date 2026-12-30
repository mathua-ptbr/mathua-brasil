# Hom-set definition of adjunction

The hom-set definition packages an adjunction as a natural bijection between two set-valued functors in two variables. It is the most symmetric and computable formulation and it makes naturality in both arguments explicit. This lesson states the hom-set definition, counts hom-sets in sets and finite categories and relates natural transformations between representables to the adjunction bijections.

## Definition and notation

Functors $F:\mathcal{C}\to\mathcal{D}$ and $G:\mathcal{D}\to\mathcal{C}$ are adjoint, written $F\dashv G$, if there is a bijection $$\varphi_{x,y}:\operatorname{Hom}_{\mathcal{D}}(F(x),y)\xrightarrow{\sim}\operatorname{Hom}_{\mathcal{C}}(x,G(y))$$ for all objects $x\in\mathcal{C}$ and $y\in\mathcal{D}$, natural in $x$ and $y$. Naturality in $y$ says that for every $k:y\to y'$ and $f:F(x)\to y$, one has $\varphi_{x,y'}(k\circ f)=G(k)\circ\varphi_{x,y}(f)$. Naturality in $x$ says that for every $h:x'\to x$ and $f:F(x)\to y$, one has $\varphi_{x',y}(f\circ F(h))=\varphi_{x,y}(f)\circ h$.

## Hom-set bijections for adjunctions

The bijection identifies two hom-sets of the same cardinality. In the category of finite sets, $\operatorname{Hom}(X,Y)$ has cardinality $|Y|^{|X|}$ because a function chooses an image for each domain element. If $X$ has $n$ elements and $Y$ has $m$ elements, the hom-set has $m^n$ morphisms. An adjunction imposes that the corresponding hom-set on the other side has the same count.

## Naturality in both variables

Naturality in the second variable says that precomposition or postcomposition with a morphism $k$ in the target corresponds under $\varphi$ to applying $G(k)$. Naturality in the first variable says that precomposition with $F(h)$ corresponds to precomposition with $h$. In the product-exponential adjunction, this naturality is the standard currying identity: currying commutes with precomposition and postcomposition of functions.

## Hom-sets in finite categories

A finite category with $n$ objects and exactly $k$ morphisms in each hom-set between distinct objects has $n(n-1)$ ordered pairs of distinct objects. Between distinct objects there are therefore $n(n-1)k$ morphisms in total and the diagonal hom-sets contain the $n$ identity morphisms. Thus the total number of morphisms is $n+n(n-1)k$.

## Theorem and proof sketch

**Theorem.** The hom-set definition of adjunction is equivalent to the unit-counit definition and to the existence of natural isomorphisms $\operatorname{Hom}_{\mathcal{D}}(F(-),y)\cong\operatorname{Hom}_{\mathcal{C}}(-,G(y))$ for each $y$.

- Proof. Given the natural bijection $\varphi$, define $\eta_x=\varphi_{x,F(x)}(1_{F(x)})$ and $\varepsilon_y=\varphi_{G(y),y}^{-1}(1_{G(y)})$. Naturality in both variables shows $\eta$ and $\varepsilon$ are natural transformations and the same calculation as in the unit-counit theorem verifies the triangle identities. Conversely, given $\eta$ and $\varepsilon$ satisfying the triangles, define $\varphi_{x,y}(f)=G(f)\circ\eta_x$ and its inverse by $\psi_{x,y}(g)=\varepsilon_y\circ F(g)$; naturality follows from naturality of $\eta$ and $\varepsilon$ and the inverse identities from the triangle identities.

## Worked example

In $\mathbf{Set}$ with $X$ a 4-element set and $Y$ a 3-element set, $\operatorname{Hom}(X,Y)$ has $3^4=81$ morphisms. For the product-exponential adjunction with $|A|=2$, $|X|=3$ and $|Y|=4$, $\operatorname{Hom}(A\times X,Y)$ has $4^{2\cdot3}=4^6=4096$ morphisms, matching $\operatorname{Hom}(X,Y^A)$ which has $(4^2)^3=16^3=4096$ morphisms. A finite category with 5 objects and 2 morphisms in each hom-set between distinct objects has $5\cdot4\cdot2=40$ nonidentity morphisms between distinct objects.

## Counterexample and common mistake

The hom-set bijection cannot be an arbitrary family of bijections; it must be natural in both variables. For example, for any two finite sets of the same finite cardinality there are arbitrary bijections of hom-sets, but they may fail to assemble into a natural transformation. Without naturality one does not obtain an adjunction and cannot define unit and counit coherently.

### Common mistake

A common mistake is to reverse the order of composition in the naturality formula for the first variable. A morphism $h:x'\to x$ in the source gives $F(h):F(x')\to F(x)$, so $\operatorname{Hom}(F(x),y)$ is contravariant in $x$ by precomposition with $F(h)$. Likewise $\operatorname{Hom}(x,G(y))$ is contravariant in $x$ by precomposition with $h$. Keeping track of both variances prevents flipped composition in the naturality equation.

## Related concepts

This lesson builds on adjoint functors and hom functors. It leads to Yoneda-based existence of adjoints, monads, representability and the preservation of limits by right adjoints.
