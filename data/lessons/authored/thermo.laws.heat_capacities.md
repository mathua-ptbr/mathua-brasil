# Capacidades térmicas a volume constante e a pressão constante

Adicionar a mesma quantidade de calor a substâncias diferentes produz variações de temperatura muito distintas e, mesmo para uma mesma substância, a variação de temperatura depende de o volume ou a pressão serem mantidos fixos. A capacidade térmica quantifica essa inércia térmica como uma derivada do calor em relação à temperatura que depende do caminho. Para um gás ideal, aquecer a pressão constante sempre exige mais calor por kelvin do que aquecer a volume constante, porque o gás em expansão também realiza trabalho mecânico.

## Transferência de calor isocórica e isobárica

Para $n$ mols de uma substância com capacidades térmicas molares $C_V$ e $C_P$ independentes da temperatura, aquecer a volume constante ($W = 0$) e a pressão constante ($P = \text{const}$) transfere calor
$$Q_V = n C_V \Delta T = \Delta U, \qquad Q_P = n C_P \Delta T.$$
Para um gás ideal, $U$ depende apenas de $T$, de modo que $\Delta U = n C_V \Delta T$ vale para *todo* processo, mesmo quando o volume varia.

## Relação de Mayer e índice adiabático

Para qualquer gás ideal, a diferença entre as capacidades térmicas molares a pressão constante e a volume constante é igual à constante universal dos gases, conhecida como **relação de Mayer**:
$$C_P - C_V = R.$$
O **índice adiabático** adimensional (razão entre as capacidades térmicas) é $\gamma = C_P / C_V > 1$. Combinando essas duas equações, obtém-se
$$C_V = \frac{R}{\gamma - 1}, \qquad C_P = \frac{\gamma R}{\gamma - 1}.$$
À temperatura ambiente, um gás ideal monoatômico tem $C_V = \frac{3}{2}R$, $C_P = \frac{5}{2}R$, $\gamma = 5/3$, enquanto um gás ideal diatômico rígido tem $C_V = \frac{5}{2}R$, $C_P = \frac{7}{2}R$, $\gamma = 7/5$.

## Mistura térmica calorimétrica

Quando dois corpos com capacidades térmicas totais $C_1$ e $C_2$ a temperaturas iniciais $T_1$ e $T_2$ são colocados em contato térmico dentro de um calorímetro adiabático ($Q_{\text{ext}} = 0$, $W = 0$), a conservação de energia exige $C_1(T_f - T_1) + C_2(T_f - T_2) = 0$, o que fornece a média ponderada
$$T_f = \frac{C_1 T_1 + C_2 T_2}{C_1 + C_2}.$$

## Definição

A **capacidade térmica a volume constante** é $C_V^{\text{tot}} = (\partial U/\partial T)_V$ e a **capacidade térmica a pressão constante** é $C_P^{\text{tot}} = (\partial H/\partial T)_P$ (unidade SI: $\text{J/K}$; dimensão $\text{M L}^2\text{T}^{-2}\Theta^{-1}$). Dividindo por $n$, obtêm-se as capacidades térmicas molares $C_V, C_P$ em $\text{J/(mol}\cdot\text{K)}$; dividindo pela massa $m$, obtêm-se os calores específicos $c_V, c_P$ em $\text{J/(kg}\cdot\text{K)}$. Convenção de sinais: $\Delta U = Q - W$ com $W = \int P\,dV$.

## Dedução

Parta da primeira lei $dU = \delta Q - P\,dV$ e trate $U = U(T, V)$ como função de $T$ e $V$:
$$\delta Q = \left(\frac{\partial U}{\partial T}\right)_V dT + \left[\left(\frac{\partial U}{\partial V}\right)_T + P\right] dV.$$
A volume constante ($dV = 0$), $(\delta Q / dT)_V = (\partial U / \partial T)_V = n C_V$. A pressão constante, dividindo por $dT$, obtém-se
$$n C_P = n C_V + \left[\left(\frac{\partial U}{\partial V}\right)_T + P\right]\left(\frac{\partial V}{\partial T}\right)_P.$$
Para um gás ideal, o resultado da expansão livre de Joule fornece $(\partial U / \partial V)_T = 0$ e $PV = nRT$ fornece $(\partial V / \partial T)_P = nR/P$. Substituindo, obtém-se $n C_P = n C_V + P(nR/P) = n C_V + nR$, logo $C_P - C_V = R$.

## Exemplo resolvido

Uma amostra de $n = 3.0\text{ mol}$ de um gás ideal diatômico ($C_V = \frac{5}{2}R$) é aquecida a pressão constante por $\Delta T = 40\text{ K}$, com $R = 8.314\text{ J/(mol}\cdot\text{K)}$. Determine $C_P$, o calor absorvido $Q_P$, a variação de energia interna $\Delta U$ e o trabalho $W$.

Pela relação de Mayer, $C_P = C_V + R = \frac{7}{2}R = 29.099\text{ J/(mol}\cdot\text{K)}$. Assim:
$$Q_P = n C_P \Delta T = 3.0 \times 29.099 \times 40 = 3491.9\text{ J},$$
$$\Delta U = n C_V \Delta T = 3.0 \times (2.5 \times 8.314) \times 40 = 2494.2\text{ J},$$
$$W = Q_P - \Delta U = n R \Delta T = 3.0 \times 8.314 \times 40 = 997.7\text{ J}.$$
Verificação dimensional: $\text{mol}\cdot[\text{J/(mol}\cdot\text{K)}]\cdot\text{K} = \text{J}$, e $2494.2 + 997.7 = 3491.9\text{ J}$ confirma a primeira lei.

## Casos limites e validade

Para líquidos e sólidos incompressíveis, em que a expansão térmica é mínima ($\Delta V \approx 0$), $C_P \approx C_V$ de forma bastante próxima, ao contrário dos gases. Quando $T \to 0\text{ K}$, a mecânica quântica força tanto $C_V \to 0$ quanto $C_P \to 0$, em conformidade com a terceira lei, invalidando a hipótese de capacidade térmica constante. Em temperaturas muito altas, em gases poliatômicos, os modos vibracionais se ativam e $C_V(T)$ cresce em degraus.

### Erro comum

Usar $\Delta U = n C_P \Delta T$ para um processo de gás ideal a pressão constante confunde a variação de entalpia ($Q_P = \Delta H$) com a variação de energia interna. Para um gás ideal, $\Delta U = n C_V \Delta T$ sempre, independentemente de o processo ser isobárico, isocórico ou adiabático.

## Conceitos relacionados

Esta aula se baseia em Calor, energia interna e a primeira lei e Derivadas parciais. Ela se conecta diretamente a Processos adiabáticos e relações politrópicas, Entalpia e estrangulamento de Joule-Thomson, Cálculo de entropia para gases ideais e mistura, Funções de resposta e identidades termodinâmicas e Teorema da equipartição e sua falha quântica.
