# Time-dependent Schrodinger equation

Whereas Newton's second law evolves classical trajectories $(x(t), p(t))$, the time-dependent Schrodinger equation (TDSE) governs the continuous deterministic evolution of the quantum wavefunction $\psi(x,t)$. Erwin Schrodinger constructed this first-order-in-time, second-order-in-space PDE in 1926 by matching $E = \hbar\omega$ and $p = \hbar k$ to nonrelativistic energy $E = p^2/(2m) + V(x)$. Its linearity and explicit imaginary unit $i$ allow wave interference while strictly conserving total probability $\int |\psi(x,t)|^2\,\mathrm{d}x = 1$ for all time.

## Structure of the time-dependent Schrodinger equation

For mass $m$ in a real potential $V(x,t)$, the 1D TDSE reads $i\hbar\,\partial\psi/\partial t = [-\frac{\hbar^2}{2m}\partial^2/\partial x^2 + V(x,t)]\psi = \hat{H}\psi$. Because it is first-order in time, specifying $\psi(x,0)$ alone fixes $\psi(x,t)$ uniquely for all $t$.

## Time evolution of energy superpositions

For time-independent $V(x)$ with eigenstates $\hat{H}\psi_n = E_n\psi_n$, an initial state $\psi(x,0) = \sum_n c_n \psi_n(x)$ evolves as $\psi(x,t) = \sum_n c_n \psi_n(x) e^{-i E_n t/\hbar}$. Energy weights $|c_n|^2$ stay constant while cross terms in $|\psi(x,t)|^2$ oscillate at Bohr frequencies $\omega_{mn} = |E_m - E_n|/\hbar$.

## Unitarity and norm conservation

Hermiticity of $\hat{H}$ for real $V(x,t)$ guarantees $\frac{\mathrm{d}}{\mathrm{d}t}\int |\psi(x,t)|^2\,\mathrm{d}x = 0$: once normalized at $t = 0$, a wavefunction stays normalized forever.

## Definition

For $x \in \mathbb{R}$ ($\mathrm{m}$), $t \in \mathbb{R}$ ($\mathrm{s}$), mass $m > 0$ ($\mathrm{kg}$) and real potential $V(x,t)$ ($\mathrm{J}$ or $\mathrm{eV}$), the 1D TDSE (each term in $\mathrm{J\cdot m^{-1/2}}$) is
$$i\hbar\frac{\partial\psi}{\partial t} = -\frac{\hbar^2}{2m}\frac{\partial^2\psi}{\partial x^2} + V(x,t)\psi = \hat{H}\psi.$$
For static $\hat{H}$ with eigenstates $\psi_n$ of energy $E_n$:
$$\psi(x,t) = \sum_n c_n \psi_n(x) e^{-i E_n t/\hbar}, \qquad \omega_{mn} = \frac{|E_m - E_n|}{\hbar}, \qquad T_{mn} = \frac{2\pi\hbar}{|E_m - E_n|}.$$

## Derivation

For a free plane wave $\psi = A e^{i(kx - \omega t)}$ obeying $E = \hbar\omega = p^2/(2m)$ and $p = \hbar k$, we have $i\hbar\,\partial_t\psi = E\psi$ and $-\frac{\hbar^2}{2m}\partial_x^2\psi = \frac{p^2}{2m}\psi$; adding $V(x,t)\psi$ yields $i\hbar\,\partial_t\psi = \hat{H}\psi$. Substituting the TDSE and its conjugate into $\frac{\mathrm{d}}{\mathrm{d}t}\int|\psi|^2\,\mathrm{d}x$ cancels real $V\psi^*\psi$ and leaves $\frac{i\hbar}{2m}[\psi^*\psi_x - \psi\psi_x^*]_{-\infty}^\infty = 0$ for normalizable states.

## Worked example

At $t = 0$, $\psi(x,0) = \frac{1}{\sqrt{2}}[\psi_1(x) + \psi_2(x)]$ with $E_1 = 1.50\,\mathrm{eV}$ and $E_2 = 4.79\,\mathrm{eV}$. Using $\hbar = 6.58 \times 10^{-16}\,\mathrm{eV\cdot s}$, find $\omega_{21}$ and revival period $T_{21}$.

1. Splitting: $\Delta E = 4.79 - 1.50 = 3.29\,\mathrm{eV}$.
2. Angular frequency: $\omega_{21} = \Delta E/\hbar = 3.29/(6.58 \times 10^{-16}) = 5.00 \times 10^{15}\,\mathrm{rad/s}$. Unit check: $\mathrm{eV}/(\mathrm{eV\cdot s}) = \mathrm{s^{-1}}$.
3. Revival period: $T_{21} = 2\pi/\omega_{21} \approx 1.26 \times 10^{-15}\,\mathrm{s} = 1.26\,\mathrm{fs}$.

## Limiting cases and validity

For a single eigenstate ($c_n = \delta_{nk}$), $|\psi(x,t)|^2 = |\psi_k(x)|^2$ is static. As $\hbar \to 0$, setting $\psi = \sqrt{\rho}e^{iS/\hbar}$ reduces the TDSE to the classical Hamilton-Jacobi equation. The TDSE is nonrelativistic ($v \ll c$); relativistic spinors obey the Dirac equation.

### Common mistake

A frequent error is attaching a single phase $e^{-i\langle E\rangle t/\hbar}$ to an entire superposition or flipping the sign to $e^{+iEt/\hbar}$. Each eigenstate must carry its own negative phase $e^{-i E_n t/\hbar}$ so cross-term interference evolves properly.

## Related concepts

This lesson builds on Wavefunctions and the Born probability interpretation, Heat equation and separation of variables and Exponential form of complex numbers (Euler's formula). It leads to Stationary states and the time-independent Schrodinger equation, Probability current and local conservation, Unitary time evolution and Heisenberg picture and Dirac equation, spinors and antiparticles.
