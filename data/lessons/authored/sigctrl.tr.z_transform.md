# Z-transform and discrete regions of convergence

The Z-transform extends the DTFT to complex $z$ and turns constant-coefficient difference equations into rational algebraic expressions. Its region of convergence is an annulus or the exterior or interior of a circle determined by signal support. Evaluating a Z-transform at a point requires that point to lie inside the region of convergence.

## Definition

For a sequence $x[n]$, the bilateral Z-transform is $X(z)=\sum_{n=-\infty}^{\infty}x[n]z^{-n}$ for complex $z$ where the series converges absolutely. The region of convergence is an open annulus $r_1<|z|<r_2$ possibly extending to zero or infinity. The causal geometric sequence $x[n]=Ar^nu[n]$ with $|r|$ finite has $X(z)=Az/(z-r)=A/(1-rz^{-1})$ on $|z|>|r|$. A finite sequence is entire in $z^{-1}$ except possibly at $z=0$, and its region is the whole plane minus zero.

## Causal geometric sequences and ROC

For $|z|>|r|$, the Z-transform of $Ar^nu[n]$ is the geometric sum $A/(1-rz^{-1})=Az/(z-r)$. Evaluating at a real $z_0$ with $|z_0|>|r|$ gives $Az_0/(z_0-r)$. The pole at $z=r$ sits inside the region boundary; values with $|z|\le|r|$ make the series diverge unless $r=0$.

## Finite sequences at a point

A finite sequence equal to $A$ on $0\le n\le N-1$ has transform $X(z)=A(1-z^{-N})/(1-z^{-1})$ for $z\neq1$, with value $AN$ at $z=1$. At a specified point $z_0\neq1$ the value is $A(1-z_0^{-N})/(1-z_0^{-1})$. Because the sum has finitely many terms, convergence is guaranteed for every $z_0\neq0$; the apparent pole at $z=1$ is removable.

## Delay property and finite support

Multiplying a sequence by $z^{-n_0}$ delays it by $n_0$ samples: if $x[n]\leftrightarrow X(z)$ then $x[n-n_0]\leftrightarrow z^{-n_0}X(z)$. For a finite sequence $x[n]=A\delta[n-1]+B\delta[n-2]$, the transform is $Az^{-1}+Bz^{-2}$, which evaluates at $z=z_0$ to $A/z_0+B/z_0^2$. Delays therefore create negative powers of $z$ without changing magnitudes in the time domain.

## Derivation

Start from the defining series for $Ar^nu[n]$: $X(z)=\sum_{n=0}^{\infty}A(rz^{-1})^n$. The ratio $|r/z|$ is less than one precisely when $|z|>|r|$, giving $A/(1-rz^{-1})=Az/(z-r)$. For the finite constant sequence, sum $A\sum_{n=0}^{N-1}(z^{-1})^n$ as a finite geometric series to obtain $A(1-z^{-N})/(1-z^{-1})$, with the removable-value limit $AN$ at $z=1$. For a delayed impulse, $\delta[n-n_0]$ contributes $z^{-n_0}$ directly from the definition.

## Worked example

For $x[n]=6(0.5)^nu[n]$ and $z=3$, the transform value is $6\times3/(3-0.5)=18/2.5=7.20$. For a length-four sequence equal to 3 on $0\le n\le3$ at $z=2$, the value is $3(1-2^{-4})/(1-1/2)=3(15/16)/(1/2)=45/8\approx5.63$. For $x[n]=5\delta[n-1]-2\delta[n-2]$ at $z=2$, $X(2)=5/2-2/4=2.50-0.50=2.00$.

## Counterexample

The causal sequence $x[n]=6(0.5)^nu[n]$ has region $|z|>0.5$. Evaluating its rational transform $6z/(z-0.5)$ at $z=0.25$ gives the finite number $-6$, but the defining series $\sum 6(0.5)^n(0.25)^{-n}=\sum 6\cdot2^n$ diverges. A finite algebraic value outside the region of convergence does not represent the transform of that sequence.

### Common mistake

The main error is to state the transform without its region of convergence or to confuse the variable $z$ with $z^{-1}$ in the delay property. Remember that a finite sequence is entire except at zero, a causal infinite sequence has an exterior region and an anti-causal sequence has an interior region. Also check the removable singularity at $z=1$ for the finite sum formula.

## Related concepts

This lesson builds on Discrete-time Fourier transform and spectral periodicity and Linear constant-coefficient difference equations. It prepares Inverse Z-transform via partial fractions and residues, Poles, zeros and geometric frequency response and Linear-phase FIR digital filters.
