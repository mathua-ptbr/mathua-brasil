# Teoria de perturbação degenerada e estrutura fina

Quando um nível de energia não perturbado $E^{(0)}$ é $g$-vezes degenerado — como a camada $n = 2$ do hidrogênio — a teoria de perturbação não degenerada diverge porque os denominadores de energia se anulam dentro da variedade degenerada. Mesmo uma perturbação fraca $\hat{H}'$ seleciona combinações lineares "boas" específicas e desdobra o nível em subníveis distintos. A teoria de perturbação degenerada resolve isso diagonalizando a matriz $g\times g$ $W_{ab} = \langle a|\hat{H}'|b\rangle$ dentro do subespaço degenerado, explicando quantitativamente a estrutura fina do hidrogênio, o efeito Stark linear e o efeito Zeeman anômalo.

## Diagonalização da matriz secular em um subespaço degenerado

Em um subespaço $g$-vezes degenerado $\{|a\rangle\}$, os deslocamentos de primeira ordem $E^{(1)}$ são autovalores de $W_{ab} = \langle a|\hat{H}'|b\rangle$ ($\det(W - E^{(1)}I) = 0$). Para $g = 2$, $E_\pm^{(1)} = \frac{1}{2}(W_{11} + W_{22}) \pm \frac{1}{2}\sqrt{(W_{11} - W_{22})^2 + 4|W_{12}|^2}$. Qualquer $\hat{A}$ hermitiano que comuta tanto com $\hat{H}_0$ quanto com $\hat{H}'$ fornece uma base boa com acoplamentos fora da diagonal nulos entre autovalores distintos de $\hat{A}$.

## Estrutura fina do hidrogênio (relativística e spin-órbita)

No hidrogênio, os termos cinético relativístico $-\hat{p}^4/(8m_e^3 c^2)$, spin-órbita $\propto \hat{\mathbf{L}}\cdot\hat{\mathbf{S}}/r^3$ e de Darwin são diagonais em $|n, \ell, j, m_j\rangle$ e se combinam em um único deslocamento que depende apenas de $n$ e $j$: $E_{\text{fs}}(n, j) = \frac{E_n^2}{2 m_e c^2}(3 - \frac{4n}{j + 1/2})$.

## Efeito Stark linear e desdobramento Zeeman de campo fraco

Um campo elétrico $\mathcal{E}\hat{\mathbf{z}}$ acopla os estados $2s$ e $2p_0$ do hidrogênio via $W_{12} = -3 e a_0\mathcal{E}$, desdobrando $n = 2$ em $\pm 3 e a_0\mathcal{E}, 0, 0$. Em um campo magnético fraco ($\mu_B B \ll E_{\text{fs}}$), os estados acoplados $|j, m_j\rangle$ se deslocam por $\Delta E_Z = g_J \mu_B B m_j$ com fator de Lande $g_J = 1 + \frac{j(j+1) + s(s+1) - \ell(\ell+1)}{2j(j+1)}$.

## Definição

Com $W_{ab} = \langle\phi_a|\hat{H}'|\phi_b\rangle$ ($\mathrm{J}$ ou $\mathrm{eV}$) em um subespaço $g$-vezes degenerado, $\det(W - E^{(1)}I) = 0$; para $g = 2$, $E_\pm^{(1)} = \frac{1}{2}(W_{11} + W_{22}) \pm \sqrt{(\frac{W_{11} - W_{22}}{2})^2 + |W_{12}|^2}$. No hidrogênio:
$$E_{\text{fs}}(n, j) = \frac{E_n^2}{2 m_e c^2}\left(3 - \frac{4n}{j + 1/2}\right), \qquad g_J = 1 + \frac{j(j+1) + s(s+1) - \ell(\ell+1)}{2 j(j+1)}, \qquad \Delta E_Z = g_J\mu_B B m_j.$$

## Dedução

Substitua $|\psi\rangle = \sum_{b=1}^g c_b|\phi_b\rangle + \lambda|\psi^{(1)}_\perp\rangle$ e $E = E^{(0)} + \lambda E^{(1)}$ em $(\hat{H}_0 + \lambda\hat{H}')|\psi\rangle = E|\psi\rangle$. Em $\mathcal{O}(\lambda^1)$, a projeção sobre $\langle\phi_a|$ anula $(\hat{H}_0 - E^{(0)})|\psi^{(1)}_\perp\rangle$ e deixa $\sum_b W_{ab} c_b = E^{(1)} c_a$.

## Exemplo resolvido

(a) Um nível duplamente degenerado ($E^{(0)} = 10.0\,\mathrm{eV}$) tem $W = \begin{pmatrix} 0.40 & 0.30 \\ 0.30 & -0.40 \end{pmatrix}\,\mathrm{eV}$. Encontre $E_\pm^{(1)}$ e o desdobramento. (b) Calcule $g_J$ para $2p_{3/2}$ ($\ell = 1, s = \frac{1}{2}, j = \frac{3}{2}$).

1. Autovalores de $W$: $E_\pm^{(1)} = 0 \pm \sqrt{0.40^2 + 0.30^2} = \pm 0.50\,\mathrm{eV}$ (níveis 10.50 e $9.50\,\mathrm{eV}$; desdobramento $1.00\,\mathrm{eV}$).
2. Fator $g$ de Lande: $g_J = 1 + (15/4 + 3/4 - 2)/(30/4) = 1 + 1/3 = 4/3 \approx 1.333$.

## Casos limites e validade

Quando $W$ já é diagonal ($W_{ab} = 0$ para $a \neq b$), os deslocamentos se reduzem a $E_a^{(1)} = W_{aa}$. Em campos magnéticos fortes ($\mu_B B \gg E_{\text{fs}}$, limite de Paschen-Back), $\hat{H}_Z$ domina na base desacoplada $|m_\ell, m_s\rangle$ e a estrutura fina se torna a perturbação. No hidrogênio, $2s_{1/2}$ e $2p_{1/2}$ permanecem degenerados na estrutura fina até que a QED os separe via o deslocamento de Lamb.

### Erro comum

Os estudantes frequentemente calculam apenas as entradas diagonais $W_{aa}$ em uma base degenerada arbitrária. No efeito Stark do hidrogênio com $n = 2$, tanto $\langle 2s|z|2s\rangle = 0$ quanto $\langle 2p_0|z|2p_0\rangle = 0$ se anulam, de modo que ignorar $W_{12}$ perde todo o desdobramento linear.

## Conceitos relacionados

Esta aula se baseia em Teoria de perturbação não degenerada independente do tempo e Espectro de energia e degenerescência do átomo de hidrogênio.
