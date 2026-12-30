# Poles, zeros and geometric frequency response

A rational transfer function is built from pole and zero factors whose distances to a test frequency determine magnitude geometrically. Each pole pulls the magnitude down with inverse distance while each zero pushes it up with direct distance. This geometric interpretation connects pole-zero locations to filters and control designs.

## Definition

Write a rational transfer function in factored form $H(s)=K\frac{\prod_{i}(s-z_i)}{\prod_{j}(s-p_j)}$ for continuous time or $H(z)=K\frac{\prod_{i}(1-z_i z^{-1})}{\prod_{j}(1-p_j z^{-1})}$ for discrete time. The magnitude on the imaginary axis $s=j\omega$ is $|H(j\omega)|=|K|\frac{\prod_i|j\omega-z_i|}{\prod_j|j\omega-p_j|}$. On the unit circle $z=e^{j\Omega}$ the discrete magnitude is $|K|\frac{\prod_i|e^{j\Omega}-z_i|}{\prod_j|e^{j\Omega}-p_j|}$ for factors written in positive powers of $z$. Poles must lie in the stable region for a causal stable system; zeros may lie anywhere.

## Geometric distance to real poles and zeros

For a first-order low-pass $H(s)=K/(s+p)$ with $p>0$, the distance from $j\omega$ to the pole at $-p$ is $\sqrt{p^2+\omega^2}$. Hence $|H(j\omega)|=K/\sqrt{p^2+\omega^2}$. At zero frequency the gain is $K/p$; at the corner frequency $\omega=p$ it is $K/(p\sqrt2)$, which is 3 dB below the DC gain.

## Lead network magnitude from zero and pole distances

For a lead network $H(s)=K(s+z)/(s+p)$ with positive real $z,p$, the magnitude is $K\sqrt{z^2+\omega^2}/\sqrt{p^2+\omega^2}$. The numerator distance grows with frequency and boosts high frequencies while the denominator distance eventually rolls them off. If $z<p$ the network provides phase lead over the frequency band between the two corners while the high-frequency gain approaches $K$.

## Discrete-time magnitude on the unit circle

For $H(z)=K/(1-rz^{-1})$ with real pole $r$ inside the unit circle, the magnitude is $|K|/|1-re^{-j\Omega}|$. At $\Omega=\pi$ the point $z=-1$ has distance $1+r$ from the pole, so the magnitude is $K/(1+r)$. At $\Omega=0$ the distance is $1-r$, giving a larger magnitude $K/(1-r)$ when $0<r<1$.

## Derivation

Factor $H(j\omega)$ into its complex numerator and denominator factors. The modulus of a product or quotient is the product or quotient of moduli. For a real pole at $-p$, $|j\omega+p|=\sqrt{p^2+\omega^2}$, and for a real zero at $-z$, $|j\omega+z|=\sqrt{z^2+\omega^2}$. In discrete time write $z=e^{j\Omega}$ and use $|1-re^{-j\Omega}|^2=1-2r\cos\Omega+r^2$, which equals $(1+r)^2$ at $\Omega=\pi$ and $(1-r)^2$ at $\Omega=0$.

## Worked example

For $H(s)=10/(s+3)$ at $\omega=4$, the magnitude is $10/\sqrt{9+16}=10/5=2.00$. For $H(s)=6(s+2)/(s+5)$ at $\omega=3$, $|H(j3)|=6\sqrt{4+9}/\sqrt{25+9}=6\sqrt{13}/\sqrt{34}\approx6(3.6056)/5.8310\approx3.71$. For $H(z)=12/(1-0.5z^{-1})$ at $\Omega=\pi$, the magnitude is $12/(1+0.5)=8.00$.

## Counterexample

It is wrong to replace the modulus $|p+j\omega|$ by the real sum $p+\omega$. For $H(s)=5/(s+4)$ at $\omega=3$, the true magnitude is $5/\sqrt{16+9}=5/5=1.00$, whereas the erroneous real sum gives $5/7\approx0.71$. Geometry in the complex plane requires the Euclidean distance from the test point to the pole or zero, not addition of coordinates.

### Common mistake

A common error is to treat a pole at $s=-p$ as if it were at $+p$, placing the corner at the wrong frequency, or to forget the square root in the geometric distance. In discrete time, mixing positive and negative powers of $z$ can replace $1-rz^{-1}$ by $z-r$ and shift the magnitude by $|z|=1$, which happens to preserve magnitude on the unit circle but changes signs in phase and DC checks if used inconsistently.

## Related concepts

This lesson builds on Bilateral Laplace transform and regions of convergence and Z-transform and discrete regions of convergence. It prepares Minimum-phase and all-pass systems, Evans root-locus rules and asymptotes and Bode magnitude and phase asymptotes.
