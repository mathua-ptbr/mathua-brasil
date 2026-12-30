# Potenciais em degrau, reflexão e transmissão

Quando uma partícula clássica encontra um degrau de potencial abrupto de altura $V_0$, seu resultado é binário: $100\%$ de transmissão se $E > V_0$ e $100\%$ de reflexão se $E < V_0$. As ondas de matéria quânticas se comportam de modo diferente. Mesmo quando $E > V_0$, a descontinuidade abrupta do número de onda provoca reflexão parcial—assim como a luz reflete parcialmente no vidro. Quando $E < V_0$, a reflexão estacionária atinge $100\%$, enquanto a função de onda ainda penetra uma profundidade de pele evanescente $1/\kappa$ no degrau proibido, com uma defasagem mensurável.

## Reflexão e transmissão acima do degrau ($E > V_0$)

Uma onda incidente de energia $E > V_0$ que passa de $V = 0$ ($k_1 = \sqrt{2mE}/\hbar$) para $V = V_0$ ($k_2 = \sqrt{2m(E - V_0)}/\hbar$) obedece a $r = (k_1 - k_2)/(k_1 + k_2)$ e $t = 2 k_1/(k_1 + k_2)$, resultando em $R = (k_1 - k_2)^2/(k_1 + k_2)^2$ e $T = 4 k_1 k_2/(k_1 + k_2)^2$.

## Conservação de fluxo e fator de razão de velocidades

Como a onda transmitida desacelera para $v_2 = \hbar k_2/m$, a probabilidade de transmissão é $T = J_{\text{trans}}/J_{\text{inc}} = (k_2/k_1)|t|^2$, e NÃO $|t|^2$. Multiplicar pela razão de velocidades $k_2/k_1$ garante a conservação exata do fluxo $R + T = 1$.

## Reflexão total abaixo do degrau e penetração evanescente ($E < V_0$)

Para $0 < E < V_0$, a onda decai como $t e^{-\kappa x}$ ($\kappa = \sqrt{2m(V_0 - E)}/\hbar$). O ajuste fornece $r = (k_1 - i\kappa)/(k_1 + i\kappa)$ com $|r|^2 = 1$ ($R = 1, T = 0$), defasagem refletida $\delta = -2\arctan(\kappa/k_1)$ e profundidade de decaimento da probabilidade $1/(2\kappa)$.

## Definição

Para $V(x) = 0$ ($x < 0$) e $V(x) = V_0 > 0$ ($x \ge 0$), com $k_1 = \sqrt{2mE}/\hbar$, $k_2 = \sqrt{2m(E - V_0)}/\hbar$ ($E > V_0$) e $\kappa = \sqrt{2m(V_0 - E)}/\hbar$ ($E < V_0$) em $\mathrm{m^{-1}}$, as probabilidades adimensionais de reflexão e transmissão ($R, T \in [0, 1]$) são
$$R = \left(\frac{k_1 - k_2}{k_1 + k_2}\right)^2, \qquad T = \frac{4 k_1 k_2}{(k_1 + k_2)^2} \quad (E > V_0),$$
e $R = 1$, $T = 0$ para $0 < E < V_0$.

## Dedução

Escreva $\psi = e^{ik_1 x} + r e^{-ik_1 x}$ ($x < 0$) e $\psi = t e^{ik_2 x}$ ($x > 0$). A continuidade de $\psi$ e $\psi'$ em $x = 0$ fornece $1 + r = t$ e $k_1(1 - r) = k_2 t$, cuja solução é
$$r = \frac{k_1 - k_2}{k_1 + k_2}, \qquad t = \frac{2 k_1}{k_1 + k_2}.$$
Usando as correntes de probabilidade $J_{\text{inc}} = \hbar k_1/m$, $J_{\text{refl}} = -(\hbar k_1/m)|r|^2$ e $J_{\text{trans}} = (\hbar k_2/m)|t|^2$, obtém-se $R = |r|^2$ e $T = (k_2/k_1)|t|^2 = 4 k_1 k_2/(k_1 + k_2)^2$. Substituindo $k_2 \to i\kappa$ para $E < V_0$, obtém-se $|r|^2 = 1$ e $J_{\text{trans}} = 0$.

## Exemplo resolvido

Elétrons com $E = 16\,\mathrm{eV}$ incidem sobre um degrau de potencial $V_0 = 12\,\mathrm{eV}$. Determine $k_2/k_1$, $R$ e $T$.

1. Razão dos números de onda: $k_2/k_1 = \sqrt{(16 - 12)/16} = \sqrt{0.25} = 0.50$. Verificação de unidade: adimensional.
2. Reflexão: $R = [(1 - 0.5)/(1 + 0.5)]^2 = (1/3)^2 = 1/9 \approx 0.111$.
3. Transmissão: $T = 4(1)(0.5)/(1.5)^2 = 8/9 \approx 0.889$. Verificação de fluxo: $R + T = 1$.

## Casos limites e validade

Quando $E \gg V_0$, $k_2/k_1 \to 1$, de modo que $R \to 0$ e $T \to 1$ (limite clássico). Quando $E \to V_0^+$, $k_2 \to 0$ fornece $R \to 1$ e $T \to 0$ continuamente. As mesmas fórmulas se aplicam a um degrau descendente ($V_0 < 0$), mostrando reflexão parcial quântica mesmo em uma queda de potencial; rampas suaves de largura $w \gg 1/k_1$ suprimem a reflexão exponencialmente.

### Erro comum

Um erro clássico é definir $T = |t|^2 = 4 k_1^2/(k_1 + k_2)^2$, que ultrapassa 1 sempre que $k_1 > k_2$ e viola a conservação de fluxo. Sempre multiplique $|t|^2$ por $k_2/k_1$ quando os potenciais assintóticos forem diferentes.

## Conceitos relacionados

Esta aula se baseia em Corrente de probabilidade e conservação local e Poço quadrado finito e paridade de estados ligados. Ela leva diretamente a Barreiras de potencial e tunelamento quântico.
