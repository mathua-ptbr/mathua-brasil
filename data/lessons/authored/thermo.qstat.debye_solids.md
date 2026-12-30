# Phonons and the Debye model of solids

Einstein explained why solid heat capacities drop below the classical Dulong-Petit value $3R$ at low temperature by quantizing atomic vibrations, yet his single-frequency model predicted an exponential decay that fell too rapidly compared to cryogenic measurements. Peter Debye recognized that atoms in a crystal vibrate collectively as coupled acoustic waves — **phonons** — with frequencies extending continuously down to zero. Imposing a sharp cutoff so the crystal holds exactly $3N$ total vibrational modes yields the celebrated **Debye $T^3$ law** at low temperature and recovers $3R$ at high temperature.

## Debye frequency and Debye temperature from sound speed

A 3D crystal of $N$ atoms in volume $V$ has 3 acoustic polarizations (1 longitudinal and 2 transverse) with effective sound speed $c_s$. Truncating the phonon $k$-sphere at cutoff $k_D$ so total modes equal $3N$ gives
$$3\frac{V k_D^3}{6\pi^2} = 3N \implies k_D = \left(6\pi^2 \frac{N}{V}\right)^{1/3}, \qquad \omega_D = c_s k_D, \qquad \Theta_D = \frac{\hbar\omega_D}{k_B}.$$
Stiff, light crystals like diamond have very high $\Theta_D \approx 2200\text{ K}$; soft, heavy lead has $\Theta_D \approx 105\text{ K}$.

## Low-temperature Debye T^3 heat capacity law

At cryogenic temperatures $T \ll \Theta_D$, only long-wavelength acoustic phonons are excited, mirroring a 3-polarization photon gas and yielding the **Debye $T^3$ law**:
$$C_V = \frac{12\pi^4}{5} n R \left(\frac{T}{\Theta_D}\right)^3 \approx 233.8\,nR\left(\frac{T}{\Theta_D}\right)^3, \qquad S = \frac{1}{3}C_V.$$

## High-temperature Dulong-Petit limit and zero-point energy

For $T \gg \Theta_D$, all $3N$ modes obey $k_B T \gg \hbar\omega$, recovering $U \to 3nRT$ and $C_V \to 3nR$ (Dulong-Petit). At $T = 0$, summing $\frac{1}{2}\hbar\omega$ over all $3N$ modes up to $\omega_D$ yields the lattice **zero-point energy**
$$U_{\text{zp}} = \frac{9}{8} N k_B \Theta_D.$$

## Definition

**Debye wavevector** $k_D$ ($\text{m}^{-1}$), **Debye frequency** $\omega_D$ ($\text{rad/s}$), **Debye temperature** $\Theta_D = \hbar\omega_D/k_B$ ($\text{K}$), **sound speed** $c_s$ ($\text{m/s}$) and **molar heat capacity** $C_V$ ($\text{J/(mol}\cdot\text{K)}$).

## Derivation

With 3 acoustic polarizations and $\omega = c_s k$, the phonon frequency density of states is $g(\omega) = 3V\omega^2/(2\pi^2 c_s^3) = 9N\omega^2/\omega_D^3$ for $0 \le \omega \le \omega_D$ (and 0 above $\omega_D$). The thermal vibrational energy is
$$U_{\text{th}} = \int_0^{\omega_D} \frac{\hbar\omega}{e^{\beta\hbar\omega} - 1}\frac{9N\omega^2}{\omega_D^3}\,d\omega = 9N k_B T \left(\frac{T}{\Theta_D}\right)^3 \int_0^{\Theta_D/T} \frac{x^3\,dx}{e^x - 1}.$$
For $T \ll \Theta_D$, the upper limit extends to $\infty$, where $\int_0^\infty x^3/(e^x - 1)\,dx = \pi^4/15$, giving $U_{\text{th}} = \frac{3\pi^4}{5} N k_B T^4/\Theta_D^3$ and $C_V = \partial U_{\text{th}}/\partial T = \frac{12\pi^4}{5} N k_B (T/\Theta_D)^3$. For $T \gg \Theta_D$, $x^3/(e^x - 1) \approx x^2$ integrates to $\frac{1}{3}(\Theta_D/T)^3$, yielding $U_{\text{th}} \to 3Nk_B T$ and $C_V \to 3Nk_B$.

## Worked example

A monatomic insulating crystal has Debye temperature $\Theta_D = 400\text{ K}$. Using $\frac{12\pi^4}{5}R \approx 1944\text{ J/(mol}\cdot\text{K)}$, find its molar heat capacity $C_V$ at $T = 20\text{ K}$ and find the ratio $C_V(40\text{ K})/C_V(20\text{ K})$.

With $T/\Theta_D = 20/400 = 0.050$, $(T/\Theta_D)^3 = 1.25 \times 10^{-4}$:
$$C_V(20\text{ K}) = 1944 \times (1.25 \times 10^{-4}) = 0.243\text{ J/(mol}\cdot\text{K)}.$$
Doubling the temperature from $20\text{ K}$ to $40\text{ K}$ (still well below $\Theta_D = 400\text{ K}$) multiplies $C_V$ by $2^3 = 8$, giving $C_V(40\text{ K}) = 1.944\text{ J/(mol}\cdot\text{K)}$. Dimensional check: $T/\Theta_D$ is dimensionless, leaving $\text{J/(mol}\cdot\text{K)}$.

## Limiting cases and validity

As $T \to 0$, $C_V \propto T^3$ satisfies the third law cleanly; in metals, the linear electronic heat capacity $\gamma_{\text{el}} T$ eventually overtakes the cubic phonon term below a few kelvins ($C_V = \gamma_{\text{el}} T + \beta T^3$). At intermediate temperatures $T \sim \Theta_D/5$, real dispersion curvature and optical phonon branches in multi-atom unit cells cause modest deviations from the single-parameter Debye curve.

### Common mistake

Using the low-temperature $T^3$ formula near or above $T \sim \Theta_D/3$ predicts $C_V$ exceeding the Dulong-Petit ceiling $3R$ (at $T = \Theta_D$, $233.8 R \gg 3R$!). The $T^3$ formula is valid strictly for $T \ll \Theta_D$ (typically $T \lesssim \Theta_D / 10$).

## Related concepts

This lesson builds on Photon gas and Planck blackbody radiation and Coupled oscillators and normal modes.
