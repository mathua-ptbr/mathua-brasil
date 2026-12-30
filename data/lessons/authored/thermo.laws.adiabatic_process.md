# Processos adiabáticos e relações politrópicas

Quando um gás se expande ou se comprime dentro de um cilindro termicamente isolado — ou tão rapidamente que um calor desprezível tem tempo de atravessar as paredes — o processo é adiabático ($Q = 0$). Sem entrada de calor, cada joule de trabalho de expansão deve ser pago diretamente com a própria energia interna do gás, fazendo sua temperatura cair e sua pressão diminuir mais rapidamente do que ao longo de uma isoterma. As leis politrópicas $PV^n = \text{const}$ generalizam as adiabáticas para abranger cursos reais de motores com troca parcial de calor.

## Escalas adiabáticas de pressão-volume e temperatura-volume

Para um processo adiabático reversível de um gás ideal com índice adiabático constante $\gamma = C_P/C_V$, as variáveis de estado satisfazem três invariantes equivalentes:
$$P_1 V_1^{\gamma} = P_2 V_2^{\gamma}, \qquad T_1 V_1^{\gamma - 1} = T_2 V_2^{\gamma - 1}, \qquad T_1^{\gamma} P_1^{1-\gamma} = T_2^{\gamma} P_2^{1-\gamma}.$$
Como $\gamma > 1$, a inclinação $(\partial P/\partial V)_S = -\gamma P/V$ é mais acentuada por um fator de $\gamma$ do que a inclinação isotérmica $-P/V$ que passa pelo mesmo estado.

## Trabalho adiabático reversível e variação da energia interna

Fazendo $Q = 0$ na primeira lei, obtém-se $W = -\Delta U$. Para um gás ideal com $C_V = R/(\gamma - 1)$ constante,
$$W = -\Delta U = n C_V (T_1 - T_2) = \frac{P_1 V_1 - P_2 V_2}{\gamma - 1}.$$
Durante a expansão ($V_2 > V_1$), $T_2 < T_1$ e $W > 0$; durante a compressão ($V_2 < V_1$), $T_2 > T_1$ e $W < 0$.

## Capacidade térmica molar politrópica

Um **processo politrópico** segue $PV^n = \text{const}$ com expoente politrópico $n$. Seu trabalho de fronteira para $n \neq 1$ é $W = (P_1 V_1 - P_2 V_2)/(n - 1)$, e sua capacidade térmica molar efetiva constante é
$$C_n = C_V + \frac{R}{1 - n}.$$
Fazendo $n = 0$ recupera-se $C_P$, $n = 1$ dá $C_n \to \infty$ (isotérmico), $n = \gamma$ fornece $C_\gamma = 0$ (adiabático) e $n \to \infty$ fornece $C_V$ (isocórico).

## Definição

Um **processo adiabático** satisfaz $Q = 0$ (nenhuma transferência de calor através da fronteira do sistema). Uma curva de gás ideal **adiabática reversível (isentrópica)** obedece $PV^\gamma = \text{const}$, onde $\gamma = C_P/C_V$ é adimensional e $P$ ($\text{Pa}$), $V$ ($\text{m}^3$), $T$ ($\text{K}$) seguem $\Delta U = Q - W$ com $W = \int P\,dV$.

## Dedução

Para um passo adiabático reversível de um gás ideal, $\delta Q = 0$, então a primeira lei fica
$$dU = -P\,dV \implies n C_V\,dT = -\frac{nRT}{V}\,dV.$$
Separando as variáveis e usando $R/C_V = (C_P - C_V)/C_V = \gamma - 1$, obtém-se
$$\frac{dT}{T} = -(\gamma - 1)\frac{dV}{V}.$$
Supondo $\gamma$ constante, integrando do estado 1 ao estado 2, obtém-se $\ln(T_2/T_1) = -(\gamma - 1)\ln(V_2/V_1)$, logo $T V^{\gamma - 1} = \text{const}$. Substituindo $T = PV/(nR)$, chega-se a $PV^\gamma = \text{const}$. Integrando $W = \int_{V_1}^{V_2} C V^{-\gamma}\,dV$ com $C = P_1 V_1^\gamma = P_2 V_2^\gamma$, obtém-se diretamente $W = (P_1 V_1 - P_2 V_2)/(\gamma - 1)$.

## Exemplo resolvido

Um gás ideal monoatômico ($\gamma = 5/3$), inicialmente a $P_1 = 320\text{ kPa}$, $V_1 = 0.010\text{ m}^3$ e $T_1 = 400\text{ K}$, expande-se de forma reversível e adiabática até $V_2 = 0.080\text{ m}^3$ (um aumento de volume de 8 vezes). Determine $T_2$, $P_2$ e $W$.

Primeiro, calcule $(V_1/V_2)^{\gamma - 1} = (1/8)^{2/3} = (1/2)^2 = 1/4$:
$$T_2 = T_1 \left(\frac{V_1}{V_2}\right)^{2/3} = 400\text{ K} \times \frac{1}{4} = 100\text{ K}.$$
Em seguida, calcule $(V_1/V_2)^{\gamma} = (1/8)^{5/3} = 1/32$:
$$P_2 = P_1 \left(\frac{V_1}{V_2}\right)^{5/3} = 320\text{ kPa} \times \frac{1}{32} = 10\text{ kPa}.$$
Por fim, calcule o trabalho adiabático:
$$W = \frac{P_1 V_1 - P_2 V_2}{\gamma - 1} = \frac{(320 \times 10^3)(0.010) - (10 \times 10^3)(0.080)}{5/3 - 1} = \frac{3200 - 800}{2/3} = 3600\text{ J}.$$
Verificação dimensional: $\text{Pa}\cdot\text{m}^3 / 1 = \text{J}$, e $T_2 < T_1$ confirma o resfriamento durante a expansão adiabática.

## Casos limites e validade

Quando $\gamma \to 1$ (um gás com infinitos graus de liberdade internos, de modo que $C_V \gg R$), $T_2 = T_1(V_1/V_2)^{\gamma-1} \to T_1$ e a adiabática se funde com uma isoterma. Para processos adiabáticos irreversíveis, como a expansão livre no vácuo ($Q = 0$, $W = 0$), $PV^\gamma = \text{const}$ falha completamente, pois $T$ permanece constante para um gás ideal enquanto $V$ aumenta. Em temperaturas elevadas, onde os modos vibracionais alteram $C_V(T)$, $\gamma$ varia com $T$ e a equação diferencial deve ser integrada numericamente.

### Erro comum

Aplicar $P_1 V_1^\gamma = P_2 V_2^\gamma$ a um processo adiabático *irreversível* (como a expansão livre de Joule ou a compressão rápida por um pistão pesado solto) fornece o estado final errado. A relação $PV^\gamma = \text{const}$ exige tanto a adiabaticidade ($Q = 0$) quanto a reversibilidade (equilíbrio quase-estático).

## Conceitos relacionados

Esta aula baseia-se em Capacidades térmicas a volume e pressão constantes e em Equações diferenciais separáveis. Ela dá suporte direto ao Ciclo de Carnot e rendimento reversível, aos ciclos termodinâmicos de Otto, Diesel e Brayton e à Dinâmica de gases compressíveis e velocidade do som.
