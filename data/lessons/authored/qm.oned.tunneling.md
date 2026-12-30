# Barreiras de potencial e tunelamento quântico

Quando uma barreira de potencial classicamente proibida de altura $V_0 > E$ tem largura finita $a$, a função de onda evanescente não decai completamente até zero antes de atingir a fronteira distante. Emergindo na região de potencial mais baixo $x > a$, a amplitude sobrevivente volta a oscilar como uma onda viajante transmitida. O tunelamento quântico impulsiona o decaimento alfa radioativo, a fusão nuclear solar, a microscopia de varredura por tunelamento (STM) e os diodos de tunelamento de estado sólido.

## Transmissão exata por barreira retangular ($E < V_0$)

Para altura de barreira $V_0$, largura $a$ e $0 < E < V_0$ com $\kappa = \sqrt{2m(V_0 - E)}/\hbar$, igualando $\psi$ e $\psi'$ em $x = 0$ e $x = a$ obtém-se $T = [1 + \frac{V_0^2}{4 E(V_0 - E)}\sinh^2(\kappa a)]^{-1}$. O crescimento rápido de $\sinh(\kappa a)$ torna o tunelamento extremamente sensível à largura da barreira e à massa da partícula.

## Aproximação exponencial de tunelamento para barreira espessa

Quando $\kappa a \gg 1$, $\sinh(\kappa a) \approx \frac{1}{2}e^{\kappa a}$ fornece $T \approx \frac{16 E(V_0 - E)}{V_0^2}e^{-2\kappa a}$. Alterar a separação de um STM em apenas $0,1\,\mathrm{nm}$ altera a corrente de tunelamento em aproximadamente uma ordem de grandeza.

## Ressonâncias de transmissão acima da barreira ($E > V_0$)

Para $E > V_0$ com número de onda interno $k_2 = \sqrt{2m(E - V_0)}/\hbar$, $T = [1 + \frac{V_0^2}{4 E(E - V_0)}\sin^2(k_2 a)]^{-1}$. Sempre que $k_2 a = n\pi$ ($n \in \mathbb{Z}^+$), as reflexões frontal e traseira se cancelam destrutivamente, resultando em $T = 1$ (ressonância de Ramsauer-Townsend).

## Definição

Para $V(x) = V_0 > 0$ em $[0, a]$ ($a > 0$, unidade $\mathrm{m}$) e 0 no restante, com $\kappa = \sqrt{2m(V_0 - E)}/\hbar$ ($E < V_0$) e $k_2 = \sqrt{2m(E - V_0)}/\hbar$ ($E > V_0$) em $\mathrm{m^{-1}}$, a probabilidade de transmissão adimensional $T \in (0, 1]$ é
$$T = \left[1 + \frac{V_0^2}{4 E(V_0 - E)}\sinh^2(\kappa a)\right]^{-1} \quad (E < V_0),$$
$$T = \left[1 + \frac{V_0^2}{4 E(E - V_0)}\sin^2(k_2 a)\right]^{-1} \quad (E > V_0),$$
com $R = 1 - T$ e limite de barreira espessa $T \approx [16 E(V_0 - E)/V_0^2]e^{-2\kappa a}$.

## Dedução

Para $E < V_0$, escreva $\psi = e^{ikx} + r e^{-ikx}$ ($x < 0$), $C e^{\kappa x} + D e^{-\kappa x}$ ($0 \le x \le a$) e $t e^{ikx}$ ($x > a$). Igualando $\psi$ e $\psi'$ em $x = 0$ e $x = a$ elimina $r, C, D$ para obter
$$\frac{1}{t} = e^{ika}\left[\cosh(\kappa a) + \frac{i(\kappa^2 - k^2)}{2 k\kappa}\sinh(\kappa a)\right].$$
Tomando $|1/t|^2$ com $\cosh^2 = 1 + \sinh^2$ e $1 + (\kappa^2 - k^2)^2/(4k^2\kappa^2) = (\kappa^2 + k^2)^2/(4k^2\kappa^2) = V_0^2/[4E(V_0 - E)]$ obtém-se $T = |t|^2 = [1 + \frac{V_0^2}{4E(V_0 - E)}\sinh^2(\kappa a)]^{-1}$. Substituindo $\kappa \to i k_2$ obtém-se a fórmula para $E > V_0$.

## Exemplo resolvido

Uma partícula ($E = 2,0\,\mathrm{eV}$) encontra uma barreira ($V_0 = 6,0\,\mathrm{eV}$) com opacidade adimensional $\kappa a = 2,0$ ($\sinh 2,0 \approx 3,627$). Calcule o $T$ exato e o $T_{\text{approx}}$ de barreira espessa.

1. Fator de escala: $V_0^2/[4E(V_0 - E)] = 36/[4(2)(4)] = 1,125$ (adimensional).
2. Exato: $T = [1 + 1,125(3,6269)^2]^{-1} = 1/15,798 \approx 0,0633$.
3. Barreira espessa: $T_{\text{approx}} = (32/9)e^{-4,0} \approx (3,556)(0,01832) \approx 0,0651$.

## Casos limites e validade

Quando $a \to 0$ ou $V_0 \to 0$, $T \to 1$. No limiar exato $E \to V_0$, $\sinh(\kappa a)/\kappa \to a$ fornece $T(V_0) = [1 + m V_0 a^2/(2\hbar^2)]^{-1}$ finito. No limite clássico $\hbar \to 0$, $\kappa \to \infty$ leva $T \to 0$ para todo $E < V_0$. Barreiras suaves generalizam $2\kappa a$ para a integral WKB $2\int \kappa(x)\,\mathrm{d}x$.

### Erro comum

Os estudantes frequentemente omitem o fator 2 no expoente e escrevem $T \propto e^{-\kappa a}$. Como a amplitude da função de onda decai como $e^{-\kappa a}$, o fluxo de probabilidade proporcional a $|\psi|^2$ decai como $e^{-2\kappa a}$.

## Conceitos relacionados

Esta aula se baseia em Potenciais degrau, reflexão e transmissão. Ela leva diretamente a Espalhamento unidimensional e matrizes de transferência, Tunelamento em poço duplo e desdobramento de níveis e Aproximação semiclássica WKB e quantização.
