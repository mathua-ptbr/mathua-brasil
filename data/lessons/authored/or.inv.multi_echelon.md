# Cadeias de suprimento seriais multi-echelon e Clark-Scarf

Uma cadeia de suprimento multi-echelon liga estágios sucessivos de estoque, como fábrica, centro de distribuição central e loja de varejo, em que cada estágio reabastece o próximo com um lead time. Os lead times se somam ao longo da cadeia e a incerteza de demanda dos clientes a jusante se propaga a montante ao longo dos lead times acumulados. A decomposição de Clark-Scarf resolve certos problemas seriais de estoque estocástico transformando as variáveis de estoque de echelon e separando os estágios em um programa dinâmico de estágio único.

## Definição e notação

Considere uma cadeia serial de estágios $1, \dots, m$ com lead times de estágio $L_1, \dots, L_m$ medidos em períodos. O lead time total da cadeia de suprimento, do fornecimento a montante até o cliente final, é a soma
$$L_{\text{tot}} = \sum_{i=1}^m L_i.$$
A taxa de demanda é $d$ unidades por período. O estoque em trânsito (pipeline) carregado entre os estágios ao longo dos lead times $L_1$ e $L_2$ é $d(L_1 + L_2)$. No estágio $i$, o estoque de echelon inclui o estoque local no estágio $i$ e todo o estoque a jusante, enquanto o estoque local inclui apenas o estoque fisicamente naquele estágio.

Para uma cadeia serial de dois estágios com variâncias independentes da taxa de demanda por estágio $v_1$ e $v_2$ e lead times correspondentes $L_1$ e $L_2$, a variância da demanda no lead time de echelon é
$$\operatorname{Var}_L = v_1 L_1 + v_2 L_2,$$
e o estoque de segurança com fator de segurança $z$ é
$$SS = z\sqrt{v_1 L_1 + v_2 L_2}.$$

## Hipóteses e dedução

O modelo serial multi-echelon assume uma cadeia linear de estágios, lead times de estágio determinísticos, demanda estacionária e ausência de restrições de capacidade ou de dimensionamento de lote na versão básica de política base-stock de echelon. Assume que cada estágio pode fazer pedidos ao seu fornecedor a montante e que as informações sobre a demanda a jusante estão disponíveis para a contabilização do estoque de echelon. A decomposição de Clark-Scarf exige uma estrutura de custos separável específica e ausência de restrições de pedidos em lote; com custos fixos de pedido ou limites de capacidade, a decomposição deixa de se aplicar diretamente.

Os lead times se somam ao longo de uma cadeia serial porque um reabastecimento precisa atravessar todos os estágios a montante antes de chegar ao estágio a jusante. Se o estágio 1 leva $L_1$ períodos para reabastecer o estágio 2 e o estágio 2 leva $L_2$ períodos para reabastecer o estágio 3, um pedido disparado no estágio 3 observa um atraso total de reabastecimento de $L_1 + L_2$ ou mais, dependendo de qual estágio detém o gatilho. Em fluxo determinístico, o estoque em trânsito é igual à vazão multiplicada pelo tempo total gasto no pipeline, resultando em $d$ vezes o lead time total pela lei de Little.

A variância da demanda no lead time agrega contribuições independentes de variância entre os estágios. Se o estágio $i$ contribui com variância $v_i$ por período ao longo de $L_i$ períodos de exposição, a variância combinada é a soma $v_i L_i$. O desvio padrão é a raiz quadrada e o estoque de segurança no fator de serviço $z$ é proporcional a esse desvio padrão. Essa agregação é a razão pela qual cadeias longas de múltiplos estágios precisam de buffers maiores, a menos que o compartilhamento de informações ou a postergação reduzam os lead times efetivos.

A transformação de Clark-Scarf define a posição de estoque de echelon em cada estágio como a posição de estoque local mais todo o estoque a jusante e os recebimentos programados. Nas variáveis de echelon, as decisões de pedido se desacoplam em problemas de estoque de estágio único resolvidos de trás para frente, a partir do estágio mais a jusante. Para casos determinísticos e estacionários, os níveis ótimos de base-stock de echelon satisfazem condições de fractil crítico do tipo newsvendor em cada estágio.

## Algoritmo e exemplo resolvido

Para analisar uma cadeia serial, some os lead times dos estágios para obter o lead time total, calcule o estoque em trânsito como a taxa de demanda vezes o lead time, depois agregue as exposições de variância por estágio $v_i L_i$, extraia a raiz quadrada e multiplique pelo fator de segurança. Para a otimização dinâmica completa, transforme para as variáveis de estoque de echelon, resolva o problema de estágio único do estágio mais a jusante e prossiga de trás para frente pelos estágios a montante usando a decomposição de Clark-Scarf.

Exemplo resolvido. Uma cadeia de suprimento serial de três echelons tem lead times de estágio $L_1 = 2$, $L_2 = 3$ e $L_3 = 4$ períodos. O lead time total é
$$L_{\text{tot}} = 2 + 3 + 4 = 9 \text{ períodos}.$$
Com demanda constante $d = 50$ unidades por período, o estoque em trânsito ao longo dos dois primeiros estágios é
$$50 \times (2 + 3) = 50 \times 5 = 250 \text{ unidades}.$$

Para uma cadeia de dois echelons, suponha que as entradas de variância por estágio sejam $v_1 = 10$ com $L_1 = 2$ e $v_2 = 15$ com $L_2 = 3$ e fator de segurança $z = 2$. A variância do lead time é
$$v_1 L_1 + v_2 L_2 = 10 \times 2 + 15 \times 3 = 20 + 45 = 65.$$
O desvio padrão é $\sqrt{65} \approx 8{,}062$, então o estoque de segurança é
$$SS = 2 \times \sqrt{65} \approx 16{,}12 \text{ unidades}.$$

## Contraexemplo

Tratar cada echelon como um sistema de estoque de estágio único independente ignora que a demanda a jusante é atendida a partir do estoque a montante e que os lead times se acumulam. Se cada estágio define o estoque de segurança usando apenas seu próprio lead time local e a variância de demanda local, o estoque de segurança total da cadeia pode ser insuficiente durante picos de demanda correlacionados. Por outro lado, somar estoques de segurança independentes em cada estágio pode gerar excesso de estoque, porque uma unidade de estoque de segurança de echelon em um estágio a montante protege múltiplas posições a jusante em uma cadeia serial.

Uma segunda falha é aplicar a decomposição de Clark-Scarf quando existem custos fixos de pedido nos estágios. A decomposição assume custos de estágio separáveis sem encargos de setup de lote. Com custos fixos de pedido, as políticas base-stock de echelon geralmente não são ótimas e o problema se torna um problema de dimensionamento de lotes multi-echelon.

## Erros comuns

Os estudantes frequentemente somam os desvios padrão dos estágios em vez de agregar as variâncias $v_i L_i$ antes de extrair a raiz quadrada. Desvios padrão não se somam, a menos que as variáveis aleatórias sejam perfeitamente correlacionadas. Outro erro usa apenas o lead time local $L_i$ para um estágio a montante quando a exposição a jusante na verdade abrange o lead time acumulado.

Um erro conceitual frequente confunde estoque em trânsito com estoque de segurança. O estoque em trânsito é o estoque em trânsito igual à taxa de demanda vezes o lead time, enquanto o estoque de segurança é o buffer extra mantido contra a incerteza. Por fim, tratar o custo de manutenção de echelon como igual ao custo de manutenção local distorce os tradeoffs entre estágios; o custo de echelon contabiliza o valor agregado ao longo dos estágios.

## Conceitos relacionados

Cadeias seriais multi-echelon estendem as políticas base-stock e o agrupamento de riscos entre estágios. Elas se conectam ao efeito chicote (bullwhip) porque lead times e previsões amplificam os pedidos a montante, e à simulação de eventos discretos quando as hipóteses exatas de Clark-Scarf falham sob restrições de capacidade ou de lote.
