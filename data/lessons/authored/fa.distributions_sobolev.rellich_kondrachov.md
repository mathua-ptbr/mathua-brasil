# Rellich-Kondrachov theorem

The Rellich-Kondrachov theorem upgrades the continuous Sobolev embedding to a compact embedding for subcritical Lebesgue exponents on bounded domains. Compactness fails at the critical exponent and requires boundedness of the domain or decay at infinity.

## Compact embedding for subcritical exponents

Let $\Omega\subseteq\mathbb{R}^n$ be a bounded Lipschitz domain and let $1\le p<n$.

## Theorem

Then $W^{1,p}(\Omega)$ embeds compactly into $L^q(\Omega)$ for every $q<p^*=np/(n-p)$. That is, the embedding operator is continuous and maps bounded sets in $W^{1,p}$ to relatively compact sets in $L^q$. The theorem also gives compact embedding into $C^{0,\alpha}(\overline\Omega)$ for $\alpha<1-n/p$ when $p>n$, and more generally $W^{k,p}$ into $L^q$ for $q<np/(n-kp)$ when $kp<n$.

### Proof sketch

**Proof sketch:** extend functions to a slightly larger Lipschitz domain, approximate by mollifications, and show the mollified functions are uniformly bounded and equicontinuous in $C(\overline\Omega)$ by Sobolev embedding and translation estimates. Arzela-Ascoli gives a uniformly convergent subsequence; interpolation between $L^1$ and $L^{p^*}$ controls the difference between the mollified functions and the original ones.

## Worked example

With $n=8$ and $p=3$ we have $p^*=24/5=4.8$, so the largest integer $q$ strictly below $p^*$ is 4.

## Critical exponent and loss of compactness

At the critical exponent $q=p^*$ the embedding $W^{1,p}(\Omega)\to L^{p^*}(\Omega)$ is continuous but not compact. A concentrating sequence of bump functions supported in balls of radius $\varepsilon_k\to0$ centered at distinct points of $\Omega$ can be normalized to have bounded $W^{1,p}$ norm while the $L^{p^*}$ mass concentrates near the centers with no strongly convergent subsequence in $L^{p^*}$. This is the analytic reason critical nonlinearities in elliptic equations require concentration-compactness arguments. For $n=8$ and $p=3$ the critical exponent is $p^*=24/5=4.80$. The failure of compactness at the endpoint is not a defect of the proof but a genuine phenomenon: translations of a fixed bump to different locations or dilations of it produce weakly null sequences with no strong limit in $L^{p^*}$.

## Admissible exponent counts and nonembedding above critical

For an integer upper bound $Q$, the number of integer exponents $q$ with $1\le q\le Q$ and $q<p^*$ is $\min(Q,\lceil p^*\rceil-1)$, because the largest admissible integer is $\lceil p^*\rceil-1$. With $n=3$ and $p=2$ we get $p^*=6$ and largest admissible integer 5; if $Q=10$ there are 5 admissible exponents 1,2,3,4,5, and if $Q=4$ there are 4. For $q>p^*$ the embedding can fail even continuously on a bounded domain: in a ball, the singular function $u(x)=|x|^{-\alpha}$ lies in $W^{1,p}$ when $\alpha<n/p-1$ and lies in $L^q$ when $\alpha<n/q$; choosing $\alpha$ between $n/q$ and $n/p-1$ is possible exactly when $q>p^*$. On unbounded domains even the subcritical embedding need not be compact, since translates of a fixed compactly supported bump escape to infinity without a strongly convergent subsequence.

## Counterexample

Let $\Omega$ be the unit ball in $\mathbb{R}^n$ with $1\le p<n$ and let $\varphi$ be a nonzero smooth bump supported in the unit ball. For $\varepsilon_k>0$ choose disjoint balls $B_k\subset\Omega$ of radius $\varepsilon_k$ and define $u_k(x)=\varepsilon_k^{-(n-p)/p}\varphi((x-x_k)/\varepsilon_k)$ on $B_k$ and zero elsewhere. A change of variables shows that $\|u_k\|_{W^{1,p}}$ is bounded independently of $k$ and that $\|u_k\|_{L^{p^*}}$ is a positive constant independent of $k$. The supports of $u_k$ and $u_j$ are disjoint for $k\ne j$, so $\|u_k-u_j\|_{L^{p^*}}$ is bounded below by a positive constant. Hence $(u_k)$ has no convergent subsequence in $L^{p^*}$, proving that the embedding at $q=p^*$ is not compact.

### Common mistake

Including the critical exponent $q=p^*$ as compact, or forgetting the boundedness of the domain hypothesis. On $\mathbb{R}^n$ translating a fixed bump to infinity gives a bounded sequence in $W^{1,p}$ with no convergent subsequence in any $L^q$; the theorem needs a bounded domain or an extension/decay hypothesis for compactness.

## Related concepts

This lesson builds on Sobolev embedding theorem and compactness in metric spaces. It prepares elliptic partial differential equations, spectral theory of Laplacians and variational existence proofs.
