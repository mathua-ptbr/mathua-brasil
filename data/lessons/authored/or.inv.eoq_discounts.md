# Tamanho do lote de produção e descontos por quantidade

O dimensionamento do lote de produção substitui pedidos instantâneos por um processo produtivo que acumula estoque enquanto atende à demanda simultânea. Os descontos por quantidade substituem um preço unitário constante por faixas de preço atreladas ao tamanho do pedido, de modo que o custo anual total inclui o custo de compra e o custo de manutenção do estoque maior necessário para se qualificar. Ambas as extensões preservam o equilíbrio entre o custo fixo de preparação e o custo de manutenção, mas alteram as expressões de custo relevantes.

## Definição e notação

No modelo de quantidade econômica de produção, a demanda anual é $D$, a taxa de demanda diária é $d$, a taxa de produção diária é $p$ com $p > d$, o custo de preparação é $K$ e o custo de manutenção é $h$ por unidade por ano. Enquanto a produção ocorre, o estoque cresce à taxa líquida $p - d$, de modo que o estoque máximo é $Q(1 - d/p)$ e o estoque médio é $\frac{Q}{2}(1 - d/p)$. O custo anual total é
$$TC(Q) = K\frac{D}{Q} + h\frac{Q}{2}\left(1 - \frac{d}{p}\right),$$
cujo minimizador é a quantidade econômica de produção
$$Q^* = \sqrt{\frac{2DK}{h(1 - d/p)}} = \sqrt{\frac{2DKp}{h(p-d)}}.$$

Para um desconto por quantidade sobre todas as unidades, seja $P$ o preço unitário de compra, $h$ uma taxa de manutenção expressa como porcentagem do valor do item e $Q$ um tamanho de pedido que se qualifica para esse preço. O custo anual total é
$$TC_{\text{discount}}(Q) = DP + K\frac{D}{Q} + \frac{h}{100}\frac{PQ}{2}.$$
Se o desconto exigir uma quantidade mínima de pedido $Q_{\min}$, o número de pedidos necessários para cobrir a demanda anual é $\lceil D/Q_{\min} \rceil$.

## Hipóteses e dedução

O modelo de lote de produção assume taxas constantes de produção e de demanda, execuções de produção ininterruptas, sem interrupção de capacidade e com estoque acumulando linearmente, sem faltas. Assume que o custo de manutenção se aplica ao estoque físico médio, que é reduzido pelo fator $1 - d/p$ porque parte da produção é consumida imediatamente em vez de armazenada.

Derivando $TC(Q)$, obtém-se
$$TC'(Q) = -\frac{KD}{Q^2} + \frac{h}{2}\left(1 - \frac{d}{p}\right).$$
Igualando isso a zero, obtém-se $Q^2 = 2DK/[h(1-d/p)]$ e a raiz positiva é a QEP. A segunda derivada é positiva, então o ponto crítico minimiza o custo. Quando $p \to \infty$, o fator $1-d/p \to 1$ e a fórmula se reduz à lei da raiz quadrada do LEC.

Para descontos por quantidade, a decisão de desconto compara os custos anuais totais em cada faixa de preço, não apenas os custos de pedido e de manutenção. Um desconto reduz o custo de compra por unidade, mas pedidos maiores que se qualificam elevam o custo de manutenção e podem reduzir o custo de pedido. Para cada faixa de preço, a quantidade ótima candidata é ou o minimizador irrestrito dentro do intervalo, ou o ponto de quebra inferior do intervalo, caso o minimizador irrestrito esteja abaixo dele. Calcule o custo total em cada candidato e escolha o menor total.

## Algoritmo e exemplo resolvido

Para a QEP, calcule $p$, $d$, $D$, $K$ e $h$, forme o fator de utilização $d/p$, calcule $1-d/p$, depois calcule a raiz quadrada e verifique $p > d$. Para uma tabela de descontos, liste as faixas de preço; para cada faixa, calcule a quantidade econômica com aquele preço e taxa de manutenção, ajuste-a ao intervalo elegível da faixa e, em seguida, compare o custo anual de compra mais pedido mais manutenção em todas as faixas.

Exemplo resolvido. Uma linha de produção tem demanda diária $d = 10$, taxa de produção diária $p = 50$, demanda anual $D = 1000$, custo de preparação $K = 50$ e custo de manutenção $h = 2$ por unidade por ano. A quantidade econômica de produção é
$$Q^* = \sqrt{\frac{2 \times 1000 \times 50 \times 50}{2 \times (50 - 10)}} = \sqrt{\frac{5{,}000{,}000}{80}} = \sqrt{62{,}500} = 250 \text{ unidades}.$$

Para um desconto sobre todas as unidades com preço unitário $P = 20$, demanda $D = 1000$, custo de pedido $K = 100$, taxa de manutenção $h = 10$ por cento e tamanho de pedido $Q = 200$, o custo anual de compra é $1000 \times 20 = 20{,}000$, o custo de pedido é $100 \times 1000/200 = 500$ e o custo de manutenção é $(10/100) \times 20 \times 200/2 = 200$. O custo anual total é $20{,}000 + 500 + 200 = 20{,}700$.

Se um desconto exigir uma quantidade mínima de pedido $Q_{\min} = 200$ para demanda anual $D = 1000$ e custo de pedido $K = 100$, serão necessários pelo menos $\lceil 1000/200 \rceil = 5$ pedidos, de modo que o custo anual mínimo de pedido é $5 \times 100 = 500$.

## Contraexemplo

Ignorar o custo de manutenção sobre o preço unitário com desconto pode recomendar um tamanho de pedido grande demais. Uma redução de preço economiza em cada unidade comprada, mas se a quantidade que se qualifica for muito maior do que a demanda exige, o custo de manutenção extra e possivelmente o estoque remanescente podem superar a economia na compra. A comparação correta inclui o custo de compra, de pedido e de manutenção no mesmo nível de serviço.

A fórmula da QEP também falha se a taxa de produção não exceder a taxa de demanda. Se $p \le d$, o denominador $p - d$ é zero ou negativo, o fator de produção é ilimitado ou inválido e o estoque não pode se acumular para cobrir a demanda durante a produção. O modelo exige $p > d$ estritamente.

## Erros comuns

Os estudantes confundem o fator da QEP e escrevem $1/p$ ou $1 - p/d$ em vez de $1 - d/p$. Como $p > d$, apenas $1 - d/p$ está em $(0,1)$ e reduz o custo de manutenção em relação ao LEC. Outro erro trata uma taxa de manutenção em porcentagem como um valor em reais, esquecendo de multiplicar pelo preço unitário $P$ e dividir por 100.

Com descontos, um erro comum é comparar apenas os preços unitários entre as faixas em vez do custo anual total. Os estudantes também aplicam a fórmula do LEC sem alterações quando o preço varia com a quantidade, ou comparam um desconto incremental como se ele se aplicasse a todas as unidades quando a tabela é sobre todas as unidades.

## Conceitos relacionados

O dimensionamento do lote de produção é a versão do LEC com taxa de produção finita e usa a mesma otimização por raiz quadrada. Os descontos por quantidade introduzem funções de custo por partes e se conectam ao dimensionamento dinâmico de lotes, enquanto o tradeoff entre custo fixo de pedido e custo de manutenção de estoque reaparece em políticas $(s,S)$.
