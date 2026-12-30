# Dimensionamento dinâmico de lotes e a propriedade de Wagner-Whitin

O dimensionamento dinâmico de lotes planeja a produção ou os pedidos ao longo de um horizonte finito com demanda conhecida e variável no tempo. Cada período com um pedido incorre em um custo fixo de preparação, e as unidades produzidas antecipadamente para atender à demanda posterior incorrem em custo de armazenagem. O programa dinâmico de Wagner-Whitin encontra o cronograma de custo mínimo explorando a propriedade de ordenação com estoque zero, que afirma que um plano ótimo nunca carrega estoque para um período em que um novo pedido é feito.

## Definição e notação

Sejam os períodos $t = 1, \dots, T$ com demandas conhecidas $d_t \ge 0$. O custo de preparação é $K$ por período com produção positiva, o custo de armazenagem é $h$ por unidade por período e não é permitido atraso (backlogging). Seja $x_t$ a produção no período $t$ e $I_t$ o estoque final, com $I_0 = I_T = 0$ e o balanço $I_t = I_{t-1} + x_t - d_t$. O período $t$ incorre em custo de preparação $K$ se $x_t > 0$ e em custo de armazenagem $h I_t$.

A recorrência de Wagner-Whitin calcula o custo mínimo $C(t)$ para atender às demandas nos períodos $1,\dots,t$:
$$C(0) = 0, \qquad C(t) = \min_{1 \le j \le t} \left\{ C(j-1) + K + h \sum_{i=j+1}^{t} (i-j) d_i \right\}.$$
Aqui $j$ é o período de pedido mais recente que cobre a demanda até $t$, e o somatório cobra o custo de armazenagem para cada unidade de demanda $d_i$ mantida do período $j$ até o período $i$.

## Hipóteses e dedução

O modelo assume demandas determinísticas conhecidas, custos de preparação e de armazenagem constantes ao longo dos períodos, ausência de limites de capacidade, ausência de atraso e custo de armazenagem linear proporcional às unidades e ao tempo de armazenagem. A demanda e os custos são não negativos.

A propriedade de ordenação com estoque zero decorre de um argumento de troca. Suponha que ocorra um pedido no período $t$ enquanto o estoque final $I_{t-1} > 0$ proveniente de um pedido anterior. Essas unidades foram produzidas antes e carregadas até o período $t$, de modo que sua produção pode ser deslocada para mais tarde, para o período $t$, sem aumentar o custo de preparação se o período $t$ já tem um pedido, e reduz ou preserva estritamente o custo de armazenagem. O deslocamento continua até que o estoque de entrada em um período de pedido seja zero. Assim, existe um plano ótimo que faz pedidos apenas quando o estoque chega a zero.

Com a ordenação com estoque zero, cada pedido cobre um bloco consecutivo de demanda até o próximo pedido. Se o bloco começa no período $j$ e termina no período $t$, o custo de preparação é $K$ e a demanda no período $i$ é mantida por $i-j$ períodos ao custo $h(i-j)d_i$. Tomar o mínimo sobre os possíveis inícios de bloco $j$ fornece a recorrência. Como o problema residual para os períodos $j,\dots,t$ é independente dos períodos anteriores uma vez que o período $j-1$ termina com estoque zero, vale a subestrutura ótima e o programa dinâmico retorna o ótimo global.

## Algoritmo e exemplo resolvido

Calcule $C(0)=0$ e, para $t = 1, \dots, T$, avalie cada candidato a último período de pedido $j \in \{1,\dots,t\}$, calcule o custo do bloco $K + h\sum_{i=j+1}^{t}(i-j)d_i$, some $C(j-1)$ e armazene o mínimo junto com o $j$ minimizante para a reconstrução da solução. A complexidade é $O(T^2)$ em tempo e $O(T)$ em memória. A reconstrução a partir de $T$ recupera os períodos de pedido.

Exemplo resolvido. Considere três períodos com demandas $d_1 = 10$, $d_2 = 8$, $d_3 = 6$, custo de preparação $K = 100$ e custo de armazenagem $h = 2$ por unidade por período. Os quatro cronogramas possíveis de ordenação com estoque zero incluindo o período 1 são:

- Pedido em todos os períodos: $3 \times 100 = 300$.
- Pedido nos períodos 1 e 2, com o período 2 cobrindo $d_2$ e $d_3$: preparação 200 mais armazenagem $2 \times 6 = 12$, total 212.
- Pedido nos períodos 1 e 3, com o período 1 cobrindo $d_1$ e $d_2$: preparação 200 mais armazenagem $2 \times 8 = 16$, total 216.
- Pedido apenas no período 1, cobrindo toda a demanda: preparação 100 mais armazenagem $2 \times 8 + 2 \times 2 \times 6 = 16 + 24 = 40$, total 140.

O mínimo é 140, então o plano ótimo produz toda a demanda no período 1.

Um único pedido cobrindo os períodos 1 e 2 com preparação $K$ e armazenagem $h$ custa $K + h d_2$. Para $K = 100$, $h = 2$ e $d_2 = 8$, esse plano custa $100 + 16 = 116$.

## Contraexemplo

Uma política lote a lote, que pede exatamente a demanda de cada período, é viável e evita o custo de armazenagem, mas não é geralmente ótima quando os custos de preparação são grandes. No exemplo resolvido, a política lote a lote custa 300, enquanto pedir tudo no período 1 custa 140. Por outro lado, pedir sempre tudo no período 1 também não é sempre ótimo quando o custo de armazenagem é grande em relação ao custo de preparação ou quando a demanda inicial é pequena; o programa dinâmico é necessário para comparar os blocos.

Um cronograma que faz um pedido no período $t$ enquanto carrega estoque positivo viola a propriedade de ordenação com estoque zero. Ele ainda pode ser viável, mas uma troca pode deslocar o excesso de produção anterior para o período $t$ e reduzir o custo de armazenagem sem preparação extra, de modo que tal cronograma é dominado.

## Erros comuns

Os estudantes frequentemente calculam o custo de armazenagem como $h$ vezes a demanda total do bloco uma única vez, em vez de ponderar a demanda de cada período pelo número de períodos em que ela é mantida. A demanda usada no período $i$ é mantida por $i-j$ períodos, então o multiplicador $(i-j)$ pertence ao interior do somatório.

Outro erro trata a propriedade de Wagner-Whitin como a hipótese de que todo plano ótimo tem estoque zero em qualquer período. A propriedade diz que o estoque é zero em um período de pedido, não que o estoque é sempre zero. Os estudantes também esquecem o custo residual $C(j-1)$ e comparam apenas o último bloco, perdendo as interações com decisões de preparação anteriores.

## Conceitos relacionados

O dimensionamento dinâmico de lotes de Wagner-Whitin baseia-se em programação dinâmica e na lógica de custos do lote econômico (EOQ). A propriedade de ordenação com estoque zero conecta-se às políticas $(s,S)$ sob demanda estocástica, enquanto extensões de dimensionamento de lotes com restrições de capacidade ou com atraso exigem variáveis de estado mais ricas.
