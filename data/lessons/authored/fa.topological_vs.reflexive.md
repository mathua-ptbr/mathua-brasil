# Reflexive Banach spaces

A Banach space $X$ is reflexive when its canonical embedding into the bidual $X^{**}$ is onto. Reflexivity gives weak compactness of the closed unit ball, existence of weak limits for bounded sequences and a symmetric dual pairing, and it fails for $\ell^1$, $\ell^\infty$ and $c_0$.

## Canonical embedding and reflexivity

For a normed space $X$ define $J:X\to X^{**}$ by $J(x)(f)=f(x)$ for $x\in X$ and $f\in X^*$. For every $x\in X$ and $f\in X^*$ one has $|J(x)(f)|=|f(x)|\le\|x\|\|f\|$, so $\|Jx\|\le\|x\|$. Hahn-Banach gives $f\in X^*$ with $\|f\|=1$ and $f(x)=\|x\|$ for $x\ne0$, so $\|Jx\|=\|x\|$. Thus $J$ is a linear isometry. The space $X$ is **reflexive** when $J$ is surjective. A reflexive normed space is automatically a Banach space because it is isometric to the complete space $X^{**}$. In finite dimension $\dim X^{**}=\dim X^{**}$ and $\dim X^{**}=\dim X=n$, and the isometry is an isomorphism, so every finite-dimensional normed space is reflexive.

## Theorem

A Hilbert space $H$ is reflexive: $H^*$ is identified with $H$, and taking duals twice returns $H$ under the canonical map.

## Dual norms and Riesz representation

### Proof sketch

The Riesz representation theorem identifies $H^*$ with $H$ via $f_y(x)=\langle x,y\rangle$ and shows $\|f_y\|=\|y\|$. Taking duals twice returns $H$ under the canonical map.

## Worked example

For $y=(-64,-120)$ written as $8(-8,-15)$ the norm is $8\sqrt{64+225}=8\cdot17=136$.

For the space $\mathbb{R}^2$ with the $\ell^1$ norm, the dual norm of $f(x,y)=ax+by$ is the $\ell^\infty$ norm $\max(|a|,|b|)$ because the extreme points of the $\ell^1$ unit ball are $(\pm1,0)$ and $(0,\pm1)$. With $a=10$ and $b=-4$ the dual norm is 10. More generally $\ell^p$ is reflexive for $1<p<\infty$ because its dual is $\ell^q$ with $q=p/(p-1)$, whose dual is again $\ell^p$ under the canonical pairing.

## Reflexivity, weak compactness and finite-dimensional checks

The theorem of James characterizes reflexivity by compactness: $X$ is reflexive iff its closed unit ball is weakly compact. Combined with Eberlein-Smulian this gives another equivalent condition for Banach spaces: every bounded sequence has a weakly convergent subsequence. This is why reflexive spaces are the natural setting for direct methods in the calculus of variations: a bounded minimizing sequence has a weakly convergent subsequence, and lower semicontinuity passes the limit to a minimizer. The weak topology and weak-star topology on $X^*$ coincide when $X$ is reflexive, since $X^{**}=J(X)$. These equivalences require completeness of $X$ when stated for Banach spaces; for a general normed space one must distinguish weak compactness of the ball from reflexivity in the sense of surjectivity of $J$.

## Counterexample

The space $\ell^1$ is not reflexive. Its dual is $\ell^\infty$ and $(\ell^1)^{**}=(\ell^\infty)^*$ properly contains the canonical image of $\ell^1$, for instance a finitely additive Banach limit on $\ell^\infty$ vanishes on $c_0$ and is not given by evaluation against any element of $\ell^1$. Likewise the closed unit ball of $c_0$ is not weakly compact, even though it is norm closed and bounded.

### Common mistake

Thinking that the canonical embedding $J$ is surjective for every Banach space, or that $\|Jx\|=\|x\|$ is a consequence of reflexivity. The isometry holds in every normed space by Hahn-Banach; only surjectivity is the extra reflexivity condition.

## Related concepts

This lesson builds on Banach-Alaoglu and weak convergence in metric spaces. It prepares weak compactness methods, spectral theory and the duality theory of locally convex spaces.
