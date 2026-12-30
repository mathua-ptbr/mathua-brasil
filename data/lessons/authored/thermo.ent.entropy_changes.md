# Cálculo de entropia para gases ideais e mistura

Como a entropia $S$ é uma função de estado, podemos calcular $\Delta S$ entre quaisquer dois estados de equilíbrio escolhendo o caminho reversível mais simples que os conecta — mesmo que o processo físico real seja uma expansão livre abrupta ou uma mistura irreversível. Integrando $dS = \delta Q_{\text{rev}}/T$ para gases ideais e corpos com capacidade térmica constante, obtemos fórmulas logarítmicas fechadas que governam a mistura química, a equalização térmica e a análise de máquinas térmicas.

## Variação de entropia de gás ideal com temperatura e volume

Para $n$ mols de um gás ideal com capacidades térmicas molares constantes $C_V$ e $C_P = C_V + R$, a variação de entropia entre os estados $(T_1, V_1, P_1)$ e $(T_2, V_2, P_2)$ é
$$\Delta S = n C_V \ln\!\left(\frac{T_2}{T_1}\right) + n R \ln\!\left(\frac{V_2}{V_1}\right) = n C_P \ln\!\left(\frac{T_2}{T_1}\right) - n R \ln\!\left(\frac{P_2}{P_1}\right).$$
Essas equações valem mesmo para processos irreversíveis (como a expansão livre de Joule, em que $T_2 = T_1$ fornece $\Delta S = nR \ln(V_2/V_1) > 0$).

## Integrais de entropia isobárica e isocórica

Para um sólido ou líquido incompressível com capacidade térmica constante $C$ aquecido de $T_1$ até $T_2$,
$$\Delta S = \int_{T_1}^{T_2} \frac{C\,dT}{T} = C \ln\!\left(\frac{T_2}{T_1}\right).$$
Quando dois corpos idênticos de capacidade térmica $C$, inicialmente a $T_1$ e $T_2$, entram em equilíbrio adiabático a $T_f = (T_1 + T_2)/2$, a variação total de entropia é $\Delta S_{\text{tot}} = C \ln[T_f^2 / (T_1 T_2)] \ge 0$ pela desigualdade das médias aritmética e geométrica.

## Entropia de mistura para gases ideais distintos

Quando gases ideais distintos com números de mols $n_1, \dots, n_k$ à mesma $T$ e $P$ iniciais se misturam isotermicamente em um volume combinado $V = \sum V_i$, cada espécie se expande de $V_i$ até $V$ (fração molar $x_i = n_i / n_{\text{tot}} = V_i / V$), produzindo
$$\Delta S_{\text{mix}} = -R \sum_{i=1}^k n_i \ln x_i > 0.$$
Para mols iguais ($n_1 = n_2 = n$, $x_1 = x_2 = 1/2$), $\Delta S_{\text{mix}} = 2nR \ln 2$.

## Definição

A **variação de entropia** $\Delta S = S_2 - S_1$ ($\text{J/K}$; dimensão $\text{M L}^2\text{T}^{-2}\Theta^{-1}$) é calculada por meio de $\int_1^2 \delta Q_{\text{rev}}/T$, com a fração molar $x_i = n_i / \sum_j n_j$ adimensional e $R = 8,314\text{ J/(mol}\cdot\text{K)}$. Convenção de sinais: $\Delta U = Q - W$ com $W = \int P\,dV$.

## Dedução

Partimos da primeira lei para uma etapa reversível de um gás ideal: $\delta Q_{\text{rev}} = dU + P\,dV = n C_V\,dT + (nRT/V)\,dV$. Dividindo por $T$, obtemos a diferencial exata
$$dS = \frac{\delta Q_{\text{rev}}}{T} = n C_V \frac{dT}{T} + n R \frac{dV}{V}.$$
Integrando de $(T_1, V_1)$ até $(T_2, V_2)$ com $C_V$ constante, obtemos imediatamente $\Delta S = n C_V \ln(T_2/T_1) + n R \ln(V_2/V_1)$. Substituindo $V_2/V_1 = (T_2/T_1)(P_1/P_2)$ e $C_V + R = C_P$, transformamos na forma $(T, P)$:
$$\Delta S = n(C_V + R)\ln\!\left(\frac{T_2}{T_1}\right) - nR\ln\!\left(\frac{P_2}{P_1}\right) = n C_P \ln\!\left(\frac{T_2}{T_1}\right) - nR\ln\!\left(\frac{P_2}{P_1}\right).$$

## Exemplo resolvido

Dois mols ($n = 2,0\text{ mol}$) de um gás ideal monoatômico ($C_V = \frac{3}{2}R$) se expandem de $T_1 = 300\text{ K}$, $V_1 = 0,020\text{ m}^3$ até $T_2 = 600\text{ K}$, $V_2 = 0,040\text{ m}^3$. Calcule $\Delta S$ usando $R = 8,314\text{ J/(mol}\cdot\text{K)}$ e $\ln 2 \approx 0,69315$.

Substituindo na fórmula de entropia em $(T, V)$:
$$\Delta S = n C_V \ln\!\left(\frac{600}{300}\right) + n R \ln\!\left(\frac{0,040}{0,020}\right) = n\left(\frac{3}{2}R + R\right)\ln 2 = 2,0 \times \frac{5}{2}(8,314) \times 0,69315 = 28,81\text{ J/K}.$$
Verificação dimensional: $\text{mol}\cdot[\text{J/(mol}\cdot\text{K)}]\cdot 1 = \text{J/K}$. Observe que $P_2/P_1 = (T_2/T_1)(V_1/V_2) = 1$, então a fórmula em $(T, P)$ fornece $n C_P \ln 2 = 2,0 \times \frac{5}{2}R \ln 2 = 28,81\text{ J/K}$, confirmando a independência do caminho.

## Casos limites e validade

Para um processo adiabático reversível, $T_2/T_1 = (V_1/V_2)^{\gamma - 1}$, então $\Delta S = n C_V \ln[(V_1/V_2)^{R/C_V}] + n R \ln(V_2/V_1) = 0$, confirmando o comportamento isentrópico. Para compressão isotérmica ($T_2 = T_1$, $V_2 < V_1$), $\Delta S < 0$ para o gás, enquanto a vizinhança ganha pelo menos $|\Delta S|$. Para gases idênticos separados por uma partição à mesma $T$ e $P$, remover a partição é reversível e produz $\Delta S_{\text{mix}} = 0$ (a resolução do paradoxo de Gibbs exige a indistinguibilidade quântica).

### Erro comum

Aplicar $\Delta S_{\text{mix}} = -R \sum n_i \ln x_i$ a duas câmaras contendo o *mesmo* gás à mesma $T$ e $P$ prevê falsamente entropia de mistura positiva ao remover a barreira. A fórmula de mistura se aplica apenas a espécies distinguíveis (ou a pressões/temperaturas iniciais distintas).

## Conceitos relacionados

Esta aula se baseia na desigualdade de Clausius e entropia termodinâmica e em Capacidades térmicas a volume e pressão constantes. Ela leva diretamente a Produção irreversível de entropia e trabalho perdido, Teorema do calor de Nernst e a terceira lei e Microestados, multiplicidade e entropia de Boltzmann.
