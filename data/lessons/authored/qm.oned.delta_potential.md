# Poços e barreiras de potencial delta de Dirac

Um potencial delta de Dirac $V(x) = \lambda\delta(x)$ (poço atrativo para $\lambda = -\alpha < 0$; barreira repulsiva para $\lambda = +\alpha > 0$) modela qualquer interação de curto alcance cuja largura é muito menor que o comprimento de onda de de Broglie da partícula. Como $V = 0$ em todos os pontos afastados de $x = 0$, a equação de Schrödinger independente do tempo (ESIT) se reduz a segmentos de partícula livre unidos por uma única condição de salto de inclinação, produzindo um estado ligado único exato, transmissão de espalhamento exata em todas as energias e o modelo de bandas cristalinas de Kronig-Penney, solúvel analiticamente.

## Descontinuidade da derivada através de um pico delta

Integrando a ESIT em $[-\epsilon, +\epsilon]$ quando $\epsilon \to 0^+$, $\psi$ permanece contínua em $x = 0$, enquanto se impõe uma quebra acentuada $\psi'(0^+) - \psi'(0^-) = (2m\lambda/\hbar^2)\psi(0)$.

## Estado ligado único do poço delta atrativo

Para $V(x) = -\alpha\delta(x)$ ($\alpha > 0$), o decaimento normalizável $\psi(x) = \sqrt{\kappa}\,e^{-\kappa|x|}$ obedece a $-2\kappa = -2m\alpha/\hbar^2$, fixando $\kappa = m\alpha/\hbar^2$ de forma única e fornecendo exatamente UM estado ligado em $E_b = -m\alpha^2/(2\hbar^2)$ para qualquer $\alpha > 0$.

## Reflexão e transmissão no espalhamento

Para $E = \hbar^2 k^2/(2m) > 0$, igualando $\psi$ e o salto de inclinação, obtém-se $T = [1 + m\alpha^2/(2\hbar^2 E)]^{-1} = E/(E + |E_b|)$ e $R = |E_b|/(E + |E_b|)$. Como apenas $\alpha^2$ aparece, poços atrativos e barreiras repulsivas de mesma intensidade $|\alpha|$ transmitem de forma idêntica.

## Definição

Para $V(x) = \lambda\delta(x)$ com intensidade $\lambda = \pm\alpha$ (unidade $\mathrm{J\cdot m}$ ou $\mathrm{eV\cdot nm}$, dimensão $M L^3 T^{-2}$),
$$\psi(0^+) = \psi(0^-), \qquad \psi'(0^+) - \psi'(0^-) = \frac{2 m \lambda}{\hbar^2}\psi(0).$$
Para $\lambda = -\alpha < 0$, o estado ligado único tem $\kappa = m\alpha/\hbar^2$ ($\mathrm{m^{-1}}$), $\psi(x) = \sqrt{\kappa}\,e^{-\kappa|x|}$ e $E_b = -m\alpha^2/(2\hbar^2)$. Para $E > 0$ e qualquer sinal de $\lambda = \pm\alpha$:
$$T = \frac{E}{E + |E_b|}, \qquad R = \frac{|E_b|}{E + |E_b|}.$$

## Dedução

Integre $-\frac{\hbar^2}{2m}\psi'' + \lambda\delta(x)\psi = E\psi$ de $-\epsilon$ a $+\epsilon$ e tome $\epsilon \to 0^+$: como $\int_{-\epsilon}^\epsilon E\psi\,\mathrm{d}x \to 0$, obtemos $\psi'(0^+) - \psi'(0^-) = (2m\lambda/\hbar^2)\psi(0)$. Para $\psi = A e^{-\kappa|x|}$ com $\lambda = -\alpha$, $-\kappa A - \kappa A = -(2m\alpha/\hbar^2)A \implies \kappa = m\alpha/\hbar^2$, $E_b = -\hbar^2\kappa^2/(2m) = -m\alpha^2/(2\hbar^2)$ e a normalização $|A|^2/\kappa = 1$ fornece $A = \sqrt{\kappa}$. Para o espalhamento ($e^{ikx} + re^{-ikx}$ à esquerda, $t e^{ikx}$ à direita), $1 + r = t$ e $ik(t - 1 + r) = (2m\lambda/\hbar^2)t$ resultam em $t = [1 + i m\lambda/(\hbar^2 k)]^{-1}$, dando $T = |t|^2 = E/(E + |E_b|)$.

## Exemplo resolvido

Um poço delta atrativo tem $|E_b| = 4.0\,\mathrm{eV}$ e $\kappa = 5.0\,\mathrm{nm^{-1}}$. Encontre $P(|x| \le 0.20\,\mathrm{nm})$ do estado ligado, além de $T$ e $R$ no espalhamento em $E = 12.0\,\mathrm{eV}$.

1. Intervalo ligado ($\kappa a = 1.0$): $P(|x| \le 0.20\,\mathrm{nm}) = 2\kappa\int_0^a e^{-2\kappa x}\,\mathrm{d}x = 1 - e^{-2} \approx 0.8647$.
2. Espalhamento: $T = 12.0/(12.0 + 4.0) = 0.75$ e $R = 1 - T = 0.25$. Verificação de unidades: $\mathrm{eV}/\mathrm{eV}$ é adimensional e $R + T = 1$.

## Casos limites e validade

Para $E \gg |E_b|$, $T \to 1$ e $R \to 0$; quando $E \to 0^+$, $T \to 0$ e $R \to 1$, mesmo para um poço atrativo. Tomando um poço finito de largura $w \to 0$ e profundidade $V_0 \to \infty$ com área fixa $w V_0 = \alpha$, reproduz-se exatamente o poço delta sempre que $k w \ll 1$.

### Erro comum

Os estudantes frequentemente impõem $\psi'(0)$ contínua (forçando $\psi \equiv 0$) ou supõem que um poço delta atrativo transmite $100\%$ para todo $E > 0$. No espalhamento quântico, um poço delta atrativo reflete $R = |E_b|/(E + |E_b|)$ de forma idêntica a uma barreira repulsiva de mesmo $|\alpha|$.

## Conceitos relacionados

Esta aula se baseia em Poço quadrado finito e paridade do estado ligado e Corrente de probabilidade e conservação local.
