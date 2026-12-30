# Equação de estado do gás ideal

Quando um gás é suficientemente diluído e quente, de modo que as moléculas passam quase todo o tempo se movendo livremente entre colisões breves, sua pressão, volume e temperatura macroscópicos obedecem a uma relação universal independente da espécie molecular. A equação de estado do gás ideal liga observáveis mecânicos diretamente ao equilíbrio térmico e fornece o modelo de referência para ciclos termodinâmicos e teoria cinética. Ela é válida com precisão sempre que o espaçamento intermolecular médio excede em muito o diâmetro molecular e a energia térmica excede em muito a atração intermolecular.

## Relação de estado macroscópica do gás ideal

Para $n$ mols de um gás ideal ocupando volume $V$ à pressão $P$ e temperatura absoluta $T$, os estados de equilíbrio satisfazem
$$PV = nRT,$$
onde $R = 8,314\text{ J/(mol}\cdot\text{K)}$ é a constante universal dos gases por mol. Como $P$ e $T$ são intensivas, enquanto $V$ e $n$ são extensivas, a equação pode ser escrita na forma molar intensiva $Pv = RT$ com volume molar $v = V/n$.

## Lei combinada dos gases entre transições de estado

Para uma amostra fechada com número de mols $n$ constante, o produto $PV/T = nR$ permanece constante entre quaisquer dois estados de equilíbrio 1 e 2:
$$\frac{P_1 V_1}{T_1} = \frac{P_2 V_2}{T_2}.$$
Manter $T$ fixo recupera a lei de Boyle ($P_1 V_1 = P_2 V_2$); manter $P$ fixo recupera a lei de Charles ($V_1/T_1 = V_2/T_2$); manter $V$ fixo recupera a lei de Gay-Lussac ($P_1/T_1 = P_2/T_2$).

## Densidade numérica molecular e pressão parcial

Escrevendo $n = N / N_A$ com a constante de Avogadro $N_A = 6,022 \times 10^{23}\text{ mol}^{-1}$ e a constante de Boltzmann $k_B = R / N_A = 1,381 \times 10^{-23}\text{ J/K}$, obtém-se
$$P = \frac{N}{V} k_B T = n_{\text{num}} k_B T,$$
onde $n_{\text{num}} = N/V$ é a densidade numérica. Para uma mistura de gases ideais que não interagem no mesmo volume $V$ à temperatura $T$, cada espécie exerce sua pressão parcial $P_i = n_i R T / V$ e a lei de Dalton fornece $P_{\text{tot}} = \sum_i P_i = (\sum_i n_i) R T / V$.

## Definição

Um **gás ideal** é um fluido termodinâmico cujas variáveis de estado de equilíbrio obedecem a $PV = nRT$ e cuja energia interna depende apenas da temperatura. Aqui $P$ é a pressão ($\text{Pa} = \text{N/m}^2$, dimensão $\text{M L}^{-1}\text{T}^{-2}$), $V$ é o volume ($\text{m}^3$, $\text{L}^3$), $n$ é a quantidade de substância ($\text{mol}$, $\text{N}$) e $T$ é a temperatura absoluta ($\text{K}$, $\Theta$). O trabalho termodinâmico segue $W = \int P\,dV$ e $\Delta U = Q - W$.

## Dedução

Experimentos empíricos a baixa pressão mostram três leis de proporcionalidade parciais para $n$ fixo: a $T$ constante, $P \propto V^{-1}$ (Boyle); a $P$ constante, $V \propto T$ (Charles); com $T$ e $P$ fixos, $V \propto n$ (Avogadro). Tomando a diferencial total de $V(T, P, n)$, obtém-se
$$dV = \left(\frac{\partial V}{\partial T}\right)_{P,n} dT + \left(\frac{\partial V}{\partial P}\right)_{T,n} dP + \left(\frac{\partial V}{\partial n}\right)_{T,P} dn = \frac{V}{T}dT - \frac{V}{P}dP + \frac{V}{n}dn.$$
Dividindo por $V$, obtém-se $d(\ln V) = d(\ln T) - d(\ln P) + d(\ln n)$, que integra para $PV/(nT) = \text{const}$. Medir essa constante no limite de pressão nula fornece o valor universal $R$ para todos os gases.

## Exemplo resolvido

Um cilindro rígido selado de volume $V = 0,040\text{ m}^3$ contém $n = 2,0\text{ mol}$ de gás nitrogênio a $T = 300\text{ K}$. Encontre a pressão do gás usando $R = 8,314\text{ J/(mol}\cdot\text{K)}$.

Reorganize $PV = nRT$ para isolar $P$:
$$P = \frac{nRT}{V} = \frac{(2,0\text{ mol})(8,314\text{ J/(mol}\cdot\text{K)})(300\text{ K})}{0,040\text{ m}^3} = \frac{4988,4\text{ J}}{0,040\text{ m}^3} = 1,247 \times 10^5\text{ Pa} = 124,7\text{ kPa}.$$
Verificação dimensional: $\text{mol} \cdot [\text{J/(mol}\cdot\text{K)}] \cdot \text{K} / \text{m}^3 = \text{J/m}^3 = (\text{N}\cdot\text{m})/\text{m}^3 = \text{N/m}^2 = \text{Pa}$.

## Casos limites e validade

No limite diluído de alta temperatura ($v \to \infty$ e $T \to \infty$), o espaçamento intermolecular cresce e a energia cinética domina os potenciais atrativos, de modo que todo gás real se aproxima assintoticamente de $PV = nRT$. Em alta densidade ou próximo da temperatura de condensação ($T \to T_c$), o volume molecular finito e as forças atrativas causam desvios mensuráveis capturados pela equação de van der Waals. Em temperaturas ultrabaixas, onde o comprimento de onda térmico de de Broglie se torna comparável ao espaçamento entre partículas, a estatística quântica substitui a lei clássica do gás ideal.

### Erro comum

Usar temperaturas em Celsius em $PV = nRT$ ou em $P_1 V_1 / T_1 = P_2 V_2 / T_2$ produz resultados sem sentido, incluindo divisão por zero a $0^{\circ}\text{C}$ e pressões negativas abaixo do ponto de congelamento. Converta sempre as temperaturas para kelvins antes de multiplicar ou tomar razões.

## Conceitos relacionados

Esta aula se apoia em Equilíbrio térmico e lei zero e Análise dimensional e escala física. Ela leva diretamente a Gases reais e a equação de van der Waals, Trabalho quase-estático e diagramas indicadores, Processos isotérmicos e trabalho reversível e Teoria cinética da pressão e temperatura do gás ideal.
