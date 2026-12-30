# Sobolev embedding theorem

Sobolev embedding theorems compare Sobolev regularity with integrability and continuity. For $p<n$ a Sobolev space embeds into a Lebesgue space with Sobolev conjugate exponent, while for $p>n$ it embeds into Holder continuous functions.

## Lebesgue-Sobolev embedding and the conjugate exponent

Let $1\le p<n$ and let $k$ be a positive integer with $kp<n$.

## Theorem

The Sobolev embedding theorem states that $W^{k,p}(\mathbb{R}^n)$ embeds continuously into $L^{p^*}(\mathbb{R}^n)$, where $1/p^*=1/p-k/n$, that is $p^*=np/(n-kp)$. There is a constant $C=C(n,k,p)$ such that $\|u\|_{p^*}\le C\|u\|_{W^{k,p}}$ for every $u\in W^{k,p}$. The same statement holds on a bounded domain with the extension property, such as a bounded Lipschitz domain.

### Proof sketch

**Proof sketch:** for $k=1$ the Gagliardo-Nirenberg-Sobolev inequality bounds $\|u\|_{p^*}$ by $\|\nabla u\|_p$ for compactly supported smooth $u$; the estimate follows by representing $u$ as an integral of its derivatives along coordinate directions and applying Holder and Minkowski repeatedly. Iterating the $k=1$ estimate gives the order-$k$ version.

## Worked example

For $n=9$, $k=1$ and $p=3$ the exponent is $p^*=9\cdot3/(9-1\cdot3)=27/6=4.50$.

## Morrey embedding for supercritical p

When $p>n$ and $k=1$ the Sobolev space $W^{1,p}(\mathbb{R}^n)$ embeds into the space of Holder continuous functions $C^{0,\alpha}$ with exponent $\alpha=1-n/p$, in the sense that every $u\in W^{1,p}$ has a continuous representative satisfying $|u(x)-u(y)|\le C|x-y|^{\alpha}\|\nabla u\|_p$ for all $x,y$. More generally $W^{k,p}$ embeds into $C^{m,\alpha}$ when $m<k-n/p$ and $\alpha\le k-n/p-m$ with the endpoint convention. **Proof sketch:** the Morrey inequality bounds the oscillation of $u$ on balls by $\|\nabla u\|_p$ times a power of the radius; averaging over balls centered at $x$ and $y$ gives the Holder estimate. With $n=9$ and $p=13$ we get $\alpha=1-9/13=4/13=0.3076\ldots$, which rounds to 0.31. The condition $p>n$ is sharp: for $p\le n$ a Sobolev function need not be continuous or bounded.

## Critical exponent and borderline integrability

The value $p^*=np/(n-p)$ (or $np/(n-kp)$ for order $k$) is called the Sobolev conjugate. It is the exponent forced by scaling invariance: the rescaling $u_\varepsilon(x)=\varepsilon^{-(n-p)/p}\varphi(x/\varepsilon)$ keeps the $L^{p^*}$ norm and the $L^p$ norm of the gradient invariant. For $q<p^*$ bounded domains embed by Holder from $L^{p^*}$; for $q>p^*$ singularities such as $|x|^{-\alpha}$ in a ball belong to $W^{1,p}$ but not to $L^q$ when $q>p^*$. The critical threshold for the order-$k$ formula is $p=n/k$, where $kp=n$ and the conjugate formula has denominator zero; this endpoint requires Orlicz or BMO refinements rather than a single Lebesgue exponent. For $n=15$ and $k=3$ the critical threshold is $p=n/k=15/3=5$.

## Counterexample

Let $B$ be the unit ball in $\mathbb{R}^3$ and consider $u(x)=|x|^{-1/4}$ on $B$. Since $|\nabla u(x)|=(1/4)|x|^{-5/4}$, near 0 we have $|u|^2=|x|^{-1/2}$ and $|\nabla u|^2=(1/16)|x|^{-5/2}$. In polar coordinates the volume element is $r^2\,dr\,d\sigma$, so $\int_0^1 r^{2-1/2}\,dr$ converges while $\int_0^1 r^{2-5/2}\,dr=\int_0^1r^{-1/2}\,dr$ also converges. Hence $u\in H^1(B)=W^{1,2}(B)$ but $u$ is unbounded near 0 and has no continuous representative. This shows that Sobolev regularity does not imply continuity when $p\le n$.

### Common mistake

Applying the Morrey continuity embedding when $p\le n$, or claiming that $W^{1,p}$ functions are always continuous or bounded. Continuity requires the supercritical condition $p>n$ (with a corresponding condition $k-n/p>0$ for higher order), and even then one gets a Holder continuous representative rather than classical differentiability beyond the Sobolev order.

## Related concepts

This lesson builds on Sobolev spaces on domains and Holder inequalities. It prepares Rellich-Kondrachov theorem, elliptic regularity and the calculus of variations.
