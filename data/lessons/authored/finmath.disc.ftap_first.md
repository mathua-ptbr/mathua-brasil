# Primeiro Teorema Fundamental da Precificação de Ativos

O primeiro teorema fundamental da precificação de ativos conecta a ausência de arbitragem com a existência de um sistema de precificação positivo. Em um modelo finito, a ausência de arbitragem é equivalente à existência de preços de estado estritamente positivos, que por sua vez definem uma medida de probabilidade neutra ao risco e um fator de desconto para precificar qualquer ativo.

## Primeiro Teorema Fundamental da Precificação de Ativos: definição e hipóteses

Considere um modelo finito de um período com estados $s=1,\dots,m$, pagamentos dos ativos $X_{i,s}$ e preços $p_i$. Uma arbitragem é uma carteira autofinanciada com custo inicial nulo, pagamento não negativo em todos os estados e pagamento estritamente positivo em pelo menos um estado; equivalentemente, uma carteira com custo não negativo e pagamento positivo, ou uma carteira de custo nulo com pagamentos não negativos e um ganho estrito. Um vetor de preços de estado $\psi=(\psi_1,\dots,\psi_m)$ é um vetor com $\psi_s>0$ para todo estado, tal que todo ativo negociado é precificado por
$$p_i=\sum_{s=1}^{m}\psi_s X_{i,s}.$$
O primeiro teorema fundamental da precificação de ativos afirma que, em um modelo finito sem fricções, não há arbitragem se e somente se existe tal vetor de preços de estado estritamente positivo. O retorno bruto livre de risco é $1+r=1/\sum_s\psi_s$, e a probabilidade neutra ao risco do estado $s$ é $q_s=\psi_s/\sum_j\psi_j$, de modo que $p_i=(1/(1+r))\sum_s q_s X_{i,s}$. O modelo supõe um número finito de estados e ativos, negociação sem fricções, ausência de restrições a vendas a descoberto e carteiras autofinanciadas. A existência de um vetor de preços de estado positivo é equivalente à ausência de arbitragem; a unicidade do vetor é uma questão separada, de completude.

## Primeiro Teorema Fundamental da Precificação de Ativos: dedução e fórmulas centrais

Se existe um vetor de preços de estado estritamente positivo, então, para qualquer carteira com pagamentos $Y_s\ge 0$ e preço $\sum_s\psi_s Y_s$, preço nulo com pagamentos não negativos força cada termo $\psi_s Y_s=0$; como $\psi_s>0$, isso implica $Y_s=0$ em todos os estados, de modo que não pode existir arbitragem. Reciprocamente, suponha que não exista arbitragem. O conjunto dos pares pagamento-custo atingíveis é um subespaço vetorial de $\mathbb{R}^{m+1}$ que não intersecta o ortante positivo exceto na origem. Um teorema de separação por hiperplano produz um vetor $(\psi,\lambda)$ estritamente positivo nesse cone; normalizando e aplicando-o a cada ativo, obtêm-se preços iguais a $\sum_s\psi_s X_{i,s}$ com $\psi_s>0$. Somando os preços de estado, obtém-se o preço de um título que paga um em todos os estados, logo $1/(1+r)=\sum_s\psi_s$. Dividindo cada $\psi_s$ por essa soma, obtêm-se probabilidades $q_s$ que somam um e precificam todo ativo como uma esperança descontada. A precificação por preços de estado é, portanto, linear nos pagamentos, e qualquer derivativo mal precificado em relação ao seu valor de preço de estado cria uma arbitragem.

## Primeiro Teorema Fundamental da Precificação de Ativos: exemplo resolvido e casos-limite

Suponha que um modelo de um período com dois estados tenha preços de estado estritamente positivos $\psi_u=0,45$ e $\psi_d=0,45$. O preço de um título que paga um real em cada estado é $0,45+0,45=0,90$, de modo que o retorno bruto livre de risco é $1/0,90=1,1111$ e a taxa livre de risco anual é 11,11 por cento. Um ativo que paga 100 reais no estado de alta e 40 reais no estado de baixa tem preço
$$p=0,45(100)+0,45(40)=63,00\text{ reais}.$$
Equivalentemente, a probabilidade neutra ao risco é $q=0,45/0,90=0,5$ e o preço é $0,90[0,5(100)+0,5(40)]=63,00$ reais. No caso-limite em que os preços de estado são muito pequenos e positivos, a taxa livre de risco implícita é grande e positiva; quando a soma dos preços de estado é igual a um, a taxa livre de risco implícita é zero.

## Contraexemplo e armadilhas comuns

A afirmação de que a ausência de arbitragem exige apenas que os preços de estado somem ao preço do título, sem exigir positividade, é falsa. Suponha $\psi_u=0,6$ e $\psi_d=-0,1$. Um ativo que paga um real apenas no estado de baixa e zero no estado de alta teria preço $-0,1$ sob esse vetor de precificação. Um investidor poderia receber 0,1 reais hoje ao comprar esse ativo, não pagar nada além disso e receber pelo menos zero em todos os estados e um real no estado de baixa, o que é uma arbitragem. Assim, preços de estado não positivos violam o teorema e a hipótese de ausência de arbitragem, ainda que a soma dos preços de estado possa ser ajustada para coincidir com o preço de um título.

### Erro comum

Um erro comum é confundir o primeiro teorema fundamental com o segundo: o primeiro fornece a existência de uma medida neutra ao risco sob ausência de arbitragem, enquanto a unicidade exige completude de mercado. Outro erro é ignorar a exigência de positividade estrita e permitir preços de estado nulos ou negativos, o que admite arbitragem em alguns estados. Por fim, os preços de estado devem precificar todos os ativos negociados simultaneamente; verificar apenas um ativo é insuficiente para descartar arbitragem em todo o mercado.

## Conceitos relacionados

Esta aula se apoia na replicação sem arbitragem e na probabilidade neutra ao risco. Ela conduz ao segundo teorema fundamental sobre completude de mercado, aos deflatores de preços de estado em tempo discreto e contínuo e à precificação de derivativos por esperanças neutras ao risco descontadas.
