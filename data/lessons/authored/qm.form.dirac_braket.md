# Hilbert space and Dirac bra-ket notation

Quantum mechanics does not tie physical states to position space $\psi(x)$ or momentum space $\tilde{\psi}(p)$: both are coordinate projections of one abstract state vector in a complex Hilbert space $\mathcal{H}$. Paul Dirac introduced bra-ket notation to manipulate kets $|\psi\rangle$, dual bras $\langle\phi|$, inner products $\langle\phi|\psi\rangle$ and projectors $|\phi\rangle\langle\phi|$ independently of basis. From two-level spins to infinite-dimensional wavefunctions, Dirac algebra converts integral and matrix manipulations into compact linear algebra.

## Kets, bras and complex inner products

Each state is a ket $|\psi\rangle \in \mathcal{H}$ with conjugate-transpose dual bra $\langle\psi| = |\psi\rangle^\dagger$. The inner product $\langle\phi|\psi\rangle$ is linear in the ket and antilinear in the bra, obeying $\langle\phi|\psi\rangle = \langle\psi|\phi\rangle^*$ and $\langle\psi|\psi\rangle \ge 0$.

## Orthonormal bases, completeness and outer products

An orthonormal basis $\{|e_n\rangle\}$ obeys $\langle e_m|e_n\rangle = \delta_{mn}$ and completeness $\sum_n |e_n\rangle\langle e_n| = \hat{I}$. Inserting $\hat{I}$ expands $|\psi\rangle = \sum_n c_n|e_n\rangle$ with $c_n = \langle e_n|\psi\rangle$ and represents operators via matrix elements $A_{mn} = \langle e_m|\hat{A}|e_n\rangle$.

## Projection operators and Schwarz inequality

For normalized $|u\rangle$, the outer product $\hat{P}_u = |u\rangle\langle u|$ obeys $\hat{P}_u^\dagger = \hat{P}_u$, $\hat{P}_u^2 = \hat{P}_u$ and $\mathrm{Tr}(\hat{P}_u) = 1$. Any two states satisfy Cauchy-Schwarz $|\langle\phi|\psi\rangle|^2 \le \langle\phi|\phi\rangle\langle\psi|\psi\rangle$, keeping transition probabilities in $[0, 1]$.

## Definition

In complex Hilbert space $\mathcal{H}$ with physics inner product (linear in ket, antilinear in bra), $\langle\phi|\psi\rangle = \langle\psi|\phi\rangle^*$ and $\|\psi\| = \sqrt{\langle\psi|\psi\rangle}$. In an orthonormal basis $\{|n\rangle\}$:
$$\sum_n |n\rangle\langle n| = \hat{I}, \qquad c_n = \langle n|\psi\rangle, \qquad A_{mn} = \langle m|\hat{A}|n\rangle, \qquad |\langle\phi|\psi\rangle|^2 \le \langle\phi|\phi\rangle\langle\psi|\psi\rangle.$$

## Derivation

For $|\phi\rangle \neq 0$, let $|w\rangle = |\psi\rangle - \frac{\langle\phi|\psi\rangle}{\langle\phi|\phi\rangle}|\phi\rangle$. Then $0 \le \langle w|w\rangle = \langle\psi|\psi\rangle - |\langle\phi|\psi\rangle|^2/\langle\phi|\phi\rangle$, proving $|\langle\phi|\psi\rangle|^2 \le \langle\phi|\phi\rangle\langle\psi|\psi\rangle$ (equality iff collinear). For $\hat{P}_u = |u\rangle\langle u|$ ($\langle u|u\rangle = 1$), $\hat{P}_u^2 = |u\rangle\langle u|u\rangle\langle u| = \hat{P}_u$.

## Worked example

In orthonormal basis $\{|1\rangle, |2\rangle, |3\rangle\}$, take $|\phi\rangle = 2i|1\rangle + |2\rangle - 2|3\rangle$ and $|\psi\rangle = 3|1\rangle + 4i|2\rangle$. Find $\|\phi\|$, $\|\psi\|$, $\langle\phi|\psi\rangle$ and $P(\phi|\psi)$.

1. Norms: $\langle\phi|\phi\rangle = 4 + 1 + 4 = 9$ ($\|\phi\| = 3$) and $\langle\psi|\psi\rangle = 9 + 16 = 25$ ($\|\psi\| = 5$).
2. Conjugate bra $\langle\phi| = -2i\langle 1| + \langle 2| - 2\langle 3|$: $\langle\phi|\psi\rangle = (-2i)(3) + (1)(4i) + 0 = -2i$.
3. Transition probability: $P(\phi|\psi) = |-2i|^2/(9 \times 25) = 4/225 \approx 0.0178 \in [0, 1]$.

## Limiting cases and validity

When $|\phi\rangle = e^{i\gamma}|\psi\rangle$, $P(\phi|\psi) = 1$; when $\langle\phi|\psi\rangle = 0$, $P = 0$. Improper continuum kets $|x\rangle, |p\rangle$ obey Dirac-delta normalization $\langle x|x'\rangle = \delta(x - x')$ and $\int |x\rangle\langle x|\,\mathrm{d}x = \hat{I}$ within rigged Hilbert spaces.

### Common mistake

The most common slip is forgetting to complex-conjugate coefficients when turning a ket into a bra. Writing $\langle\phi| = 2i\langle 1|$ instead of $-2i\langle 1|$ breaks positive-definiteness and produces wrong inner products.

## Related concepts

This lesson builds on Stationary states and the time-independent Schrodinger equation and Inner products and orthogonality. It leads directly to Hermitian operators and spectral measurement.
