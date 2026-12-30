# Políticas de estoque-base com revisão periódica

Uma política de estoque-base com revisão periódica revisa o inventário em intervalos regulares e eleva a posição de estoque a um nível fixo de pedido até quando ela cai abaixo desse nível. A política é ótima para um problema de revisão periódica estocástico de estágio único sem custos fixos de pedido, porque a decisão de cada período é um novo problema do jornaleiro. A posição de estoque, e não apenas o estoque disponível, orienta a decisão de pedido, pois as unidades já no pipeline chegarão antes das revisões futuras.

## Definição e notação

Seja a posição de estoque
$$IP = \text{estoque disponível} + \text{pipeline de pedidos em trânsito} - \text{pedidos em atraso}.$$
Uma política de estoque-base tem um nível fixo de estoque-base $S$ e faz um pedido
$$q = \max(0, S - IP)$$
a cada revisão. Em um cenário determinístico com demanda $d$ por período, prazo de entrega $L$ períodos e intervalo de revisão $R$ períodos, o período de risco abrange $L + R$ períodos e o nível de estoque-base é $S = d(L+R)$. Em um cenário estocástico com média de demanda por período $d$, desvio padrão $\sigma$, prazo de entrega $L$ e fator de segurança $z$, o nível é $S = dL + z\sigma\sqrt{L}$.

## Hipóteses e dedução

A política pressupõe revisão periódica com intervalo fixo, distribuição de demanda conhecida ou demanda determinística, ausência de custo fixo de pedido, ausência de restrição de capacidade no tamanho do pedido e demanda independente e identicamente distribuída entre períodos quando se usa o estoque de segurança com raiz quadrada. O prazo de entrega é determinístico ou a demanda ao longo do prazo de entrega é resumida pela média $dL$ e pelo desvio padrão $\sigma\sqrt{L}$. Os pedidos chegam após o prazo de entrega e a posição de estoque inclui todos os pedidos pendentes.

Sem custo fixo, pedir até $S$ a cada período é ótimo, pois o único trade-off é entre custo de falta e custo de manutenção. Quando a demanda ao longo do prazo de entrega é normalmente distribuída com média $\mu_L = dL$ e desvio padrão $\sigma_L = \sigma\sqrt{L}$, o nível de serviço de ciclo para o estoque-base $S$ é
$$\Pr(D_L \le S) = \Phi\left(\frac{S - \mu_L}{\sigma_L}\right).$$
Escolher $S = \mu_L + z\sigma_L$ define o nível de serviço como $\Phi(z)$. O estoque de segurança é a folga $z\sigma_L$ acima da demanda esperada ao longo do prazo de entrega.

Para demanda determinística, a demanda durante o tempo até o próximo pedido após a chegada do pedido atual é $d(L+R)$, pois uma revisão leva $R$ períodos e a entrega leva $L$ períodos. O nível de pedido até deve cobrir tanto o prazo de entrega quanto o intervalo de revisão para evitar falta de estoque antes da próxima oportunidade de pedir. A quantidade do pedido então simplesmente fecha a lacuna $S - IP$.

## Algoritmo e exemplo resolvido

A cada revisão, observe o estoque disponível, os pedidos no pipeline e os pedidos em atraso, calcule a posição de estoque $IP$, compare-a com $S$ e peça $\max(0,S-IP)$. Para definir $S$ no caso estocástico, estime a média da demanda ao longo do prazo de entrega $dL$ e o desvio padrão $\sigma\sqrt{L}$, escolha um fator de segurança $z$ a partir do nível de serviço desejado e some o estoque de segurança à média. No caso determinístico, multiplique a taxa de demanda pelo prazo de entrega mais o intervalo de revisão.

Exemplo resolvido. Um sistema de revisão periódica tem demanda determinística $d = 40$ unidades por período, prazo de entrega $L = 3$ períodos, desvio padrão da demanda por período $\sigma = 8$ e fator de segurança $z = 2$. Seu nível de estoque-base é
$$S = 40 \times 3 + 2 \times 8 \times \sqrt{3} \approx 120 + 27{,}71 = 147{,}71 \text{ unidades}.$$

Para uma decisão de pedido, suponha que o nível de estoque-base seja $S = 200$. O estoque disponível é de 85 unidades e 60 unidades já estão em pedido no pipeline, sem pedidos em atraso. A posição de estoque é $85 + 60 = 145$, então a quantidade do pedido é
$$q = \max(0, 200 - 145) = 55 \text{ unidades}.$$

Para uma política determinística com $d = 30$, $L = 2$ e $R = 1$, o período de risco é $L + R = 3$ períodos, então $S = 30 \times 3 = 90$ unidades.

## Contraexemplo

Uma política de estoque-base pode ser inadequada quando os custos fixos de pedido são significativos. Se fazer um pedido custa $K = 500$ independentemente da quantidade, pedir uma quantidade pequena $q = S - IP$ toda vez que o estoque cai abaixo de $S$ incorre em custos de preparação repetidos. A política ótima com custo fixo é uma política $(s,S)$ que espera até que a posição de estoque caia a um gatilho inferior $s$ e então pede um lote maior até $S$. Ignorar $K$ e usar o estoque-base pode multiplicar o custo de pedido e aumentar o custo total.

Um segundo contraexemplo é tratar a posição de estoque como apenas o estoque disponível. Se o estoque disponível é 20, o pipeline é 100 e $S = 150$, usar apenas o disponível pediria 130 unidades, levando a posição de estoque real a 250 e criando excesso de estoque evitável quando o pipeline chegar.

## Erros comuns

Um erro comum omite o período de revisão $R$ do período de risco determinístico e define $S = dL$, causando falta de estoque durante o intervalo entre revisões. Outro erro inclui os pedidos do pipeline duas vezes ou omite os pedidos em atraso ao calcular a posição de estoque.

Nas fórmulas estocásticas, os estudantes usam $\sigma$ em vez de $\sigma\sqrt{L}$ para o desvio padrão da demanda ao longo do prazo de entrega, o que ignora a acumulação de variância ao longo de $L$ períodos. Um erro relacionado trata o fator de segurança $z$ como uma probabilidade em vez do quantil da normal padrão correspondente ao nível de serviço de ciclo desejado.

## Conceitos relacionados

As políticas de estoque-base com revisão periódica conectam-se diretamente ao fractil crítico do jornaleiro e às políticas $(Q,R)$ com revisão contínua. Elas são o bloco de construção para cadeias de suprimentos seriais multi-echelon e para modelos de efeito chicote, nos quais a atualização de previsões e o prazo de entrega amplificam os pedidos.
