# Indistinguishable bosons and fermions in grand canonical ensembles

Quantum mechanics divides all identical particles into two fundamental classes: **fermions** (half-integer spin), which obey the Pauli exclusion principle ($n_s \in \{0, 1\}$ per orbital) and **bosons** (integer spin), which can pile arbitrarily many particles into the same orbital ($n_s = 0, 1, 2, \dots$). In the grand canonical ensemble, each single-particle orbital decouples into an independent tiny system, yielding the **Fermi-Dirac** and **Bose-Einstein** occupation laws in two lines of algebra.

## Single-orbital grand partition function for fermions and bosons

For non-interacting identical particles, a many-body microstate is uniquely specified by listing occupation numbers $\{n_s\}$ of every single-particle orbital $s$ of energy $\varepsilon_s$. Hence $\Xi = \prod_s \Xi_s$, where
$$\Xi_s^{\text{FD}} = \sum_{n=0}^{1} e^{-\beta n(\varepsilon_s - \mu)} = 1 + e^{-\beta(\varepsilon_s - \mu)}, \qquad \Xi_s^{\text{BE}} = \sum_{n=0}^{\infty} e^{-\beta n(\varepsilon_s - \mu)} = \frac{1}{1 - e^{-\beta(\varepsilon_s - \mu)}}.$$
The bosonic geometric series converges if and only if $\mu < \varepsilon_s$ for every orbital.

## Fermi-Dirac and Bose-Einstein mean occupation numbers

Applying $\langle n_s \rangle = k_B T (\partial \ln \Xi_s / \partial \mu)$ yields both quantum distributions in one unified formula ($+1$ for fermions, $-1$ for bosons):
$$\langle n_s \rangle = \frac{1}{e^{\beta(\varepsilon_s - \mu)} \pm 1}.$$
Fermions always satisfy $0 \le \langle n_s \rangle \le 1$; bosons satisfy $\langle n_s \rangle \ge 0$ and can exceed 1 without bound as $\mu \to \varepsilon_s^-$.

## Classical Maxwell-Boltzmann limit and fugacity criterion

Whenever $e^{\beta(\varepsilon_s - \mu)} \gg 1$ (equivalently small fugacity $z = e^{\beta\mu} \ll 1$ and $\langle n_s \rangle \ll 1$), the $\pm 1$ in the denominator becomes negligible and both quantum laws converge to the classical **Maxwell-Boltzmann** occupation:
$$\langle n_s \rangle_{\text{MB}} = e^{-\beta(\varepsilon_s - \mu)} = z e^{-\beta \varepsilon_s}.$$

## Definition

**Mean orbital occupation** $\langle n_s \rangle$ is dimensionless; orbital energy $\varepsilon_s$ and chemical potential $\mu$ share SI unit $\text{J}$ (or $\text{eV}$); $\beta = 1/(k_B T)$ has inverse energy units.

## Derivation

For a single orbital with allowed occupations $n \in \mathcal{A}$, $\Xi_s = \sum_{n \in \mathcal{A}} x^n$ where $x = e^{-\beta(\varepsilon_s - \mu)}$. Since $\frac{\partial x}{\partial \mu} = \beta x$, we have
$$\langle n_s \rangle = \frac{1}{\beta}\frac{\partial \ln \Xi_s}{\partial \mu} = x \frac{\partial \ln \Xi_s}{\partial x}.$$
For fermions, $\Xi_s = 1 + x$ gives $\langle n_s \rangle = \frac{x}{1 + x} = \frac{1}{x^{-1} + 1} = \frac{1}{e^{\beta(\varepsilon_s - \mu)} + 1}$. For bosons ($x < 1$), $\Xi_s = (1 - x)^{-1}$ gives $\langle n_s \rangle = \frac{x}{1 - x} = \frac{1}{x^{-1} - 1} = \frac{1}{e^{\beta(\varepsilon_s - \mu)} - 1}$.

## Worked example

Consider an orbital at energy $\varepsilon_s$ where $\beta(\varepsilon_s - \mu) = \ln 5$, so $e^{\beta(\varepsilon_s - \mu)} = 5$. Compute $\langle n_s \rangle$ for fermions, bosons and classical Maxwell-Boltzmann particles.

Substitute $e^{\beta(\varepsilon_s - \mu)} = 5$ into each formula:
$$\langle n_s \rangle_{\text{FD}} = \frac{1}{5 + 1} = \frac{1}{6} \approx 0.167, \qquad \langle n_s \rangle_{\text{MB}} = \frac{1}{5} = 0.200, \qquad \langle n_s \rangle_{\text{BE}} = \frac{1}{5 - 1} = \frac{1}{4} = 0.250.$$
Dimensional check: all occupations are dimensionless, and $\langle n_s \rangle_{\text{FD}} < \langle n_s \rangle_{\text{MB}} < \langle n_s \rangle_{\text{BE}}$ reflects Pauli repulsion versus bosonic bunching.

## Limiting cases and validity

As $\beta(\varepsilon_s - \mu) \to +\infty$, $\langle n_s \rangle_{\text{FD}}$, $\langle n_s \rangle_{\text{MB}}$ and $\langle n_s \rangle_{\text{BE}}$ all agree to leading order. As $\varepsilon_s \to \mu^+$ at fixed $T$, $\langle n_s \rangle_{\text{FD}} \to 1/2$ smoothly, whereas $\langle n_s \rangle_{\text{BE}} \to \infty$ (the seed of Bose-Einstein condensation). These formulas describe *non-interacting* (ideal) quantum gases; strong interparticle interactions require quasiparticle or many-body methods.

### Common mistake

Allowing $\mu > \varepsilon_0$ in the Bose-Einstein formula yields a nonsensical *negative* occupation number $\langle n_0 \rangle < 0$. For ideal bosons, $\mu$ is strictly bounded above by the lowest single-particle energy $\varepsilon_0$.

## Related concepts

This lesson builds on Grand canonical ensemble and grand potential and Quantum density of states in momentum space. It leads directly to Fermi-Dirac statistics and Fermi energy, Bose-Einstein statistics and chemical potential bounds and Identical particles, bosons, fermions and Pauli exclusion.
