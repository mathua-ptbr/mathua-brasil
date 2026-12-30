# Time-dependent perturbations and Fermi's golden rule

Stationary Hamiltonians never induce transitions between energy eigenstates. Real quantum transitions—laser absorption, stimulated emission, beta decay and photoionization—are driven by time-dependent perturbations $\hat{H}'(t)$. First-order time-dependent perturbation theory shows how an oscillating drive resonates at $\hbar\omega = E_f - E_i$; integrating over a continuous final-state band yields Enrico Fermi's golden rule, a constant transition rate $W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f)$ governing lifetimes and cross sections across atomic, nuclear and solid-state physics.

## First-order transition probability and resonance sinc peak

For a weak harmonic drive $\hat{H}'(t) = 2\hat{V}\cos(\omega t)$ switched on at $t = 0$, first-order absorption probability into discrete state $|f\rangle$ is $P_{i\to f}(t) = \frac{4|V_{fi}|^2}{\hbar^2}\frac{\sin^2[(\omega_{fi} - \omega)t/2]}{(\omega_{fi} - \omega)^2}$ ($\omega_{fi} = (E_f - E_i)/\hbar$). On exact resonance ($\omega = \omega_{fi}$), $P_{i\to f}(t) = |V_{fi}|^2 t^2/\hbar^2$ ($P \ll 1$).

## Fermi's golden rule for continuum final states

When final states form a continuum with density of states $\rho(E_f)$ (states per unit energy), integrating the narrowing sinc-squared peak yields linear probability growth $P(t) = W_{i\to f}\,t$ with constant rate $W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f)$ conserving $E_f = E_i \pm \hbar\omega$.

## Decay lifetimes, branching ratios and selection rules

Across independent continuum decay channels $k$, total decay rate is $\Gamma_{\text{tot}} = \sum_k W_{i\to k}$, giving lifetime $\tau = 1/\Gamma_{\text{tot}}$, natural linewidth $\Delta E = \hbar\Gamma_{\text{tot}}$ and branching ratio $B_k = W_{i\to k}/\Gamma_{\text{tot}}$. Symmetry-enforced zeros $V_{fi} = 0$ yield first-order selection rules.

## Definition

With unperturbed energies $E_n$, $\omega_{fi} = (E_f - E_i)/\hbar$ ($\mathrm{rad/s}$), matrix element $V_{fi} = \langle f|\hat{V}|i\rangle$ ($\mathrm{J}$ or $\mathrm{eV}$) and final density of states $\rho(E_f)$ ($\mathrm{J^{-1}}$ or $\mathrm{eV^{-1}}$):
$$P_{\text{res}}(t) = \frac{|V_{fi}|^2 t^2}{\hbar^2}, \qquad W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f) \quad (\mathrm{s^{-1}}), \qquad \tau = \frac{1}{\Gamma_{\text{tot}}}, \qquad \Delta E = \hbar\Gamma_{\text{tot}}.$$

## Derivation

In the interaction picture ($c_n(0) = \delta_{ni}$), first-order iteration for a constant step $\hat{H}' = \hat{V}$ ($t \ge 0$) gives $c_f^{(1)}(t) = \frac{V_{fi}}{i\hbar}\int_0^t e^{i\omega_{fi}t'}\,\mathrm{d}t'$ and $P_{i\to f}(t) = \frac{4|V_{fi}|^2}{\hbar^2}\frac{\sin^2(\omega_{fi} t/2)}{\omega_{fi}^2}$. Integrating over continuum $\int\rho(E_f)\,\mathrm{d}E_f$ with $u = (E_f - E_i)t/(2\hbar)$ and $\int_{-\infty}^\infty (\sin^2 u/u^2)\,\mathrm{d}u = \pi$ yields $P_{\text{tot}}(t) = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_i)t \implies W_{i\to f} = \frac{2\pi}{\hbar}|V_{fi}|^2\rho(E_f)$.

## Worked example

A defect couples to a continuum with $|V_{fi}| = 2.0 \times 10^{-3}\,\mathrm{eV}$ and $\rho(E_f) = 500\,\mathrm{eV^{-1}}$ ($2\pi/\hbar \approx 9.55 \times 10^{15}\,\mathrm{eV^{-1} s^{-1}}$). Find $W_{i\to f}$, $\tau$ and linewidth $\Gamma = \hbar W_{i\to f}$.

1. Rate: $W_{i\to f} = (9.55 \times 10^{15})(4.0 \times 10^{-6})(500) = 1.91 \times 10^{13}\,\mathrm{s^{-1}}$; lifetime $\tau = 1/W_{i\to f} \approx 52.4\,\mathrm{fs}$.
2. Linewidth: $\Gamma = 2\pi(4.0 \times 10^{-6})(500) \approx 12.57\,\mathrm{meV}$.

## Limiting cases and validity

Fermi's golden rule holds in the window $\hbar/\Delta E_{\text{band}} \ll t \ll 1/W_{i\to f}$: long enough for energy conservation to sharpen yet short enough that initial-state depletion remains negligible. Coupling two isolated discrete levels on resonance produces reversible Rabi oscillations $P(t) = \sin^2(|V_{fi}|t/\hbar)$ rather than exponential decay.

### Common mistake

Students frequently omit squaring $|V_{fi}|$ (writing $W \propto |V_{fi}|$) or mix up quadratic discrete growth $P \propto t^2$ with linear continuum rate $P = Wt$. Doubling perturbation amplitude quadruples the transition rate.

## Related concepts

This lesson builds on Unitary time evolution and Heisenberg picture and Quantum density of states in momentum space.
