> Conteúdo adaptado de [Algebrica](https://algebrica.org/chi-square-distribution/), CC BY-NC 4.0

## Da norma ao quadrado à distribuição qui-quadrado

A **distribuição qui-quadrado** é uma distribuição de probabilidade contínua que surge da análise de como a soma de observações ao quadrado se comporta quando essas observações seguem uma distribuição normal padrão. Mais precisamente, quando dizemos que ela vem da soma de quadrados, queremos dizer o seguinte procedimento:

  * Considere um conjunto de variáveis aleatórias que seguem uma [distribuição normal padrão](<../normal-distribution>), ou seja, \(Z_1, Z_2, \dots, Z_k\) com distribuição \(\mathcal{N}(x; 0, 1)\).

  * Eleve cada observação ao quadrado: \(Z_1^2, Z_2^2, \dots, Z_k^2\). Elevar ao quadrado garante que os valores sejam sempre positivos e reflete o quão distante cada observação está de zero.

  * Some todos esses valores ao quadrado: \[X = \sum_{i=1}^{k} Z_i^{,2} \]

  * A distribuição de probabilidade que descreve todos os valores possíveis dessa soma é a distribuição qui-quadrado com \(k\) graus de liberdade.


O parâmetro \(k\) determina a forma da distribuição, influenciando quanto da densidade se concentra próximo de zero e quanto se espalha em direção a valores maiores, pois \(k\) é o número de graus de liberdade.

## Da gama à distribuição qui-quadrado

Outra forma de obter a distribuição qui-quadrado é por meio da [distribuição gama](<../gamma-distribution>), da qual ela é um caso particular. Lembre-se de que a distribuição gama com parâmetro de forma \(\alpha\) e parâmetro de escala \(\beta\) tem densidade

\[G(x;\alpha,\beta)= \begin{cases} \displaystyle \frac{1}{\beta^{\alpha}\,\Gamma(\alpha)}\, x^{\alpha-1} e^{-x/\beta} & x>0 \\\\[10pt] 0 & x \le 0 \end{cases} \]

  * O parâmetro \(\alpha\) controla a forma da distribuição
  * O parâmetro \(\beta\) é o parâmetro de escala e estica a distribuição horizontalmente.


Se fizermos \(\alpha = k/2\) e \(\beta = 2\), a densidade gama se reduz exatamente à forma da distribuição qui-quadrado com \(k\) graus de liberdade. Portanto, a função densidade de probabilidade da distribuição qui-quadrado é:

\[{\chi^2}(x; k) = \begin{cases} \displaystyle \frac{1}{2^{k/2}\,\Gamma(k/2)}\, x^{\,k/2 - 1} e^{-x/2} & x > 0 \\\\[10pt] 0 & x \le 0 \end{cases} \]

O comportamento da distribuição qui-quadrado é governado pelos graus de liberdade \(k\). À medida que \(k\) aumenta, a moda se desloca para a direita, a variância cresce e a distribuição apresenta assimetria reduzida, aproximando-se gradualmente de uma forma normal para \(k\) grande.

![Distribuição qui-quadrado.](/diagrams/algebrica/chi-squared-distribution.png)

##### A distribuição qui-quadrado desempenha um papel central em testes de hipóteses e na estimação de parâmetros relacionados à variância, pois fornece a base teórica para muitos procedimentos que avaliam quão bem os dados observados concordam com um modelo estatístico e quanta variabilidade pode ser atribuída a flutuações aleatórias.

## Características principais

  * \[\text{1. } \quad {\chi^2}(x; k) = \frac{1}{2^{k/2}\,\Gamma(k/2)}\, x^{\,k/2 - 1}\, e^{-x/2} \qquad x > 0 \]

  * \[\text{2. } \quad \mu = E(X) = k \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = 2k \]

  * \[\text{4. } \quad \sigma = \sqrt{2k} \]


##### Cada expressão resume uma propriedade fundamental da distribuição qui-quadrado. A densidade descreve como a distribuição depende dos graus de liberdade \(k\), a média e a variância quantificam sua localização e dispersão, e o desvio padrão destaca como a dispersão cresce à medida que mais componentes normais ao quadrado são adicionados.

## Distribuição amostral da variância amostral

A [distribuição amostral](<../sampling-distributions/>) da variância amostral descreve o comportamento probabilístico do estimador \(S^{2}\) quando amostras repetidas são extraídas da mesma população. Esse conceito é fundamental na inferência estatística porque esclarece como a variância amostral se relaciona com a variância populacional desconhecida \(\sigma^{2}\). Suponha que: \[X_1, X_2, \dots, X_n \sim N(\mu,\sigma^{2}) \] sejam observações independentes de uma [distribuição normal](<../normal-distribution/>). A variância amostral é definida como \[S^{2} = \frac{1}{n-1}\sum_{i=1}^{n}(X_i - \bar X)^{2} \] em que o divisor \(n-1\) leva em conta o fato de que a média amostral \(\bar X\) é usada como estimativa de \(\mu\), reduzindo os graus de liberdade em uma unidade.

Um resultado da estatística matemática afirma que a quantidade padronizada: \[\frac{(n-1)S^{2}}{\sigma^{2}} \] segue uma distribuição qui-quadrado com \(n-1\) graus de liberdade. \[\frac{(n-1)S^{2}}{\sigma^{2}} \sim \chi^{2}_{\,n-1} \]

Esse resultado decorre da estrutura do modelo normal. Quando cada observação é padronizada, os desvios \((X_i - \mu)/\sigma\) se comportam como variáveis independentes \(\mathcal{N}(x; 0, 1)\). Elevar esses desvios ao quadrado produz termos da forma \(Z_i^{2}\), em que \(Z_i\sim \mathcal{N}(x; 0, 1)\), e a soma desses termos ao quadrado é precisamente o que define uma distribuição qui-quadrado.


Na prática, a média verdadeira \(\mu\) é desconhecida e é substituída pela média amostral \(\bar X\). Essa substituição introduz dependência entre os desvios e reduz o número de termos independentes ao quadrado de \(n\) para \(n-1\), o que explica os graus de liberdade da distribuição qui-quadrado resultante. A identidade: \[\frac{(n-1)S^{2}}{\sigma^{2}} \sim \chi^{2}_{,n-1} \] caracteriza, portanto, a distribuição amostral da variância amostral sob normalidade.

##### A distribuição qui-quadrado fornece a base teórica para a inferência sobre \(\sigma^{2}\): ela possibilita a construção de [intervalos de confiança](<../confidence-intervals/>) para a variância populacional e sustenta testes de hipóteses que avaliam se a variabilidade amostral observada é compatível com um valor hipotético de \(\sigma^{2}\).

## Compreendendo os valores críticos da qui-quadrado

Uma vez que sabemos que o estimador:  
\[\chi^{2} = \frac{(n-1)S^{2}}{\sigma^{2}} \] segue uma distribuição qui-quadrado com \(k = n - 1\) graus de liberdade sob normalidade, o próximo passo é determinar se o valor observado de \(\chi^{2}\) é compatível com uma variância populacional hipotética. Para responder a isso, precisamos dos valores críticos da distribuição qui-quadrado, ou seja, dos pontos \(x\) que satisfazem:

\[P(\chi^{2}_{k} \le x) = p \]

Como a distribuição qui-quadrado é assimétrica e não possui uma inversa simples em forma fechada, seus [quantis](<../median/>) não podem ser calculados diretamente a partir de uma fórmula elementar. Por esse motivo, assim como se consultam [tabelas z](<../standard-normal-z-table/>) para a distribuição normal padrão, usam-se tabelas da qui-quadrado para localizar os quantis correspondentes a probabilidades e graus de liberdade específicos.

Ao usar esses valores críticos, é importante entender o que eles representam. Em muitos procedimentos estatísticos, estamos interessados no valor \(\chi^{2}_{\alpha}\) para o qual a área na cauda direita da distribuição qui-quadrado é igual a \(\alpha\). Esse valor satisfaz: \[P(\chi^{2}_{k} > \chi^{2}_{\alpha}) = \alpha \] o que significa que apenas uma fração \(\alpha\) da probabilidade total está à direita do ponto crítico.

![](/diagrams/algebrica/chi-squared-distribution-2.png)

A região sombreada na figura ilustra precisamente essa ideia: a área escura corresponde à probabilidade \(\alpha\), e a fronteira entre a região sombreada e a não sombreada marca o valor crítico \(\chi^{2}_{\alpha}\).


Um exemplo de tabela da qui-quadrado é mostrado abaixo. As linhas correspondem aos graus de liberdade \(k\), enquanto as colunas listam vários níveis de probabilidade \(p\), cada um associado ao quantil correspondente \(\chi^{2}_{p}\) da distribuição qui-quadrado. A entrada na interseção de uma determinada linha e coluna representa o número real \(x\) tal que \(P(\chi^{2}_{k} \le x) = p.\)

Essas tabelas permitem localizar os valores críticos necessários ao construir intervalos de confiança ou realizar testes de hipóteses para uma variância populacional. O fragmento abaixo ilustra os primeiros graus de liberdade juntamente com níveis de probabilidade comumente usados; as reticências indicam que tanto as linhas quanto as colunas se estendem mais.

\(k\)| \(\chi^2_{.995}\)| \(\chi^2_{.990}\)| \(\chi^2_{.975}\)| \(\chi^2_{.950}\)| \(\chi^2_{.900}\)| …  
---|---|---|---|---|---|---  
1| 0,000| 0,000| 0,001| 0,004| 0,016| …  
2| 0,010| 0,020| 0,051| 0,103| 0,211| …  
3| 0,072| 0,115| 0,216| 0,352| 0,584| …  
4| 0,207| 0,297| 0,484| 0,711| 1,064| …  
5| 0,412| 0,554| 0,831| 1,145| 1,610| …  
…| …| …| …| …| …| …  
  
##### Versões completas das tabelas da qui-quadrado estão amplamente disponíveis on-line e na maioria dos livros de referência em estatística, fornecendo um conjunto completo de valores críticos para muitos graus de liberdade e níveis de probabilidade.

Esses valores críticos são essenciais para construir intervalos de confiança para a variância populacional. Se escolhermos um nível de confiança de \(1 - \alpha\), o parâmetro \(\alpha\) representa a probabilidade total excluída do intervalo. Em uma configuração bilateral, essa probabilidade é dividida igualmente entre as duas caudas, de modo que cada cauda contém \(\alpha/2\). A região central da distribuição qui-quadrado é, portanto, limitada pelos dois quantis

\[\chi^{2}_{\alpha/2,\,k} \le \chi^{2} \le \chi^{2}_{1-\alpha/2,\,k} \]

Aqui, \(\chi^{2}_{p,\,k}\) denota o \(p\)-ésimo quantil da distribuição qui-quadrado com \(k\) graus de liberdade. Se o estimador calculado estiver dentro desses limites, a variabilidade amostral é consistente com a variância hipotética; se estiver fora, os dados apresentam dispersão pequena ou grande demais para serem compatíveis com o modelo assumido.

## Exemplo 1

Um fabricante de sensores industriais de pressão informa que a variabilidade da saída de seus dispositivos segue uma distribuição normal com desvio padrão de \(\sigma = 0,8\) PSI (libras por polegada quadrada). Para verificar se a variabilidade declarada é plausível, um engenheiro decide testar quatro sensores escolhidos aleatoriamente (portanto, \(n = 4\)) e registra seus desvios em relação à pressão nominal. As medições, juntamente com os desvios em relação à média amostral, estão resumidas na tabela a seguir.

Sensor| Desvio medido (PSI)| \(X_i - \bar X\)| \((X_i - \bar X)^2\)  
---|---|---|---  
1| 0,5| -0,075| 0,0056  
2| 1,1| 0,525| 0,2756  
3| -0,2| -0,775| 0,6006  
4| 0,9| 0,325| 0,1056  
  
Para prosseguir com a análise, calcula-se primeiro a média amostral:

\[\bar X = \frac{0,5 + 1,1 - 0,2 + 0,9}{4} = 0,575 \]

O próximo passo é calcular a variância amostral, que descreve a dispersão dos desvios observados em torno da média amostral. Usando a definição padrão do estimador não viesado da variância, obtém-se:

\[S^{2} = \frac{1}{n-1}\sum_{i=1}^{n}(X_i - \bar X)^2 = \frac{1}{3}(0,9874) = 0,3291 \]

O desvio padrão amostral correspondente é, portanto,

\[S = \sqrt{0,3291} \approx 0,574 \text{ PSI} \]

o que fornece uma primeira indicação da variabilidade observada nessa amostra específica.

Para avaliar formalmente se esses dados são consistentes com o desvio padrão de 0,8 PSI declarado pelo fabricante, a variabilidade deve ser relacionada à distribuição qui-quadrado. Sob a hipótese de que a população realmente tem variância \(\sigma^{2} = 0,8^{2} = 0,64\), o estimador:

\[\chi^{2} = \frac{(n-1)S^{2}}{\sigma^{2}} \]

deve seguir uma distribuição qui-quadrado com \(n-1 = 3\) graus de liberdade. Substituindo os valores calculados, obtém-se:

\[\chi^{2} = \frac{3 \cdot 0,3291}{0,64} = 1,542 \]

Neste ponto, o valor observado do estimador qui-quadrado deve ser comparado com o [intervalo](<../intervals/>) que contém os 95% centrais da distribuição \(\chi^{2}_{3}\). Os limites relevantes são:

\[0,215 \le \chi^{2} \le 7,815 \]

Como o valor observado 1,542 está dentro desse intervalo, a amostra não apresenta variabilidade incomum em relação ao que seria esperado se o desvio padrão verdadeiro fosse de fato 0,8 PSI. Em outras palavras, a dispersão observada nos quatro sensores testados é totalmente compatível com a afirmação do fabricante.
