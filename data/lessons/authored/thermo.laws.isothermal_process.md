# Processos isotérmicos e trabalho reversível

Quando um gás se expande ou se comprime lentamente enquanto permanece em contato diatérmico contínuo com um grande reservatório térmico a temperatura fixa $T$, o calor flui através das paredes rápido o suficiente para manter a temperatura do gás constante. Como um gás ideal armazena energia interna unicamente no movimento térmico, sua energia interna não varia ao longo de uma isoterma: cada joule de trabalho realizado durante a expansão deve ser fornecido imediatamente como calor pelo reservatório. Esse processo forma dois dos quatro trechos do ciclo de Carnot reversível.

## Relação de Boyle ao longo de uma isoterma

Mantendo a temperatura $T$ e o número de mols $n$ constantes em $PV = nRT$, obtém-se uma hipérbole no plano $P$-$V$:
$$P_1 V_1 = P_2 V_2 = nRT.$$
Como $U = U(T)$ para um gás ideal, $\Delta U = 0$ ao longo de qualquer transição isotérmica entre estados de equilíbrio à temperatura $T$.

## Trabalho e calor isotérmicos reversíveis

Integrando $P(V) = nRT/V$ ao longo de uma isoterma quase estática de $V_1$ a $V_2$, obtém-se o trabalho reversível realizado pelo gás:
$$W = \int_{V_1}^{V_2} \frac{nRT}{V}\,dV = nRT \ln\!\left(\frac{V_2}{V_1}\right) = nRT \ln\!\left(\frac{P_1}{P_2}\right).$$
Pela primeira lei ($\Delta U = Q - W = 0$), o calor absorvido do reservatório é igual ao trabalho realizado: $Q = W$. A expansão ($V_2 > V_1$) dá $W = Q > 0$; a compressão ($V_2 < V_1$) dá $W = Q < 0$.

## Módulo de compressibilidade isotrópica e compressibilidade

A rigidez de um fluido à compressão a temperatura constante é medida pelo **módulo de compressibilidade isotrópica** $B_T$ e por seu inverso, a **compressibilidade isotérmica** $\kappa_T$:
$$B_T = -V\left(\frac{\partial P}{\partial V}\right)_T, \qquad \kappa_T = \frac{1}{B_T} = -\frac{1}{V}\left(\frac{\partial V}{\partial P}\right)_T.$$
Para um gás ideal, derivando $P = nRT/V$, obtém-se $B_T = P$ e $\kappa_T = 1/P$.

## Definição

Um **processo isotérmico** é uma transformação termodinâmica realizada a temperatura constante $T$ ($\text{K}$). Para um caminho isotérmico quase estático, o trabalho mecânico é $W = \int P\,dV$ ($\text{J}$), a compressibilidade isotérmica $\kappa_T$ tem unidades do SI $\text{Pa}^{-1}$ (dimensão $\text{M}^{-1}\text{L}\text{T}^2$) e o módulo de compressibilidade $B_T$ tem unidades do SI $\text{Pa}$. A primeira lei permanece $\Delta U = Q - W$.

## Dedução

Ao longo de uma isoterma reversível de um gás ideal, $T$ é constante e $P(V) = nRT / V$ em todos os pontos do caminho. Substituindo na integral do trabalho de fronteira, obtém-se
$$W = \int_{V_1}^{V_2} P\,dV = nRT \int_{V_1}^{V_2} \frac{dV}{V} = nRT \left[\ln V\right]_{V_1}^{V_2} = nRT \ln\!\left(\frac{V_2}{V_1}\right).$$
Como $P_1 V_1 = P_2 V_2$, podemos substituir $V_2/V_1$ por $P_1/P_2$. Por fim, como $dU = n C_V\,dT = 0$ para um gás ideal a $T$ constante, a primeira lei $dU = \delta Q - \delta W$ reduz-se a $\delta Q = \delta W$, integrando para $Q = W$.

## Exemplo resolvido

Dois mols ($n = 2,0\text{ mol}$) de um gás ideal a $T = 300\text{ K}$ se expandem de forma reversível e isotérmica de $V_1 = 0,010\text{ m}^3$ até $V_2 = 0,020\text{ m}^3$. Usando $R = 8,314\text{ J/(mol}\cdot\text{K)}$ e $\ln 2 \approx 0,69315$, determine $W$ e $Q$.

Substitua diretamente na fórmula do trabalho isotérmico:
$$W = nRT\ln\!\left(\frac{V_2}{V_1}\right) = (2,0\text{ mol})(8,314\text{ J/(mol}\cdot\text{K)})(300\text{ K})\ln 2 = 4988,4 \times 0,69315 = 3457,7\text{ J}.$$
Como $\Delta U = 0$, o calor absorvido do reservatório térmico é $Q = W = 3457,7\text{ J}$. Verificação dimensional: $\text{mol}\cdot[\text{J/(mol}\cdot\text{K)}]\cdot\text{K} = \text{J}$ e $\ln(V_2/V_1)$ é adimensional.

## Casos limites e validade

No limite de pequena expansão $\Delta V = V_2 - V_1 \ll V_1$, $\ln(1 + \Delta V / V_1) \approx \Delta V / V_1$, de modo que $W \approx (nRT/V_1)\Delta V = P_1 \Delta V$, coincidindo suavemente com o trabalho a pressão constante. No limite oposto de compressão rápida, o calor não consegue atravessar as paredes do recipiente rápido o suficiente para manter $T$ fixa, de modo que o processo se torna quase adiabático em vez de isotérmico. Para gases não ideais (reais), $(\partial U/\partial V)_T \neq 0$, de modo que $\Delta U \neq 0$ mesmo a $T$ constante e $Q \neq W$.

### Erro comum

Usar o logaritmo de base 10 $\log_{10}(V_2/V_1)$ em vez do logaritmo natural $\ln(V_2/V_1)$ subestima o trabalho isotérmico por um fator de $\ln 10 \approx 2,303$. Outro erro frequente é supor $\Delta U = 0$ durante uma mudança de fase isotérmica (como a ebulição da água), em que o calor latente altera a energia potencial microscópica a $T$ constante.

## Conceitos relacionados

Esta aula se baseia em Calor, energia interna e a primeira lei e Equação de estado do gás ideal. Ela é essencial para o ciclo de Carnot e o rendimento reversível.
