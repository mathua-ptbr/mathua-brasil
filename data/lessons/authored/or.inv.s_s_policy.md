# Custos fixos de pedido e políticas de estoque (s, S)

Quando fazer um pedido custa um valor fixo independentemente do tamanho do pedido, pedir até um nível-alvo em cada revisão torna-se desperdício. Uma política $(s,S)$ em vez disso espera até que a posição de estoque caia para $s$ ou menos, um ponto de reposição $s$, e então faz um único pedido que eleva a posição de estoque até um nível-alvo $S$. A diferença $S-s$ dá à política um lote-alvo que amortiza o custo fixo de pedido, enquanto $s$ protege contra a demanda durante o lead time.

## Definição e notação

Seja $x$ a posição de estoque atual, igual ao estoque disponível mais o pipeline de pedidos em trânsito menos os pedidos em atraso. Uma política $(s,S)$ tem parâmetros $s < S$ com decisão de pedido
$$q = \begin{cases} S - x, & x < s, \\ 0, & x \ge s. \end{cases}$$
O ponto de reposição é frequentemente escrito $s = dL + ss$, onde $d$ é a demanda por período, $L$ é o lead time e $ss$ é o estoque de segurança. A quantidade média de pedido é aproximadamente $S - s$ em um ciclo de renovação estacionário, e o custo anual de pedido para um tamanho de pedido $Q$ é $KD/Q$, com custo fixo de pedido $K$ e demanda anual $D$.

## Hipóteses e dedução

A política $(s,S)$ estacionária assume que a demanda é estacionária ou bem aproximada por uma distribuição estacionária, que o lead time é fixo, que os custos de manutenção e de falta são conhecidos, que o custo fixo de pedido é $K > 0$ e que não há limite de capacidade em um único pedido. Assume que os pedidos podem ser feitos apenas em épocas de revisão (revisão periódica) ou continuamente, e que a posição de estoque é observável. Com custo fixo de pedido, a política ótima tem no máximo um nível-alvo e um gatilho sob hipóteses padrão de custo convexo.

A fórmula do ponto de reposição decompõe a demanda durante o lead time em sua média $dL$ mais o buffer $ss$. Se $ss = 0$, a posição de estoque atinge $s$ exatamente quando a demanda esperada durante o lead time esgotaria o estoque disponível, de modo que qualquer flutuação de demanda causa risco de falta. Adicionar $ss$ eleva o gatilho para que a demanda esperada durante o lead time seja coberta com margem de segurança.

Para custo fixo de pedido $K$ e demanda anual $D$, o custo anual total de pedido a uma quantidade constante de pedido $Q$ é $K D / Q$. Pedir em lotes maiores reduz o número de pedidos e o custo total de pedido, razão pela qual a diferença $S-s$ deve ser maior quando $K$ é grande. A forma $(s,S)$ equilibra esse custo fixo contra a manutenção do lote resultante e o risco de falta próximo ao gatilho.

## Algoritmo e exemplo resolvido

Para operar a política, em cada revisão calcule a posição de estoque $x$. Se $x \ge s$, não faça nada. Se $x < s$, peça $S - x$ unidades. Para escolher os parâmetros, estime a demanda durante o lead time e o estoque de segurança para definir $s$, depois escolha um tamanho de lote $Q = S - s$ usando a lógica do LEC (EOQ) ou uma busca por programação dinâmica sobre a distribuição de demanda. Aumentar $K$ eleva o $Q$ desejado e amplia $S-s$, enquanto um custo de manutenção maior estreita a diferença.

Exemplo resolvido. Um sistema de estoque usa $s = 80$ e $S = 200$. Uma revisão de demanda encontra posição de estoque $x = 55$. Como $55 < 80$, a política pede
$$q = S - x = 200 - 55 = 145 \text{ unidades}.$$
Se a posição de estoque fosse $x = 95$, a política pediria 0 unidades porque $95 \ge 80$.

Para um cálculo de ponto de reposição, suponha que a demanda seja $d = 20$ unidades por período, o lead time seja $L = 3$ períodos e o estoque de segurança seja $ss = 15$ unidades. Então
$$s = dL + ss = 20 \times 3 + 15 = 75 \text{ unidades}.$$

Para o custo anual de pedido, se o custo fixo de pedido é $K = 120$, a demanda anual é $D = 2400$ e o tamanho do pedido é $Q = 300$, então o custo de pedido é
$$K\frac{D}{Q} = 120 \times \frac{2400}{300} = 120 \times 8 = 960 \text{ por ano}.$$

## Contraexemplo

Uma política $(s,S)$ com $s = S$ tem diferença nula até o nível-alvo. Quando a posição de estoque cai abaixo do único limiar, a política pede apenas o suficiente para retornar ao mesmo limiar, o que se comporta como uma política de nível-alvo (base-stock) e não consegue amortizar o custo fixo de pedido. Por outro lado, um $S$ muito acima de $s$ reduz a frequência de pedidos, mas pode manter estoque cíclico excessivo.

Uma falha comum é aplicar uma política $(s,S)$ estacionária diretamente a uma demanda sazonal ou com forte tendência. Se a demanda dobrar na próxima estação, um $s$ fixo baseado na demanda média torna-se baixo demais nos períodos de pico e alto demais nos períodos lentos. Dimensionamento dinâmico de lotes ou políticas atualizadas por previsão são necessários quando a demanda é não estacionária.

## Erros comuns

Os estudantes frequentemente confundem o ponto de reposição $s$ com o estoque de segurança $ss$. O estoque de segurança é apenas a parcela de buffer $s - dL$; o ponto de reposição em si inclui a demanda esperada durante o lead time. Outro erro usa $S-s$ como ponto de reposição em vez de tamanho aproximado do pedido.

Na decisão de pedido, um erro comum é pedir quando $x = s$ em vez de quando $x < s$, ou pedir $S$ unidades em vez de $S - x$. Por fim, ignorar o lead time em $s$ dispara pedidos tarde demais e causa faltas de estoque mesmo que o estoque disponível possa parecer adequado.

## Conceitos relacionados

A política $(s,S)$ combina a ideia de nível-alvo (base-stock) com um custo fixo de pedido e, portanto, relaciona-se ao dimensionamento de lotes pelo LEC (EOQ). O dimensionamento dinâmico de lotes de Wagner-Whitin trata da demanda determinística variável no tempo com custos de preparação, enquanto as políticas $(Q,R)$ de revisão contínua combinam um ponto de reposição fixo com uma quantidade de pedido fixa.
