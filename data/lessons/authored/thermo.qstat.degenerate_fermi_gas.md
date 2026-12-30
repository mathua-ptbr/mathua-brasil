# Gás de Fermi degenerado e expansão de Sommerfeld

Como a exclusão de Pauli preenche todos os estados até $\varepsilon_F$, um gás de Fermi 3D a $T = 0$ retém enorme energia cinética e exerce uma enorme **pressão de degenerescência** para fora, mesmo com movimento térmico nulo — sustentando estrelas anãs brancas contra a gravidade e contribuindo para a rigidez dos metais. A baixa temperatura positiva $T \ll T_F$, apenas a pequena fração $\sim T/T_F$ de elétrons próxima à superfície de Fermi pode absorver calor, explicando por que os metais têm uma capacidade térmica eletrônica linear $C_V \propto T$ cerca de cem vezes menor do que a equipartição clássica prevê.

## Energia média do estado fundamental e pressão de degenerescência

Integrando $\varepsilon g(\varepsilon)$ de 0 a $\varepsilon_F$ para férmions 3D não relativísticos ($g(\varepsilon) \propto \varepsilon^{1/2}$) obtém-se a energia interna a $T = 0$ e a pressão de degenerescência ($P = \frac{2}{3}U/V$):
$$U_0 = \frac{3}{5} N \varepsilon_F, \qquad P_0 = \frac{2}{3}\frac{U_0}{V} = \frac{2}{5} n \varepsilon_F \propto \frac{n^{5/3}}{m}.$$

## Módulo de compressibilidade e compressibilidade do gás de Fermi

Como $P_0 \propto V^{-5/3}$, a diferenciação fornece o **módulo de compressibilidade** a temperatura zero:
$$B_0 = -V\left(\frac{\partial P_0}{\partial V}\right)_N = \frac{5}{3} P_0 = \frac{2}{3} n \varepsilon_F.$$
Para férmions ultra-relativísticos ($\varepsilon = pc$), $U_0 = \frac{3}{4}N\varepsilon_F$ e $P_0 = \frac{1}{3}U_0/V = \frac{1}{4}n\varepsilon_F \propto n^{4/3}$, uma equação de estado mais suave que produz o limite de massa de Chandrasekhar.

## Capacidade térmica eletrônica de baixa temperatura de Sommerfeld

Expandindo as integrais de Fermi em potências de $T/T_F \ll 1$ (a **expansão de Sommerfeld**) obtêm-se as correções térmicas dominantes para $\mu(T)$, $U(T)$ e $C_V(T)$:
$$\mu(T) \approx \varepsilon_F\left[1 - \frac{\pi^2}{12}\left(\frac{T}{T_F}\right)^2\right], \qquad C_V \approx \frac{\pi^2}{2} N k_B \frac{T}{T_F} = \frac{\pi^2}{3} g(\varepsilon_F) k_B^2 T.$$

## Definição

A **energia do estado fundamental** $U_0$ ($\text{J}$), a **pressão de degenerescência** $P_0$ ($\text{Pa}$), o **módulo de compressibilidade** $B_0$ ($\text{Pa}$) e a **capacidade térmica eletrônica** $C_V = \gamma_{\text{el}} T$ ($\text{J/K}$, coeficiente de Sommerfeld $\gamma_{\text{el}}$ em $\text{J/K}^2$) descrevem um gás de Fermi ideal 3D de spin $1/2$ para $T \ll T_F = \varepsilon_F/k_B$.

## Dedução

Escreva $g(\varepsilon) = \frac{3N}{2\varepsilon_F^{3/2}}\varepsilon^{1/2}$ (normalizado de modo que $\int_0^{\varepsilon_F} g(\varepsilon)\,d\varepsilon = N$). A $T = 0$,
$$U_0 = \int_0^{\varepsilon_F} \varepsilon g(\varepsilon)\,d\varepsilon = \frac{3N}{2\varepsilon_F^{3/2}}\int_0^{\varepsilon_F} \varepsilon^{3/2}\,d\varepsilon = \frac{3N}{2\varepsilon_F^{3/2}}\cdot\frac{2}{5}\varepsilon_F^{5/2} = \frac{3}{5}N\varepsilon_F.$$
Como $\varepsilon_F \propto V^{-2/3}$, $P_0 = -(\partial U_0/\partial V)_N = \frac{2}{3}(U_0/V) = \frac{2}{5}n\varepsilon_F$. Para $T > 0$ pequeno, a identidade de Sommerfeld $\int_0^\infty H(\varepsilon) f(\varepsilon)\,d\varepsilon \approx \int_0^\mu H(\varepsilon)\,d\varepsilon + \frac{\pi^2}{6}(k_B T)^2 H'(\mu)$ aplicada a $N$ e $U$ fornece $U(T) - U_0 \approx \frac{\pi^2}{4} N k_B T^2 / T_F$, cuja derivada é $C_V = \frac{\pi^2}{2} N k_B (T/T_F)$.

## Exemplo resolvido

Um metal degenerado tem densidade eletrônica $n = 5,0 \times 10^{28}\text{ m}^{-3}$ e energia de Fermi $\varepsilon_F = 5,0\text{ eV} = 8,0 \times 10^{-19}\text{ J}$ ($T_F = 5,8 \times 10^4\text{ K}$). Calcule sua pressão de degenerescência a temperatura zero $P_0$ e o módulo de compressibilidade $B_0$, além da razão $C_V / (\frac{3}{2}Nk_B)$ a $T = 290\text{ K}$ ($T/T_F = 0,0050$).

Calcule $P_0$ e $B_0$:
$$P_0 = \frac{2}{5} n \varepsilon_F = 0,40 \times (5,0 \times 10^{28}\text{ m}^{-3})(8,0 \times 10^{-19}\text{ J}) = 1,60 \times 10^{10}\text{ Pa} = 16,0\text{ GPa},$$
$$B_0 = \frac{5}{3} P_0 = 26,7\text{ GPa}.$$
A razão entre a capacidade térmica eletrônica e o valor clássico $\frac{3}{2}Nk_B$ é
$$\frac{C_V}{\frac{3}{2}Nk_B} = \frac{\pi^2}{3}\frac{T}{T_F} \approx 3,290 \times 0,0050 = 0,0164\text{ (1,64\%)}.$$
Verificação dimensional: $\text{m}^{-3}\cdot\text{J} = \text{Pa}$.

## Casos limites e validade

Quando $T \to 0$, $C_V = \gamma_{\text{el}} T \to 0$ linearmente, satisfazendo a terceira lei enquanto $P_0$ permanece grande e finito. Quando $T \gg T_F$, a série de Sommerfeld diverge e o gás passa suavemente para o comportamento clássico $P = n k_B T$ e $C_V = \frac{3}{2}Nk_B$. Em metais reais, as interações de Coulomb renormalizam a massa do elétron para a massa efetiva $m^*$, preservando a lei linear $C_V \propto T$ (teoria do líquido de Fermi de Landau).

### Erro comum

Usar a fórmula clássica $U = \frac{3}{2}N k_B T$ para os elétrons de condução em um metal a $300\text{ K}$ prevê um calor específico eletrônico quase 100 vezes maior do que o medido experimentalmente. O bloqueio de Pauli suprime $C_V$ por $O(T/T_F)$.

## Conceitos relacionados

Esta aula baseia-se na estatística de Fermi-Dirac e na energia de Fermi.
