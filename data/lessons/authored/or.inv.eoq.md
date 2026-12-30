# Quantidade econômica de pedido e lei da raiz quadrada

A quantidade econômica de pedido equilibra dois custos de estoque concorrentes: cada pedido incorre em um custo fixo de preparação ou de pedido, enquanto manter estoque incorre em um custo de armazenagem proporcional à quantidade armazenada. Pedir com pouca frequência economiza custo de preparação, mas aumenta o estoque médio, enquanto pedir com frequência faz o contrário. Minimizar a soma produz a lei da raiz quadrada, na qual o lote ótimo cresce com a raiz quadrada da demanda.

## Definição e notação

Considere um único produto com demanda anual determinística $D > 0$ unidades por ano, custo fixo de pedido $K > 0$ por pedido e custo de armazenagem $h > 0$ por unidade por ano. Seja $Q > 0$ a quantidade do pedido em unidades. No modelo da quantidade econômica de pedido, os pedidos chegam instantaneamente quando o estoque atinge zero, de modo que o nível de estoque varia linearmente entre $Q$ e 0. O estoque médio é $Q/2$ e o número de pedidos por ano é $D/Q$.

O custo variável anual total, excluindo o custo de compra, é
$$TC(Q) = K \frac{D}{Q} + h \frac{Q}{2}.$$
A quantidade econômica de pedido é
$$Q^* = \sqrt{\frac{2DK}{h}},$$
o custo anual mínimo de pedido mais armazenagem é $\sqrt{2DKh}$ e o número ótimo de pedidos por ano é $D/Q^* = \sqrt{Dh/(2K)}$.

## Hipóteses e dedução

O modelo pressupõe demanda determinística constante, reposição instantânea com prazo de entrega nulo ou prazo de entrega constante conhecido, ausência de descontos por quantidade, ausência de faltas ou pedidos em atraso, preço unitário de compra constante e custo de armazenagem linear na quantidade. Se a demanda for estocástica, se os pedidos tiverem limites de capacidade ou se o custo de armazenagem for uma porcentagem do valor do item, a fórmula deve ser adaptada ou substituída por uma política estocástica.

Derive $TC(Q)$ em relação a $Q$:
$$TC'(Q) = -\frac{KD}{Q^2} + \frac{h}{2}.$$
Igualando a derivada a zero, obtém-se $h Q^2 = 2KD$, logo $Q^* = \sqrt{2DK/h}$. A segunda derivada $TC''(Q) = 2KD/Q^3$ é positiva para todo $Q > 0$, portanto esse ponto estacionário é um mínimo global estrito no domínio positivo.

Substituindo $Q^*$ nos dois termos de custo, verifica-se que, no ótimo, o custo de pedido é igual ao custo de armazenagem:
$$K\frac{D}{Q^*} = \sqrt{\frac{DKh}{2}} = h\frac{Q^*}{2}.$$
A soma deles é, portanto, o dobro de cada termo, o que dá $\sqrt{2DKh}$. A lei da raiz quadrada decorre do fato de que $Q^*$ escala como $D^{1/2}$, de modo que quadruplicar a demanda dobra o tamanho ótimo do pedido em vez de quadruplicá-lo.

## Algoritmo e exemplo resolvido

Para aplicar o modelo, colete a demanda anual $D$, o custo de pedido $K$ e o custo anual de armazenagem por unidade $h$, verifique se usam unidades de tempo compatíveis, calcule $Q^* = \sqrt{2DK/h}$ e, em seguida, avalie $TC(Q^*)$ e a frequência de pedidos, se necessário. Verifique se a demanda e os parâmetros de custo são positivos e se o custo de armazenagem está expresso por unidade por ano, e não como fração do preço, a menos que seja convertido.

Exemplo resolvido. Um distribuidor tem demanda anual $D = 1000$ unidades, custo de pedido $K = 20$ por pedido e custo de armazenagem $h = 2$ por unidade por ano. A quantidade econômica de pedido é
$$Q^* = \sqrt{\frac{2 \times 1000 \times 20}{2}} = \sqrt{20000} \approx 141,42 \text{ unidades}.$$
O custo anual mínimo de pedido mais armazenagem é
$$\sqrt{2 \times 1000 \times 20 \times 2} = \sqrt{80000} \approx 282,84.$$
Em $Q^*$, o custo de pedido e o custo de armazenagem valem cada um cerca de 141,42. A frequência ótima de pedidos é
$$\frac{D}{Q^*} = \frac{1000}{141,42} \approx 7,07 \text{ pedidos por ano}.$$

## Contraexemplo

A fórmula do EOQ pressupõe que a função de custo é suave e convexa, com custo por pedido constante. Suponha que um fornecedor ofereça um grande desconto por quantidade com um ponto de corte em $Q = 500$ e que o desconto reduza o preço unitário o suficiente para ser relevante. O custo de compra para todas as unidades deixa de ser constante, então minimizar apenas $KD/Q + hQ/2$ compara custos com o preço errado. O ótimo verdadeiro pode estar no ponto de corte 500, mesmo que $Q^*$ seja bem menor.

Uma segunda falha ocorre com demanda irregular ou de horizonte finito. Se uma empresa precisa de exatamente uma máquina neste ano e de nenhuma no próximo, pedir a quantidade da raiz quadrada cria estoque remanescente sem demanda futura. O EOQ pressupõe um fluxo de demanda estacionário de horizonte infinito, portanto o dimensionamento de lotes com horizonte finito exige programação dinâmica em vez disso.

## Erros comuns

Os estudantes frequentemente misturam unidades, usando demanda diária com um custo de armazenagem anual ou expressando $h$ como porcentagem do preço sem multiplicar pelo preço unitário. Outro erro esquece a raiz quadrada e minimiza apenas o custo de pedido ou apenas o custo de armazenagem, o que empurra $Q$ para um extremo da fronteira.

Um erro algébrico comum reporta $(2DK/h)$ em vez de sua raiz quadrada como quantidade do pedido. Por fim, tratar $Q^*$ como o ponto de pedido confunde o tamanho do pedido com o momento de pedir; o prazo de entrega determina quando pedir, enquanto o EOQ determina quanto pedir.

## Conceitos relacionados

O EOQ é um problema de otimização de cálculo de uma variável baseado nos testes da derivada e da segunda derivada. Ele se estende à quantidade econômica de produção com taxas de produção finitas e descontos por quantidade e fornece a lógica de quantidade de pedido dentro de políticas de revisão contínua $(Q,R)$ e modelos multi-echelon.
