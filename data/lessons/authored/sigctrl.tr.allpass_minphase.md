# Minimum-phase and all-pass systems

All-pass systems have unit magnitude at every frequency and therefore change only phase and group delay. Minimum-phase systems have no zeros outside the stable region and achieve the smallest phase lag among systems with the same magnitude response. Reflecting nonminimum-phase zeros across the unit circle or imaginary axis with proper scaling yields a minimum-phase partner with identical magnitude.

## Definition

A stable causal discrete-time all-pass transfer function has poles inside the unit circle and zeros outside or inside at reciprocal-conjugate mirror locations so that $|H(e^{j\Omega})|=1$ for all $\Omega$. The first-order real all-pass section is $H(z)=\frac{z^{-1}-a}{1-az^{-1}}$ with $|a|<1$. A discrete-time system is minimum phase when all its zeros and poles lie strictly inside the unit circle for a stable causal system; a continuous-time minimum-phase system has all zeros and poles in the open left half-plane. Reflecting an outside zero at $z_0$ to $1/z_0$ and multiplying by $|z_0|$ preserves the unit-circle magnitude.

## All-pass impulse response from a first-order section

Rewriting $H(z)=\frac{z^{-1}-a}{1-az^{-1}}$ gives $H(z)=-a+\frac{(1-a^2)z^{-1}}{1-az^{-1}}$. Hence the impulse response has $h[0]=-a$ and $h[n]=(1-a^2)a^{n-1}$ for $n\ge1$. The tail decays geometrically when $|a|<1$, and the all-pass property holds at every frequency even though the impulse response is not symmetric.

## Group delay of an all-pass section

For the first-order all-pass with real coefficient $a$ and $|a|<1$, the group delay is $\tau(\Omega)=\frac{1-a^2}{1-2a\cos\Omega+a^2}$. At $\Omega=0$ this simplifies to $\frac{1+a}{1-a}$. The delay is positive for every frequency and grows without bound as $a\to1^-$, which explains why all-pass sections are used for phase equalization without changing the magnitude spectrum.

## Minimum-phase reflection and DC gain

Consider $H(z)=\frac{1-z_0z^{-1}}{1-pz^{-1}}$ with outside zero $z_0>1$ and inside pole $|p|<1$. Its minimum-phase partner is $H_{\min}(z)=\frac{z_0(1-z_0^{-1}z^{-1})}{1-pz^{-1}}$. The two have identical magnitude on the unit circle because $|1-z_0e^{-j\Omega}|=z_0|1-z_0^{-1}e^{-j\Omega}|$. At DC the minimum-phase gain is $(z_0-1)/(1-p)$.

## Derivation

For the all-pass section, multiply numerator and denominator by $|1-az^{-1}|$ on $|z|=1$ and note that $z^{-1}-a=-az^{-1}(1-a^{-1}z)$ gives reciprocal magnitude when $|a|\ne1$; direct expansion and $|z|=1$ yield unit modulus. Algebraic long division produces the impulse expansion $h[0]=-a$ plus the geometric tail. The group delay is the negative derivative of phase with respect to $\Omega$; differentiating $\arg H(e^{j\Omega})=\arg(e^{-j\Omega}-a)-\arg(1-ae^{-j\Omega})$ yields the stated rational formula. Minimum-phase reflection follows from factoring $|1-z_0e^{-j\Omega}|=z_0|z_0^{-1}-e^{-j\Omega}|$ and using symmetry of the modulus.

## Worked example

For $a=0.5$ and $N=3$, the all-pass impulse response sample is $(1-0.25)(0.5)^{2}=0.75\times0.25=0.1875\approx0.19$. At $\Omega=0$ the same section has group delay $(1+0.5)/(1-0.5)=3.00$. For an outside zero $z_0=4$ and inside pole $p=0.5$, the minimum-phase partner has DC gain $(4-1)/(1-0.5)=6.00$.

## Counterexample

If one replaces $1-4z^{-1}$ by the unscaled reflected factor $1-0.25z^{-1}$, the magnitude at $\Omega=0$ drops from $|1-4|=3$ to $|1-0.25|=0.75$, a factor of four too small. The scaling factor $z_0=4$ is required to preserve the magnitude response. Meanwhile choosing $|a|>1$ in the all-pass section gives a pole outside the unit circle, so although the unit-circle magnitude is still one, the causal system is unstable and not a valid realizable all-pass filter.

### Common mistake

A frequent misconception is that an all-pass filter changes amplitude or that a minimum-phase system has the smallest group delay at every frequency. Minimum phase guarantees no zeros in the forbidden region and is equivalent to minimum phase lag for a given magnitude, not necessarily to constant delay. Another error is reflecting a zero without the scaling factor, which changes the gain.

## Related concepts

This lesson builds on Poles, zeros and geometric frequency response. It prepares Time delays and right-half-plane zero limitations and Linear-phase FIR digital filters.
