# Hydrogen radial wavefunctions and orbital nodes

While hydrogen's nonrelativistic energy depends solely on $n$, its spatial electron cloud—controlling chemical bonding, atomic size and dipole transitions—depends sensitively on both $n$ and $\ell$. Each stationary state $\psi_{n\ell m}(r, \theta, \phi) = R_{n\ell}(r)Y_\ell^m(\theta, \phi)$ combines an associated Laguerre polynomial with $r^\ell e^{-Zr/(n a_0)}$. Counting radial and angular nodes and computing mean radii $\langle r\rangle_{n\ell}$ reveals why low-$\ell$ orbitals penetrate deeper near the nucleus while shells expand quadratically with $n^2$.

## Radial wavefunctions and Laguerre polynomials

Low hydrogenic radial functions ($Z = 1$) are $R_{10} = 2 a_0^{-3/2}e^{-r/a_0}$, $R_{20} = (2a_0)^{-3/2}(2 - r/a_0)e^{-r/(2a_0)}$ and $R_{21} = \frac{1}{\sqrt{3}}(2a_0)^{-3/2}(r/a_0)e^{-r/(2a_0)}$. Only $s$-orbitals ($\ell = 0$) have nonzero density $|\psi(0)|^2 = Z^3/(\pi n^3 a_0^3)$ at the nucleus.

## Counting radial, angular and total nodes

Every hydrogen orbital $(n, \ell, m)$ has $n - 1$ total nodal surfaces: $n_r = n - \ell - 1$ spherical radial nodes at finite $r > 0$ plus $\ell$ angular nodal surfaces from $Y_\ell^m$. Circular orbitals ($\ell = n - 1$: $1s, 2p, 3d, 4f$) have zero radial nodes and peak at $r_{\text{mp}} = n^2 a_0/Z$.

## Expectation values of $r$ and orbital size

Integrating against $P_{n\ell}(r) = r^2|R_{n\ell}(r)|^2$ gives $\langle r\rangle_{n\ell} = \frac{a_0}{2Z}[3n^2 - \ell(\ell + 1)]$ and $\langle 1/r\rangle_{n\ell} = Z/(n^2 a_0)$. At fixed $n$, smaller $\ell$ has LARGER mean radius $\langle r\rangle$ because eccentric orbits linger farther out.

## Definition

For nuclear charge $Z \in \mathbb{Z}^+$ and Bohr radius $a_0 = 0.05292\,\mathrm{nm}$, radial probability density $P_{n\ell}(r) = r^2|R_{n\ell}(r)|^2$ ($\mathrm{m^{-1}}$) obeys $\int_0^\infty P_{n\ell}(r)\,\mathrm{d}r = 1$. Node counts and exact averages are
$$N_{\text{radial}} = n - \ell - 1, \qquad N_{\text{angular}} = \ell, \qquad N_{\text{total}} = n - 1,$$
$$\langle r\rangle_{n\ell} = \frac{a_0}{2Z}\left[3n^2 - \ell(\ell + 1)\right], \qquad \left\langle\frac{1}{r}\right\rangle_{n\ell} = \frac{Z}{n^2 a_0}, \qquad r_{\text{mp}}(n, \ell = n - 1) = \frac{n^2 a_0}{Z}.$$

## Derivation

For any circular orbital ($\ell = n - 1$), $P_{n,n-1}(r) = |C|^2 r^{2n} e^{-2Zr/(n a_0)}$. Setting $\mathrm{d}P/\mathrm{d}r = 0$ yields
$$\left(2n - \frac{2Zr}{n a_0}\right)r^{2n-1}e^{-2Zr/(n a_0)} = 0 \implies r_{\text{mp}} = \frac{n^2 a_0}{Z}.$$
For $1s$ ($Z = 1$), using $\int_0^\infty r^k e^{-2r/a_0}\,\mathrm{d}r = k!(a_0/2)^{k+1}$ gives
$$\langle r\rangle_{10} = \frac{4}{a_0^3}\int_0^\infty r^3 e^{-2r/a_0}\,\mathrm{d}r = \frac{4}{a_0^3}\cdot 6\left(\frac{a_0}{2}\right)^4 = \frac{3}{2}a_0 = 1.5 a_0 > r_{\text{mp}} = a_0.$$

## Worked example

For hydrogen ($Z = 1$) in the $4p$ orbital ($n = 4, \ell = 1$), find the node counts and $\langle r\rangle_{41}/a_0$; also find the radial node of $2s$.

1. Nodes ($4p$): $N_{\text{radial}} = 4 - 1 - 1 = 2$, $N_{\text{angular}} = 1$ and $N_{\text{total}} = 3$.
2. Mean radius: $\langle r\rangle_{41} = \frac{a_0}{2}[3(16) - 1(2)] = 23.0\,a_0$. Unit check: length ($a_0$).
3. $2s$ radial node: $2 - r/a_0 = 0 \implies r = 2 a_0$.

## Limiting cases and validity

For high-$n$ circular Rydberg states ($\ell = n - 1 \gg 1$), $\langle r\rangle = (a_0/Z)(n^2 + \frac{1}{2}n) \to n^2 a_0/Z$ with relative spread $\sigma_r/\langle r\rangle \approx 1/\sqrt{2n} \to 0$, recovering a sharp classical Bohr orbit. In multi-electron atoms, core screening makes low-$\ell$ orbitals feel higher effective $Z_{\text{eff}}$ and drop below high-$\ell$ subshells ($E_{2s} < E_{2p}$).

### Common mistake

Students frequently count $r = 0$ as a radial node for $p$ or $d$ orbitals or equate $\langle r\rangle_{1s}$ with $r_{\text{mp}} = a_0$. Radial nodes occur strictly at finite positive $r > 0$ ($n - \ell - 1$ of them) while $\langle r\rangle_{1s} = 1.5 a_0$.

## Related concepts

This lesson builds on Hydrogen atom energy spectrum and degeneracy and supports Degenerate perturbation theory and fine structure.
