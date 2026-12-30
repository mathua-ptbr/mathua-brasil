# Corrente de probabilidade e conservação local

A normalização global $\int_{-\infty}^\infty |\psi(x,t)|^2\,\mathrm{d}x = 1$ garante que uma partícula nunca desaparece, mas a mecânica quântica impõe uma lei de conservação local ainda mais restrita: a probabilidade flui continuamente através das fronteiras em vez de se teletransportar. Exatamente como a densidade de carga elétrica e a densidade de corrente no eletromagnetismo, a densidade de probabilidade quântica $\rho = |\psi|^2$ e a corrente de probabilidade $J$ obedecem à equação da continuidade $\partial\rho/\partial t + \partial J/\partial x = 0$. Em problemas de espalhamento, $J$ define os fluxos incidente, refletido e transmitido, fixando as probabilidades de reflexão e transmissão $R$ e $T$.

## Equação da continuidade quântica

Integrando $\partial\rho/\partial t + \partial J/\partial x = 0$ sobre $[a, b]$ obtém-se $\frac{\mathrm{d}}{\mathrm{d}t}\int_a^b \rho\,\mathrm{d}x = J(a,t) - J(b,t)$: a probabilidade se acumula dentro de um intervalo à taxa de influxo líquido através de suas extremidades.

## Corrente de probabilidade para ondas planas e superposições

Uma onda plana que se move para a direita $\psi = A e^{ikx}$ carrega corrente $J = (\hbar k/m)|A|^2 = v|A|^2$. Para ondas contra-propagantes $\psi = A e^{ikx} + B e^{-ikx}$, os termos cruzados se cancelam e resultam em $J = (\hbar k/m)(|A|^2 - |B|^2)$.

## Gradientes de fase e corrente nula de ondas estacionárias

Escrevendo $\psi = R e^{iS/\hbar}$ ($R = \sqrt{\rho}$ real e fase $S/\hbar$) obtém-se $J = (\rho/m)\,\partial S/\partial x$. Assim, a probabilidade flui exclusivamente onde a fase varia no espaço; todo estado ligado real ou onda estacionária pura carrega $J = 0$.

## Definição

Para massa $m > 0$ ($\mathrm{kg}$), função de onda $\psi(x,t)$ ($\mathrm{m^{-1/2}}$) e $\rho = |\psi|^2$ ($\mathrm{m^{-1}}$), a corrente de probabilidade unidimensional (unidade SI $\mathrm{s^{-1}}$, dimensão $T^{-1}$; positiva para fluxo em $+x$) é
$$J(x,t) = \frac{\hbar}{2 m i}\left(\psi^*\frac{\partial\psi}{\partial x} - \psi\frac{\partial\psi^*}{\partial x}\right) = \frac{\hbar}{m}\,\mathrm{Im}\!\left(\psi^*\frac{\partial\psi}{\partial x}\right), \qquad \frac{\partial\rho}{\partial t} + \frac{\partial J}{\partial x} = 0.$$

## Dedução

Multiplique $i\hbar\,\partial_t\psi = -\frac{\hbar^2}{2m}\partial_x^2\psi + V\psi$ por $\psi^*$, subtraia $\psi$ vezes seu conjugado (cancelando o termo real $V\psi^*\psi$) e divida por $i\hbar$:
$$\frac{\partial\rho}{\partial t} = \frac{i\hbar}{2m}(\psi^*\psi_{xx} - \psi\psi_{xx}^*) = -\frac{\partial}{\partial x}\left[\frac{\hbar}{2mi}(\psi^*\psi_x - \psi\psi_x^*)\right] = -\frac{\partial J}{\partial x}.$$

## Exemplo resolvido

Um feixe de partículas com $\hbar k/m = 4,0 \times 10^5\,\mathrm{m/s}$ tem $\psi(x) = 5,0\,e^{ikx} + 3,0\,e^{-ikx}$ (amplitudes em $\mathrm{m^{-1/2}}$). Encontre $J_{\text{inc}}$, $J_{\text{refl}}$, $J_{\text{net}}$ e $R$.

1. Fluxo incidente: $J_{\text{inc}} = (4,0 \times 10^5)(25) = 1,00 \times 10^7\,\mathrm{s^{-1}}$. Verificação de unidades: $(\mathrm{m/s})(\mathrm{m^{-1}}) = \mathrm{s^{-1}}$.
2. Fluxo refletido: $J_{\text{refl}} = -(4,0 \times 10^5)(9) = -3,60 \times 10^6\,\mathrm{s^{-1}}$.
3. Fluxo líquido e reflexão: $J_{\text{net}} = 6,40 \times 10^6\,\mathrm{s^{-1}}$ e $R = |B|^2/|A|^2 = 9/25 = 0,36$.

## Casos limites e validade

Em qualquer estado estacionário, $\partial\rho/\partial t = 0$ força $J$ espacialmente uniforme, garantindo $R + T = 1$ através de barreiras arbitrárias. Uma única exponencial real $C e^{-\kappa x}$ tem $J = 0$, enquanto uma soma complexa $C e^{-\kappa x} + D e^{\kappa x}$ dentro de uma barreira finita carrega fluxo de tunelamento não nulo $J = (2\hbar\kappa/m)\,\mathrm{Im}(C^* D)$. Com potencial vetorial magnético $\mathbf{A}$, a invariância de gauge adiciona um termo $-q\mathbf{A}/m$ a $\mathbf{J}$.

### Erro comum

Estudantes frequentemente afirmam que $J = 0$ dentro de uma barreira de tunelamento porque cada exponencial real $e^{\pm\kappa x}$ tem corrente nula. Dentro de uma barreira finita, ambos os termos aparecem com amplitudes complexas cujo termo cruzado carrega exatamente o fluxo de probabilidade transmitido.

## Conceitos relacionados

Esta aula se baseia em Equação de Schrödinger dependente do tempo e Densidade de corrente elétrica e continuidade de carga. Ela leva diretamente a Potenciais degrau, reflexão e transmissão e Poços e barreiras de função delta.
