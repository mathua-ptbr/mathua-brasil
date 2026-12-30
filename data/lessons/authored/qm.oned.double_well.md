# Tunelamento em poço duplo e desdobramento de níveis

Quando dois poços de potencial idênticos são separados por uma barreira finita, uma partícula clássica abaixo do topo da barreira permanece presa para sempre em seu poço de origem. O tunelamento quântico acopla os estados localizados $|L\rangle$ e $|R\rangle$, levantando sua degenerescência em um estado fundamental simétrico inferior $|+\rangle = \frac{1}{\sqrt{2}}(|L\rangle + |R\rangle)$ e um estado excitado antissimétrico superior $|-\rangle = \frac{1}{\sqrt{2}}(|L\rangle - |R\rangle)$. O desdobramento por tunelamento explica a ligação covalente no $\mathrm{H}_2^+$, o maser de inversão da amônia ($\mathrm{NH}_3$) em $24\,\mathrm{GHz}$ e os qubits de fluxo supercondutores.

## Hamiltoniano de tunelamento de dois estados e desdobramento de níveis

Na base localizada de menor energia $\{|L\rangle, |R\rangle\}$ de energia $E_0$, o tunelamento pela barreira introduz um acoplamento real negativo $\langle L|\hat{H}|R\rangle = -\Delta/2$ ($\Delta > 0$). Diagonalizar $H = \begin{pmatrix} E_0 & -\Delta/2 \\ -\Delta/2 & E_0 \end{pmatrix}$ fornece $E_+ = E_0 - \Delta/2$ ($|+\rangle$) e $E_- = E_0 + \Delta/2$ ($|-\rangle$), separados por $\Delta E = \Delta$.

## Oscilações coerentes de tunelamento esquerda-direita

Partindo de $|\psi(0)\rangle = |L\rangle = \frac{1}{\sqrt{2}}(|+\rangle + |-\rangle)$ obtém-se $P_L(t) = \cos^2(\Delta t/(2\hbar))$ e $P_R(t) = \sin^2(\Delta t/(2\hbar))$. A transferência completa da esquerda para a direita ocorre no meio-período $t_{\text{flip}} = \pi\hbar/\Delta$.

## Poços duplos assimétricos e mistura com dessintonia

Adicionar uma diferença de energia $\delta = E_R - E_L$ fornece $H = \begin{pmatrix} E_0 - \delta/2 & -\Delta/2 \\ -\Delta/2 & E_0 + \delta/2 \end{pmatrix}$ com autovalores de cruzamento evitado $E_\pm = E_0 \mp \frac{1}{2}\sqrt{\delta^2 + \Delta^2}$ e transferência máxima reduzida $P_{R,\max} = \Delta^2/(\delta^2 + \Delta^2)$.

## Definição

Em $\{|L\rangle, |R\rangle\}$ com $E_0$, dessintonia $\delta \in \mathbb{R}$ e desdobramento por tunelamento $\Delta > 0$ ($\mathrm{J}$ ou $\mathrm{eV}$):
$$H = \begin{pmatrix} E_0 - \delta/2 & -\Delta/2 \\ -\Delta/2 & E_0 + \delta/2 \end{pmatrix}, \qquad E_\pm = E_0 \mp \frac{1}{2}\sqrt{\delta^2 + \Delta^2}.$$
Em $\delta = 0$ partindo de $|L\rangle$: $P_L(t) = \cos^2(\Delta t/(2\hbar))$, $P_R(t) = \sin^2(\Delta t/(2\hbar))$, $t_{\text{flip}} = \pi\hbar/\Delta$ e $T_{\text{tun}} = 2\pi\hbar/\Delta$.

## Dedução

Em $\delta = 0$, $\det(H - E I) = (E_0 - E)^2 - (\Delta/2)^2 = 0$ fornece $E_\pm = E_0 \mp \Delta/2$ e $|\pm\rangle = (|L\rangle \pm |R\rangle)/\sqrt{2}$ ($|+\rangle$ sem nós fica mais baixo). Evoluindo $|L\rangle = (|+\rangle + |-\rangle)/\sqrt{2}$ obtém-se $|\psi(t)\rangle = e^{-i E_0 t/\hbar}[\cos(\frac{\Delta t}{2\hbar})|L\rangle + i\sin(\frac{\Delta t}{2\hbar})|R\rangle]$, resultando em $P_R(t) = \sin^2(\Delta t/(2\hbar))$ com máximo em $t_{\text{flip}} = \pi\hbar/\Delta$.

## Exemplo resolvido

A amônia tem $\Delta = 1.00 \times 10^{-4}\,\mathrm{eV}$ ($\hbar = 6.58 \times 10^{-16}\,\mathrm{eV\cdot s}$). Determine $t_{\text{flip}}$ em $\delta = 0$, além do gap $\Delta E(\delta)$ e $P_{R,\max}$ com dessintonia $\delta = 0.75 \times 10^{-4}\,\mathrm{eV}$.

1. Tempo de inversão: $t_{\text{flip}} = \pi(6.58 \times 10^{-16})/(1.00 \times 10^{-4}) \approx 2.07 \times 10^{-11}\,\mathrm{s} = 20.7\,\mathrm{ps}$. Verificação de unidades: $(\mathrm{eV\cdot s})/\mathrm{eV} = \mathrm{s}$.
2. Gap com dessintonia: $\Delta E = \sqrt{0.75^2 + 1.00^2}\times 10^{-4} = 1.25 \times 10^{-4}\,\mathrm{eV}$.
3. Transferência máxima: $P_{R,\max} = 1.00^2/1.25^2 = 0.64$.

## Casos limites e validade

Quando a largura da barreira $b \to \infty$, $\Delta \propto e^{-\kappa b} \to 0$ desacopla os poços e $t_{\text{flip}} \to \infty$ (estabilizando moléculas quirais). Quando $|\delta| \gg \Delta$, $P_{R,\max} \approx (\Delta/\delta)^2 \to 0$ suprime o tunelamento. A truncagem em dois estados exige $\Delta, |\delta|$ muito abaixo do gap de excitação intrapoço.

### Erro comum

Os estudantes frequentemente confundem o período completo de oscilação $T_{\text{tun}} = 2\pi\hbar/\Delta$ com o tempo de transferência $t_{\text{flip}} = \pi\hbar/\Delta$ ou colocam $|-\rangle$ abaixo de $|+\rangle$. A transferência da esquerda para a direita se completa em meio ciclo e o estado simétrico sem nós $|+\rangle$ é sempre o estado fundamental.

## Conceitos relacionados

Esta aula se baseia em Barreiras de potencial e tunelamento quântico e Poço quadrado finito e paridade de estados ligados.
