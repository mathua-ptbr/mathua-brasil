# Inverse Z-transform via partial fractions and residues

The inverse Z-transform recovers a sequence from its rational transform and region of convergence. Partial fractions decompose the rational function into first-order and repeated-pole terms whose causal inverses are known geometric sequences. Equivalently, residues of $X(z)z^{n-1}$ enumerate the coefficients inside a contour chosen in the region of convergence.

## Definition

For a rational $X(z)$ with region of convergence chosen as an annulus, the inverse Z-transform is $x[n]=\frac{1}{2\pi j}\oint_C X(z)z^{n-1}\,dz$ where $C$ is a counterclockwise closed contour inside the region of convergence. The integral equals the sum of residues of $X(z)z^{n-1}$ at poles inside $C$ for the relevant $n$. For a causal region $|z|>R$, all finite poles lie inside $C$ and terms $z/(z-p)$ invert to $p^nu[n]$. A repeated pole $(z-r)^2$ in the denominator produces a polynomial factor in $n$ in the inverse sequence.

## Two simple causal poles

For $X(z)=\frac{Az}{(z-p)(z-q)}$ with distinct real $p,q$ and region $|z|>\max(|p|,|q|)$, partial fractions give $X(z)=\frac{A}{q-p}\left(\frac{z}{z-q}-\frac{z}{z-p}\right)$ after ordering $q>p$. Therefore $x[n]=\frac{A}{q-p}(q^n-p^n)$ for $n\ge0$. The factor $q-p$ in the denominator is essential; omitting it inflates the sequence by the separation between the poles.

## Repeated poles and the n factor

For $X(z)=\frac{Az}{(z-r)^2}$ with region $|z|>|r|$, rewriting as $Az^{-1}/(1-rz^{-1})^2$ and expanding the squared geometric series gives $x[n]=Anr^{n-1}$ for $n\ge1$, with $x[0]=0$. The repeated pole introduces the linear factor $n$. The scaling $r^{n-1}$ rather than $r^n$ follows from the single factor of $z$ in the numerator.

## Residue coefficients and partial fractions

For $X(z)=\frac{A}{(z-p)(z-q)}$ with $p\neq q$ and causal region outside both poles, the coefficient of $z^{-n}$ for $n\ge1$ is the residue sum $x[n]=\frac{A}{p-q}(p^{n-1}-q^{n-1})$. The first nonzero sample is at $n=2$ because the numerator has no factor of $z$; the transform decays as $A/z^2$ at infinity. The same residue sum can be obtained by expanding each simple-pole partial fraction into its causal power series.

## Derivation

Write a causal partial fraction as $\frac{z}{z-p}$, expand on $|z|>|p|$ as $\frac{1}{1-pz^{-1}}=\sum_{n=0}^{\infty}p^nz^{-n}$ and read the coefficient of $z^{-n}$. For the two-pole product, clear denominators and solve for the coefficients of $z/(z-p)$ and $z/(z-q)$; the difference $q-p$ appears in the common denominator. For the repeated pole, differentiate or use the binomial series $(1-x)^{-2}=\sum_{n=1}^{\infty}nx^{n-1}$ with $x=rz^{-1}$ after factoring out $z^{-1}$. The residue integral is evaluated by closing the contour in the announced region of convergence and collecting enclosed poles.

## Worked example

For $X(z)=\frac{2z}{(z-1)(z-3)}$ with region $|z|>3$, the coefficients give $x[2]=\frac{2}{3-1}(3^2-1^2)=\frac{2}{2}(9-1)=8$. For $X(z)=\frac{8z}{(z-0.5)^2}$ with region $|z|>0.5$, the formula gives $x[3]=8\times3\times(0.5)^2=6.00$. For $X(z)=\frac{6}{(z-1)(z-2)}$ with region $|z|>2$, at $n=3$ the residue formula gives $x[3]=\frac{6}{1-2}(1^2-2^2)=18$.

## Counterexample

The rational expression $X(z)=z/(z-0.5)$ has two valid inverse sequences depending on its region of convergence. On $|z|>0.5$ it is the causal sequence $(0.5)^nu[n]$. On $|z|<0.5$ it is the left-sided sequence $-(0.5)^nu[-n-1]$. Choosing the wrong region produces a sequence that does not even have the same transform support, showing that partial fraction algebra alone cannot select the inverse.

### Common mistake

Frequent mistakes are forgetting the $z$ factor when comparing numerator forms, omitting the pole-separation denominator in two-pole partial fractions and treating a repeated pole as two independent simple poles. Also check the starting index: the same rational expression with or without a factor $z$ in the numerator shifts the first nonzero coefficient by one sample.

## Related concepts

This lesson builds on Z-transform and discrete regions of convergence and Residues and contour integration. It prepares Linear constant-coefficient difference equations and Linear-phase FIR digital filters.
