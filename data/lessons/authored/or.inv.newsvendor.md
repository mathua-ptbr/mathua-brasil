# Modelo do jornaleiro de período único e fractil crítico

O modelo do jornaleiro decide quantas unidades de um item perecível ou de estação única pedir antes de observar a demanda aleatória. Pedir de menos deixa de ganhar vendas lucrativas, enquanto pedir demais deixa unidades não vendidas que valem apenas o valor de recuperação. A quantidade ótima de pedido é a menor quantidade cuja probabilidade acumulada de demanda atinge o fractil crítico do custo de falta em relação ao custo total de descompasso marginal.

## Definição e notação

Um único período de venda tem demanda aleatória $D$ com distribuição conhecida e função de distribuição acumulada $F$. O vendedor pede $Q$ unidades antes de a demanda se realizar, a um custo unitário $c$. Cada unidade vendida rende preço $p$ e cada unidade não vendida é recuperada por $s$, com $u = p - c > 0$ como lucro por falta por unidade e $o = c - s > 0$ como perda por excesso por unidade. O lucro para demanda $D$ e pedido $Q$ é
$$\Pi(Q,D) = p\min(Q,D) + s\max(Q-D,0) - cQ.$$
O fractil crítico é
$$\frac{C_u}{C_u + C_o} = \frac{p - c}{(p - c) + (c - s)} = \frac{p - c}{p - s}.$$
Para demanda contínua, $Q^*$ satisfaz $F(Q^*) = (p-c)/(p-s)$. Para demanda discreta inteira, $Q^*$ é o menor inteiro $Q$ com $F(Q) \ge (p-c)/(p-s)$.

## Hipóteses e dedução

O modelo assume um único período sem reabastecimento, distribuição de demanda conhecida, custo unitário, preço e valor de recuperação constantes e custos lineares de falta e excesso. Assume que a demanda não atendida é perdida em vez de ficar em espera e que todas as unidades não vendidas recebem valor de recuperação $s$ sem custo de descarte. Também assume que o vendedor é neutro ao risco e maximiza o lucro esperado.

Considere aumentar o pedido de $Q-1$ para $Q$. A unidade extra rende $p - c$ se a demanda for pelo menos $Q$ e perde $c - s$ se a demanda for no máximo $Q-1$ após a recuperação. O lucro marginal esperado é
$$\Delta(Q) = (p-c)\Pr(D \ge Q) - (c-s)\Pr(D \le Q-1).$$
O lucro esperado aumenta enquanto $\Delta(Q) > 0$. Reescrevendo com $\Pr(D \ge Q) = 1 - F(Q-1)$, mostra-se que o limiar ocorre quando $F(Q-1) \le (p-c)/(p-s) \le F(Q)$. Assim, a quantidade ótima de pedido discreta é o menor $Q$ com $F(Q)$ pelo menos o fractil crítico.

Para demanda uniforme discreta nos inteiros $1,\dots,N$, cada valor tem probabilidade $1/N$. O custo esperado de excesso por unidade de custo de excesso $c_o$ é
$$c_o \mathbb{E}[(Q-D)^+] = c_o \sum_{d=1}^{Q} \frac{Q-d}{N} = c_o \frac{Q(Q-1)}{2N}.$$
Esta fórmula é útil para verificar o custo esperado do estoque remanescente em um pedido escolhido.

## Algoritmo e exemplo resolvido

Calcule o lucro por falta $C_u = p-c$ e a perda por excesso $C_o = c-s$, forme o fractil crítico $C_u/(C_u+C_o)$ e então inverta a FDA da demanda: para demanda contínua resolva $F(Q)=$ fractil, enquanto para demanda discreta encontre o menor $Q$ cuja probabilidade acumulada seja pelo menos o fractil. Avalie o lucro esperado ou o custo esperado de descompasso nas quantidades candidatas para confirmar o arredondamento.

Exemplo resolvido. Um varejista compra a um custo $c = 8$, vende a um preço $p = 15$ e recupera unidades não vendidas por $s = 3$. Então $C_u = 15 - 8 = 7$ e $C_o = 8 - 3 = 5$, de modo que o fractil crítico é
$$\frac{C_u}{C_u + C_o} = \frac{7}{7 + 5} = \frac{7}{12} \approx 0,5833.$$
Se a demanda é igualmente provável nos inteiros de 1 a 60, a quantidade ótima é o menor $Q$ com $Q/60 \ge 7/12$, ou seja,
$$Q^* = \left\lceil 60 \times \frac{7}{12} \right\rceil = \left\lceil 35 \right\rceil = 35.$$

Se a demanda é uniforme de 1 a 50, a quantidade pedida é 20 e o custo de excesso é $c_o = 4$ por unidade não vendida, então as unidades remanescentes esperadas são $20 \times 19/(2 \times 50) = 3,8$ e o custo esperado de excesso é $4 \times 3,8 = 15,20$.

## Contraexemplo

Se o valor de recuperação excede o custo de compra, a "perda" por excesso $c-s$ torna-se negativa, de modo que pedir uma unidade extra rende dinheiro mesmo quando a demanda é baixa. A razão crítica $(p-c)/(p-s)$ pode exceder um e a fórmula padrão deixa de produzir um pedido interior finito; o pedido ótimo cobre a demanda máxima possível. De modo semelhante, se o preço está abaixo do custo ($p \le c$), o lucro por falta é não positivo e o pedido ótimo é zero em vez da solução do fractil.

Outro contraexemplo é usar a demanda esperada como quantidade de pedido quando os custos são assimétricos. Com $c=8$, $p=15$, $s=3$ e demanda média 30, o fractil é 0,5833, então uma distribuição de demanda simétrica com mediana próxima de 30 pode justificar uma quantidade acima da média. Pedir exatamente a média ignora o tradeoff marginal assimétrico entre falta e excesso.

## Erros comuns

Os estudantes frequentemente confundem o fractil crítico com a meta de probabilidade de estar em estoque ou trocam os custos de falta e excesso. O numerador deve ser o lucro por falta $p-c$ e o denominador é $p-s$, que é igual a $C_u + C_o$.

Um erro comum em demanda discreta usa $F(Q-1)$ em vez do menor $Q$ com $F(Q)$ atingindo o fractil e esquece de arredondar para cima. Em demanda contínua, os estudantes substituem o fractil na distribuição de demanda como uma quantidade em vez de inverter a FDA para encontrar o quantil. Por fim, omitir o valor de recuperação do denominador subestima o custo de excesso.

## Conceitos relacionados

O modelo do jornaleiro é um problema de otimização estocástica de estoque construído sobre valor esperado e cálculo ou diferenças finitas. Seu fractil crítico reaparece em políticas de estoque base, estoque de segurança em revisão contínua e metas de nível de serviço multi-echelon, enquanto o agrupamento de riscos altera a distribuição de demanda, mas não a lógica do fractil.
