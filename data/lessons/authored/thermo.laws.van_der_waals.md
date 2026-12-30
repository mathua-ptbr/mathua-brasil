# Gases reais e a equação de van der Waals

Moléculas reais não são pontos materiais nem completamente sem interação: a curtas distâncias, suas nuvens eletrônicas se repelem fortemente, enquanto a distâncias intermediárias os dipolos induzidos se atraem mutuamente. A equação de van der Waals incorpora ambos os mecanismos microscópicos com duas constantes empíricas, transformando a lei dos gases ideais em um modelo mínimo que captura a compressibilidade não ideal e a condensação líquido-vapor. Ela é qualitativamente precisa em todo o diagrama de fases fluido e quantitativamente precisa em densidades moderadas.

## Correções de volume excluído e de pressão atrativa

Para $n$ mols em um recipiente de volume $V$ à temperatura $T$, a equação de van der Waals é
$$\left(P + a\frac{n^2}{V^2}\right)(V - nb) = nRT, \qquad P = \frac{nRT}{V - nb} - a\frac{n^2}{V^2}.$$
Aqui $b$ (unidades $\text{m}^3/\text{mol}$) leva em conta o volume excluído por mol indisponível aos centros moleculares, e $a$ (unidades $\text{Pa}\cdot\text{m}^6/\text{mol}^2$) mede a intensidade das atrações par a par que puxam as moléculas próximas à parede para o interior, reduzindo a pressão medida em $a(n/V)^2$.

## Fator de compressibilidade e desvio da idealidade

Em termos do volume molar $v = V/n$, o fator de compressibilidade adimensional $Z = Pv/(RT)$ mede o afastamento da idealidade ($Z = 1$ para um gás ideal):
$$Z = \frac{v}{v - b} - \frac{a}{RTv}.$$
Quando $Z < 1$, a atração intermolecular predomina e o gás é mais compressível que um gás ideal; quando $Z > 1$, a repulsão de volume excluído predomina e o gás resiste à compressão mais fortemente que um gás ideal.

## Segundo coeficiente do virial e temperatura de Boyle

Em baixa densidade ($b/v \ll 1$), expandindo $(1 - b/v)^{-1} = 1 + b/v + (b/v)^2 + \cdots$, obtém-se $Z$ na expansão do virial
$$Z = 1 + \frac{B_2(T)}{v} + \frac{b^2}{v^2} + \cdots, \qquad B_2(T) = b - \frac{a}{RT}.$$
A **temperatura de Boyle** $T_B = a/(Rb)$ é a única temperatura em que $B_2(T_B) = 0$, fazendo com que atração e repulsão se cancelem em primeira ordem na densidade.

## Definição

A **equação de estado de van der Waals** é $(P + a/v^2)(v - b) = RT$, em que $P$ é a pressão ($\text{Pa}$), $v = V/n$ é o volume molar ($\text{m}^3/\text{mol}$), $T$ é a temperatura absoluta ($\text{K}$), $a$ tem unidades SI $\text{J}\cdot\text{m}^3/\text{mol}^2$ (dimensão $\text{M L}^5\text{T}^{-2}\text{N}^{-2}$) e $b$ tem unidades SI $\text{m}^3/\text{mol}$ (dimensão $\text{L}^3\text{N}^{-1}$). A convenção de sinal para o trabalho permanece $W = \int P\,dV$.

## Dedução

Considere um gás de esferas rígidas de diâmetro $d$ com atração fraca de longo alcance. Para qualquer par de esferas em colisão, o centro de uma não pode se aproximar a uma distância menor que $d$ do centro da outra, excluindo uma esfera de volume $\frac{4}{3}\pi d^3 = 8 v_{\text{mol}}$ por par, ou $4 v_{\text{mol}}$ por molécula. Multiplicando por $N_A$, obtém-se $b = 4 N_A v_{\text{mol}}$, substituindo $V$ pelo volume livre $V - nb$. Em seguida, uma molécula próxima à parede do recipiente experimenta uma força atrativa resultante dirigida para o interior, proporcional à densidade numérica do volume $n/V$. Como o fluxo de moléculas que atingem a parede também é proporcional a $n/V$, a transferência de momento por unidade de área e de tempo diminui de uma quantidade proporcional a $(n/V)^2$, escrita $a(n/V)^2$. Combinando ambos os ajustes em $P_{\text{cin}} V_{\text{livre}} = nRT$, obtém-se $(P + a n^2 / V^2)(V - nb) = nRT$.

## Exemplo resolvido

Um mol de $\text{CO}_2$ ($a = 0,364\text{ Pa}\cdot\text{m}^6/\text{mol}^2$, $b = 4,27 \times 10^{-5}\text{ m}^3/\text{mol}$) ocupa $v = 1,00 \times 10^{-3}\text{ m}^3/\text{mol}$ a $T = 300\text{ K}$ ($R = 8,314\text{ J/(mol}\cdot\text{K)}$). Calcule sua pressão $P$ e a temperatura de Boyle $T_B$.

Primeiro calcule o volume molar livre $v - b = (1,00 - 0,0427) \times 10^{-3} = 9,573 \times 10^{-4}\text{ m}^3/\text{mol}$. Então
$$P = \frac{8,314 \times 300}{9,573 \times 10^{-4}} - \frac{0,364}{(1,00 \times 10^{-3})^2} = 2,605 \times 10^6\text{ Pa} - 0,364 \times 10^6\text{ Pa} = 2,241\text{ MPa}.$$
A previsão do gás ideal seria $2,494\text{ MPa}$, portanto a atração reduz a pressão ($Z = 0,899 < 1$). A temperatura de Boyle é
$$T_B = \frac{a}{Rb} = \frac{0,364}{8,314 \times 4,27 \times 10^{-5}} = 1025\text{ K}.$$
Verificação dimensional: $(\text{Pa}\cdot\text{m}^6/\text{mol}^2) / [(\text{J/(mol}\cdot\text{K)})(\text{m}^3/\text{mol})] = \text{K}$, pois $\text{Pa}\cdot\text{m}^3 = \text{J}$.

## Casos limites e validade

No limite diluído $v \gg b$ e $a/(vRT) \ll 1$, ambos os termos de correção se anulam e a equação se reduz suavemente a $Pv = RT$ com $Z \to 1$. No limite de alta temperatura $T \gg T_B$, a atração se torna desprezível em relação à energia térmica e $Z \approx 1 + b/v > 1$. Abaixo da temperatura crítica $T_c = 8a/(27Rb)$, a isoterma de van der Waals desenvolve uma instabilidade mecânica não física ($\partial P/\partial v > 0$) que deve ser substituída por uma linha de coexistência horizontal a pressão constante por meio da construção de Maxwell.

### Erro comum

Os estudantes frequentemente esquecem de converter $a$ e $b$ de tabelas em litro-atmosfera para unidades SI ($\text{m}^3$ e $\text{Pa}$), causando erros de fator $10^3$ ou $10^6$ na subtração da pressão. Verifique sempre se $RT/(v - b)$ e $a/v^2$ têm unidades de pressão idênticas antes de subtrair.

## Conceitos relacionados

Esta aula se baseia na Equação de estado do gás ideal. Ela prepara o terreno para Diagramas de fases, pontos críticos e construção de Maxwell.
