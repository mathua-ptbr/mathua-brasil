# Viés de aquecimento, médias de lotes e intervalos de confiança de saída

A simulação em estado estacionário estima o desempenho de longo prazo do sistema a partir de uma execução finita, mas as simulações normalmente começam de uma condição inicial artificial, como uma fila vazia. As observações iniciais refletem um transitório que enviesa as estimativas até que o sistema se aproxime da estacionariedade. A exclusão do aquecimento remove as observações iniciais, e as médias de lotes particionam a execução restante em blocos aproximadamente independentes para construir intervalos de confiança sem replicar toda a simulação.

## Definição e notação

Suponha que uma simulação produza uma série temporal estacionária $Y_1, Y_2, \dots$ após um transitório inicial. Excluir as primeiras $w$ observações como aquecimento produz as saídas pós-aquecimento. Se o viés inicial é $B$ e decai geometricamente por fator $\rho \in (0,1)$ por período, o viés restante após $w$ períodos é
$$B_w = B \rho^w,$$
ou, em termos percentuais, $B(\rho_{\%}/100)^w$ quando o fator de decaimento é dado como porcentagem $\rho_{\%}$.

No método das médias de lotes, uma longa execução pós-aquecimento de comprimento $m$ é dividida em $b$ lotes consecutivos de comprimento $k$ com $m = bk$, e as médias de lotes $\bar Y_1,\dots,\bar Y_b$ são calculadas. Se as médias de lotes são aproximadamente independentes e normais com desvio padrão amostral $s_b$, o estimador da média global tem erro padrão
$$\mathrm{SE} = \frac{s_b}{\sqrt{b}}.$$
Um intervalo de confiança aproximado de 95 por cento para a média em estado estacionário é
$$\bar Y \pm z_{0.975}\frac{s_b}{\sqrt{b}}, \qquad z_{0.975} \approx 1.96,$$
quando $b$ é grande o suficiente para a aproximação normal; para $b$ pequeno, use o valor crítico de Student-$t$ $t_{b-1,0.975}$. A semi-largura é $1.96\, s_b/\sqrt{b}$.

## Hipóteses e dedução

A inferência por médias de lotes pressupõe que o processo pós-aquecimento é estacionário ou aproximadamente estacionário, que a simulação é longa o suficiente para que o tamanho do lote $k$ seja muito maior que o tempo de correlação do sistema, de modo que médias de lotes sucessivas sejam quase independentes, e que as médias de lotes sejam aproximadamente normalmente distribuídas ou que $b$ seja grande o suficiente para o teorema central do limite. A exclusão do aquecimento pressupõe que o viés inicial da saída decai e que excluir um prefixo suficientemente longo torna o viés restante desprezível em relação à precisão desejada. Pressupõe que a execução da simulação é longa o suficiente após o aquecimento para estimar a variância com precisão.

Seja $\bar Y = (1/b)\sum_{j=1}^{b}\bar Y_j$ a média das médias de lotes, que é igual à média amostral global pós-aquecimento. Se os $\bar Y_j$ são independentes com variância comum $\sigma_b^2$, então
$$\operatorname{Var}(\bar Y) = \frac{1}{b^2}\sum_{j=1}^{b}\operatorname{Var}(\bar Y_j) = \frac{\sigma_b^2}{b},$$
de modo que o erro padrão é $\sigma_b/\sqrt{b}$, estimado por $s_b/\sqrt{b}$. O teorema central do limite ou a normalidade aproximada dá $\Pr(|\bar Y - \mu| \le 1.96\, \mathrm{SE}) \approx 0.95$, produzindo o intervalo de confiança. Correlação positiva entre médias de lotes significaria que a variância verdadeira excede a fórmula de independência, então o tamanho do lote deve ser escolhido grande o suficiente para tornar a correlação desprezível.

O viés de aquecimento de uma fila iniciada vazia é maior no instante zero e decai à medida que a fila se esvazia e se enche em direção à estacionariedade. Se $\mathbb{E}[Y_t] = \mu + B\rho^t$ para $t \ge 0$, então, após excluir as primeiras $w$ observações, a esperança das observações restantes é $\mu + B\rho^{w+1}/(1-\rho)$ no sentido da soma geométrica no pior caso, e o viés por período no período $w$ é $B\rho^w$. Para tornar o viés restante pequeno, escolha $w$ de modo que $B\rho^w$ fique abaixo de uma fração alvo do erro padrão; como $\rho^w$ decai exponencialmente, o comprimento do aquecimento cresce logaritmicamente com $B/\epsilon$ para $\rho$ fixo. Um aquecimento curto demais deixa viés positivo ou negativo que o intervalo de confiança, que considera apenas a variabilidade amostral, não cobre.

## Algoritmo e exemplo resolvido

Execute a simulação com um aquecimento generoso, inspecione gráficos de séries temporais ou médias cumulativas para escolher um ponto de exclusão e descarte as observações anteriores a esse ponto. Particione a execução restante em $b$ lotes grandes o suficiente para reduzir a autocorrelação, calcule as médias de lotes e seu desvio padrão amostral $s_b$, e então reporte a média global e a semi-largura de confiança $z s_b/\sqrt{b}$ ou $t_{b-1} s_b/\sqrt{b}$. Verifique que o número de lotes $b$ é pelo menos cerca de 20 a 30 para as aproximações normal/t e que reduzir o tamanho do lote pela metade altera pouco a estimativa de variância. Para o planejamento do viés de aquecimento, calcule $B\rho^w$ para candidatos a $w$ e escolha o comprimento de exclusão que o torne desprezível.

Exemplo resolvido. Uma simulação de fila em estado estacionário forma $b = 16$ médias de lotes com desvio padrão amostral $s_b = 5$. O erro padrão das médias de lotes é
$$\mathrm{SE} = \frac{5}{\sqrt{16}} = \frac{5}{4} = 1.2500.$$
A semi-largura do intervalo de confiança aproximado de 95 por cento é
$$1.96 \times \frac{5}{\sqrt{16}} = 1.96 \times 1.25 = 2.450.$$

Se uma simulação começa com viés transitório inicial $B = 80$ e o viés decai por fator $\rho = 0.80$ por período de aquecimento, após $w = 3$ períodos de aquecimento o viés restante é
$$B_w = 80 \times 0.80^3 = 80 \times 0.512 = 40.9600.$$
Após $w = 10$ períodos, seria $80 \times 0.8^{10} \approx 8.59$, mostrando o decaimento exponencial, mas também por que vários períodos podem ser necessários para alta precisão.

## Contraexemplo

Ignorar o viés de aquecimento pode produzir um intervalo de confiança que não contém a verdadeira média em estado estacionário. Considere uma fila fortemente carregada inicializada vazia. Durante muitos períodos iniciais, o comprimento médio da fila fica bem abaixo do estado estacionário, então as médias de lotes iniciais são sistematicamente baixas. Se esses lotes forem incluídos na amostra, a estimativa da média fica enviesada para baixo e o intervalo de confiança reportado reflete apenas a variância dos lotes em torno de uma média enviesada; pode não cobrir o verdadeiro valor em estado estacionário de modo algum. Quanto mais enviesada a inicialização, mais exclusão ou aquecimento alternativo é necessário.

Um segundo contraexemplo é escolher um tamanho de lote pequeno demais quando as saídas são fortemente autocorrelacionadas. Em uma fila com longos períodos de ocupação, as médias de lotes em intervalos curtos são positivamente correlacionadas porque um período de ocupação abrange vários lotes. Tratá-las como independentes subestima a variância da média global, produzindo intervalos de confiança estreitos demais e cobertura nominal de 95 por cento bem abaixo de 95 por cento. Aumentar o tamanho do lote reduz a correlação entre médias ao custo de menos lotes e valores críticos t mais largos; a análise de saída deve equilibrar esses efeitos.

## Erros comuns

Os estudantes frequentemente calculam o erro padrão como $s/\sqrt{n}$ usando o número total de observações individuais $n$ em vez do número de médias de lotes $b$. Como as médias de lotes são as unidades independentes para a inferência, o denominador é $\sqrt{b}$, não $\sqrt{n}$; a variabilidade dentro do lote é absorvida em $s_b$.

Outro erro confunde o desvio padrão $s_b$ com o erro padrão e omite $\sqrt{b}$ na semi-largura de confiança, ou usa $z = 1$ em vez de 1.96 para cobertura de 95 por cento. Em médias de lotes, os estudantes às vezes usam exclusão de aquecimento nula porque "a simulação roda o suficiente" e incluem o transitório de inicialização, causando viés. Por fim, aplicar um intervalo de confiança para uma média a uma estimativa de razão ou quantil sem um estimador de variância apropriado subestima a incerteza; as médias de lotes podem ser aplicadas a estimativas por lotes desses funcionais quando os lotes são independentes, com escala diferente.

## Conceitos relacionados

A análise de saída em estado estacionário baseia-se na arquitetura de simulação de eventos discretos e na estimação de variância. Médias de lotes e exclusão de aquecimento conectam-se ao teorema central do limite e aos intervalos de confiança, enquanto técnicas de redução de variância e replicações independentes fornecem estimadores alternativos. A teoria de renovação-recompensa fornece médias de longo prazo cujas estimativas por simulação de execução finita exigem exatamente esses controles de viés e variância.
