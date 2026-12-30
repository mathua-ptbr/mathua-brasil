# Entalpia e estrangulamento de Joule-Thomson

A maioria das reações químicas de laboratório, transições de fase e dispositivos de fluxo aberto opera a pressão constante em vez de volume constante. Como parte do calor fornecido a pressão constante é usada para empurrar a atmosfera ($P\Delta V$), combinar a energia interna com o termo de trabalho de fluxo $PV$ produz uma função de estado — a entalpia $H$ — cuja variação é igual ao calor diretamente a pressão constante. Igualmente importante, o estrangulamento adiabático em regime estacionário de um gás real através de uma válvula ou plugue poroso conserva a entalpia e sustenta a liquefação industrial de gases.

## Definição de entalpia e calor a pressão constante

A entalpia é definida por $H = U + PV$. Tomando a diferencial, obtém-se $dH = dU + P\,dV + V\,dP$. Usando a primeira lei $dU = \delta Q - P\,dV$ (apenas para trabalho $P\,dV$), obtém-se
$$dH = \delta Q + V\,dP.$$
A pressão constante ($dP = 0$), $\Delta H = Q_P$. Para um gás ideal, $H = U + nRT$ depende apenas da temperatura, de modo que $\Delta H = n C_P \Delta T$ para qualquer processo.

## Variação de temperatura isentálpica de Joule-Thomson

Em uma expansão de Joule-Thomson, o gás flui em regime estacionário através de um plugue poroso termicamente isolado, de alta pressão $P_1$ para pressão mais baixa $P_2$. Como a entalpia é conservada ($H_1 = H_2$), a resposta da temperatura a uma pequena queda de pressão $\Delta P = P_2 - P_1 < 0$ é governada pelo **coeficiente de Joule-Thomson**:
$$\mu_{\text{JT}} = \left(\frac{\partial T}{\partial P}\right)_H, \qquad \Delta T \approx \mu_{\text{JT}}\,\Delta P.$$
Como $\Delta P < 0$, o gás esfria ($\Delta T < 0$) quando $\mu_{\text{JT}} > 0$ e aquece ($\Delta T > 0$) quando $\mu_{\text{JT}} < 0$.

## Coeficiente de Joule-Thomson e temperatura de inversão

Identidades termodinâmicas expressam $\mu_{\text{JT}}$ em termos de derivadas mensuráveis da equação de estado:
$$\mu_{\text{JT}} = \frac{1}{C_P}\left[T\left(\frac{\partial v}{\partial T}\right)_P - v\right].$$
Para um gás de van der Waals de baixa densidade, $v \approx RT/P + b - a/(RT)$, o que fornece
$$\mu_{\text{JT}} \approx \frac{1}{C_P}\left(\frac{2a}{RT} - b\right), \qquad T_{\text{inv}} = \frac{2a}{Rb}.$$
Abaixo da temperatura de inversão $T_{\text{inv}}$, a energia potencial atrativa ganha durante a expansão reduz a energia cinética e esfria o gás; acima de $T_{\text{inv}}$, o trabalho de volume excluído aquece o gás.

## Definição

**Entalpia** é a função de estado extensiva $H = U + PV$ (unidade SI: joule, $\text{J}$; dimensão $\text{M L}^2\text{T}^{-2}$). O **coeficiente de Joule-Thomson** $\mu_{\text{JT}} = (\partial T / \partial P)_H$ tem unidades SI $\text{K/Pa}$ (dimensão $\Theta \text{M}^{-1}\text{L}\text{T}^2$). As convenções de sinal seguem $\Delta U = Q - W$ com $W = \int P\,dV$.

## Dedução

Considere uma porção de gás de volume $V_1$ empurrada para dentro de um plugue poroso isolado por uma pressão a montante constante $P_1$ e emergindo a jusante com volume $V_2$ contra pressão constante $P_2$. O trabalho líquido realizado *pela* porção é $W = P_2 V_2 - P_1 V_1$. Como o plugue é adiabático ($Q = 0$), a primeira lei $\Delta U = Q - W$ fornece
$$U_2 - U_1 = -(P_2 V_2 - P_1 V_1) \implies U_1 + P_1 V_1 = U_2 + P_2 V_2 \implies H_1 = H_2.$$
Agora expanda $dH(T, P) = C_P\,dT + (\partial H/\partial P)_T\,dP = 0$ ao longo de uma isentálpica para obter $\mu_{\text{JT}} = -(\partial H/\partial P)_T / C_P$. Usando a identidade termodinâmica $(\partial H/\partial P)_T = V - T(\partial V/\partial T)_P$ (a partir de $dH = T\,dS + V\,dP$ e da relação de Maxwell $(\partial S/\partial P)_T = -(\partial V/\partial T)_P$), obtém-se imediatamente $\mu_{\text{JT}} = [T(\partial V/\partial T)_P - V]/C_P$.

## Exemplo resolvido

O gás nitrogênio a $T = 300\text{ K}$ tem $C_P = 29.1\text{ J/(mol}\cdot\text{K)}$ e $\mu_{\text{JT}} = 2.50 \times 10^{-6}\text{ K/Pa}$. Ele é estrangulado adiabaticamente de $P_1 = 5.0\text{ MPa}$ para $P_2 = 1.0\text{ MPa}$. Estime $\Delta T$ e calcule a temperatura de inversão de van der Waals usando $a = 0.137\text{ Pa}\cdot\text{m}^6/\text{mol}^2$, $b = 3.87 \times 10^{-5}\text{ m}^3/\text{mol}$ e $R = 8.314\text{ J/(mol}\cdot\text{K)}$.

A variação de pressão é $\Delta P = 1.0\text{ MPa} - 5.0\text{ MPa} = -4.0 \times 10^6\text{ Pa}$, o que fornece
$$\Delta T \approx \mu_{\text{JT}}\,\Delta P = (2.50 \times 10^{-6}\text{ K/Pa})(-4.0 \times 10^6\text{ Pa}) = -10.0\text{ K}.$$
Verificação dimensional: $(\text{K/Pa})\cdot\text{Pa} = \text{K}$, e o sinal negativo confirma o resfriamento. A temperatura de inversão a baixa pressão é
$$T_{\text{inv}} = \frac{2a}{Rb} = \frac{2(0.137)}{8.314 \times 3.87 \times 10^{-5}} = 852\text{ K}.$$
Como $300\text{ K} < 852\text{ K}$, o nitrogênio esfria ao ser estrangulado à temperatura ambiente.

## Casos limites e validade

Para um gás ideal, $v = RT/P$ fornece $T(\partial v/\partial T)_P - v = 0$, de modo que $\mu_{\text{JT}} = 0$ identicamente: um gás ideal não sofre variação de temperatura durante o estrangulamento. A pressões muito altas, em que $v$ se aproxima de $b$, a aproximação de baixa densidade $T_{\text{inv}} = 2a/(Rb)$ deixa de valer e a curva de inversão completa se fecha em um laço no plano $P$-$T$. Além disso, o estrangulamento é intrinsecamente irreversível (a entropia aumenta mesmo que $H$ seja conservada), de modo que $H$ é igual nos extremos, e não constante ao longo de um caminho reversível.

### Erro comum

Supor que o estrangulamento de Joule-Thomson sempre resfria um gás falha drasticamente para o hélio e o hidrogênio à temperatura ambiente: como suas temperaturas de inversão estão abaixo de $300\text{ K}$ ($T_{\text{inv}} \approx 40\text{ K}$ para o He e $202\text{ K}$ para o $\text{H}_2$), estrangulá-los à temperatura ambiente na verdade os *aquece* e exige pré-resfriamento antes da liquefação.

## Conceitos relacionados

Esta aula se baseia em Capacidades térmicas a volume e pressão constantes. Ela leva diretamente à energia livre de Gibbs e ao equilíbrio a T e P constantes e à inclinação de coexistência de Clausius-Clapeyron.
