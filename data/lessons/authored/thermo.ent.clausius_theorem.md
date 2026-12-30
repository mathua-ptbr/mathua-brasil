# Desigualdade de Clausius e entropia termodinâmica

O teorema de Carnot vale para ciclos que tocam dois reservatórios, mas sistemas reais trocam calor ao longo de uma faixa contínua de temperaturas. Rudolf Clausius generalizou o resultado de Carnot para ciclos arbitrários que interagem com qualquer número de reservatórios térmicos e revelou uma lei de conservação oculta para caminhos reversíveis: a integral de $\delta Q_{\text{rev}}/T$ ao longo de qualquer ciclo fechado se anula. Essa integral independente do caminho define a entropia termodinâmica $S$, transformando a segunda lei qualitativa em uma função de estado quantitativa.

## Soma de Clausius para trocas cíclicas de calor

Para qualquer ciclo fechado no qual um sistema troca calores com sinal $Q_i$ (positivo quando absorvido pelo sistema, negativo quando rejeitado) com reservatórios nas temperaturas de fronteira $T_i$, a **desigualdade de Clausius** afirma que
$$\sum_i \frac{Q_i}{T_i} \le 0, \qquad \oint \frac{\delta Q}{T_b} \le 0.$$
A igualdade vale se e somente se o ciclo for completamente reversível. Uma soma estritamente negativa indica irreversibilidade interna; uma soma positiva viola a segunda lei.

## Variação de entropia reversível ao longo de uma isoterma

Como $\oint \delta Q_{\text{rev}}/T = 0$, a integral $\Delta S = \int_A^B \delta Q_{\text{rev}}/T$ é independente do caminho reversível que liga os estados de equilíbrio $A$ e $B$. Ao longo de uma transferência isotérmica reversível ou de uma mudança de fase em equilíbrio a temperatura constante $T$,
$$\Delta S = \frac{Q_{\text{rev}}}{T} = \frac{m L}{T}.$$

## Variação de entropia de reservatórios e do universo

Para um caminho irreversível de $A$ a $B$, $\Delta S_{\text{sys}} = S(B) - S(A)$ deve ser calculado ao longo de qualquer caminho *reversível* conveniente que ligue $A$ e $B$, enquanto um reservatório a $T_{\text{res}}$ que absorve o calor $-Q$ sofre $\Delta S_{\text{res}} = -Q/T_{\text{res}}$. A variação total de entropia satisfaz
$$\Delta S_{\text{univ}} = \Delta S_{\text{sys}} + \Delta S_{\text{surr}} \ge 0.$$

## Definição

A **entropia termodinâmica** $S$ (unidade SI: $\text{J/K}$; dimensão $\text{M L}^2\text{T}^{-2}\Theta^{-1}$) é a função de estado extensiva definida a menos de uma constante aditiva por $dS = \delta Q_{\text{rev}} / T$. Na desigualdade de Clausius $\oint \delta Q / T_b \le 0$, $T_b$ é a temperatura absoluta ($\text{K}$) do reservatório de fronteira que fornece $\delta Q$ e $\delta Q > 0$ significa que o calor entra no sistema.

## Dedução

Considere um sistema cíclico $X$ que troca pequenas quantidades de calor $\delta Q_i$ com reservatórios a temperaturas $T_i$. Introduza um único reservatório de referência auxiliar a $T_0$ e conecte máquinas de Carnot reversíveis $C_i$ entre $T_0$ e cada $T_i$, de modo que $C_i$ entregue $\delta Q_i$ a $T_i$ (restaurando cada reservatório $T_i$ à variação líquida nula) enquanto retira $\delta Q_{0,i} = (T_0/T_i)\delta Q_i$ de $T_0$. O sistema composto ($X$ mais todos os $C_i$) opera em um ciclo interagindo com apenas um reservatório a $T_0$ e absorve o calor líquido $Q_0 = T_0 \sum_i (\delta Q_i / T_i)$. Pelo enunciado de Kelvin-Planck, um ciclo com um único reservatório não pode produzir trabalho líquido positivo, logo $W_{\text{tot}} = Q_0 \le 0$. Como $T_0 > 0$, dividindo por $T_0$ obtém-se $\sum_i \delta Q_i / T_i \le 0$. Se $X$ for reversível, invertendo o sentido de operação o sinal se inverte, forçando $\oint \delta Q_{\text{rev}}/T = 0$ e provando que $dS = \delta Q_{\text{rev}}/T$ é uma diferencial exata.

## Exemplo resolvido

Um dispositivo cíclico absorve $Q_1 = +1200\text{ J}$ a $T_1 = 600\text{ K}$, absorve $Q_2 = +400\text{ J}$ a $T_2 = 400\text{ K}$ e rejeita $Q_3 = -1050\text{ J}$ a $T_3 = 300\text{ K}$. Calcule a soma de Clausius e classifique o ciclo.

Calcule cada razão com sinal $Q_i / T_i$:
$$\sum_{i=1}^3 \frac{Q_i}{T_i} = \frac{1200\text{ J}}{600\text{ K}} + \frac{400\text{ J}}{400\text{ K}} + \frac{-1050\text{ J}}{300\text{ K}} = 2.0 + 1.0 - 3.5 = -0.5\text{ J/K}.$$
Verificação dimensional: cada termo tem unidades $\text{J/K}$. Como $-0.5\text{ J/K} < 0$, o ciclo satisfaz a desigualdade de Clausius e é fisicamente possível, mas irreversível (com $0.5\text{ J/K}$ de entropia gerada por ciclo).

## Casos limites e validade

Para um ciclo de Carnot reversível com dois reservatórios, $\sum Q_i/T_i = Q_H/T_H - Q_C/T_C = 0$, recuperando a identidade de Carnot. Para um processo adiabático ($\delta Q = 0$), a desigualdade de Clausius implica $\Delta S \ge 0$, com $\Delta S = 0$ estritamente para adiabáticas reversíveis (processos isentrópicos). Observe que $\int \delta Q / T$ só é garantidamente igual a $\Delta S$ ao longo de um caminho reversível; usar o $\delta Q$ real de um processo irreversível subestima $\Delta S$.

### Erro comum

Definir $\Delta S = 0$ para um processo adiabático *irreversível* (como a expansão livre de um gás no vácuo) porque $Q = 0$ confunde $dS = \delta Q_{\text{rev}}/T$ com $\delta Q_{\text{actual}}/T$. Na expansão livre $Q = 0$, mas $\Delta S = nR \ln(V_2/V_1) > 0$.

## Conceitos relacionados

Esta aula se baseia em Ciclo de Carnot e rendimento reversível e Integrais de linha. Ela estabelece a base para Cálculo de entropia para gases ideais e misturas e Identidade termodinâmica fundamental.
