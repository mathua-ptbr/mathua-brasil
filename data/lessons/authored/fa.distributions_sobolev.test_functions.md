# Test functions

Test functions are smooth functions with compact support. They are the probes against which distributions are defined, they shrink under mollification and they are dense in Sobolev and Lebesgue spaces on suitable domains.

## Compactly supported smooth functions and supports

Let $\Omega\subseteq\mathbb{R}^n$ be an open set. The space $C_c^\infty(\Omega)$ consists of functions $\varphi:\Omega\to\mathbb{C}$ that are infinitely differentiable and whose support $\operatorname{supp}\varphi=\overline{\{x:\varphi(x)\ne0\}}$ is a compact subset of $\Omega$. The support is the closure of the nonzero set, not the nonzero set itself. Standard bump functions exist: for $|x|<1$ put $\varphi(x)=\exp(-1/(1-|x|^2))$ and $\varphi(x)=0$ for $|x|\ge1$; then $\varphi\in C_c^\infty(\mathbb{R}^n)$ with support the closed unit ball. The space $C_c^\infty(\Omega)$ is not empty for any nonempty open $\Omega$, because one may rescale and translate a bump function into a small ball inside $\Omega$. A function supported in a compact interval $[a,b]\subset\mathbb{R}$ has support length $b-a$; with $a=6$ and $b=23$ the length is 17. Products, derivatives and linear combinations of test functions remain in $C_c^\infty(\Omega)$, and the support of a derivative is contained in the support of the original function.

## Mollifiers and scaling

Let $\eta\in C_c^\infty(\mathbb{R}^n)$ be nonnegative with $\int\eta=1$ and support in the unit ball. For $\varepsilon>0$ define $\eta_\varepsilon(x)=\varepsilon^{-n}\eta(x/\varepsilon)$.

## Theorem

Then $\eta_\varepsilon\in C_c^\infty(\mathbb{R}^n)$, $\int\eta_\varepsilon=1$ and $\operatorname{supp}\eta_\varepsilon\subseteq\{x:|x|\le\varepsilon\}$.

### Proof sketch

The factor $\varepsilon^{-n}$ compensates the change of variables so that the integral remains 1, while the pointwise height scales by $\varepsilon^{-n}$: if the unscaled peak is $A=1000$ and $\varepsilon=5$ in $\mathbb{R}^3$, the new peak is $1000/5^3=8$.

## Worked example

For a rectangular support box $[-a,a]\times[-b,b]$ rescaled by $\varepsilon$, the area is $(2\varepsilon a)(2\varepsilon b)=4ab\varepsilon^2$; with $a=5$, $b=1$ and $\varepsilon=6$ this is $4\cdot5\cdot1\cdot36=720$. For every multi-index $\alpha$ the derivative scales as $\partial^\alpha\eta_\varepsilon(x)=\varepsilon^{-n-|\alpha|}(\partial^\alpha\eta)(x/\varepsilon)$. For $f\in C(\mathbb{R}^n)$ the convolution $f*\eta_\varepsilon$ converges uniformly to $f$ on compact sets, and for $f\in C^\infty$ the same holds for all derivatives on compact sets.

## Localization and density properties

Test functions can localize integrations and integrate by parts without boundary terms. If $\varphi\in C_c^\infty(\Omega)$, then the boundary term in the divergence theorem vanishes because $\varphi$ and all its derivatives are zero near $\partial\Omega$. Using scalings and sums of bump functions one constructs partitions of unity subordinate to locally finite open covers of a compact set. On $\mathbb{R}^n$ the space $C_c^\infty(\mathbb{R}^n)$ is dense in $L^p(\mathbb{R}^n)$ for $1\le p<\infty$ and in the Sobolev spaces $W^{k,p}(\mathbb{R}^n)$; on a smooth bounded domain one needs extension or boundary-regularity hypotheses for density in $W^{k,p}(\Omega)$. The proof on $\mathbb{R}^n$ truncates $f$ with a cutoff supported in a large ball and convolves with $\eta_\varepsilon$, using approximation by simple functions for $L^p$ and derivative control for Sobolev regularity. This density is why weak derivatives can be tested against smooth compactly supported functions.

## Counterexample

The characteristic function $\chi_{[0,1]}$ on $\mathbb{R}$ is compactly supported and lies in $L^\infty(\mathbb{R})$, but it is not a test function: it has jump discontinuities at 0 and 1 and is not even continuous, let alone infinitely differentiable. In the other direction, a compactly supported real-analytic function on $\mathbb{R}$ is identically zero by the identity theorem, so the smooth compactly supported bump functions of $C_c^\infty$ cannot be replaced by analytic functions. Smoothness without analyticity is exactly what permits nontrivial compact support.

### Common mistake

Confusing the nonzero set $\{x:\varphi(x)\ne0\}$ with the support, which is its closure, or assuming that every compactly supported integrable function is a test function. The definition requires all partial derivatives of every order to exist and be continuous, so step functions and delta-like spikes are excluded.

## Related concepts

This lesson builds on smooth functions, compactness and Lebesgue integration. It prepares Distributions, Distributional derivatives and Sobolev spaces on domains.
