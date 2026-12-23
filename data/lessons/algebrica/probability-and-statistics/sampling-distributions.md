> Conteúdo adaptado de [Algebrica](https://algebrica.org/sampling-distributions/), CC BY-NC 4.0

## Das populações às amostras

Uma **distribuição amostral** representa a distribuição de uma estatística obtida a partir de todas as amostras possíveis de um determinado tamanho retiradas de uma população. Em estatística, alguns problemas, devido ao tamanho ou à complexidade dos dados observáveis, não permitem uma análise direta de cada elemento de uma população.

Por esse motivo, torna-se necessário selecionar uma amostra, isto é, um conjunto menor de observações retiradas da população. Uma amostra é um subconjunto representativo da população, escolhido aleatoriamente para minimizar possíveis distorções ou vieses decorrentes de outros critérios de seleção. O processo de seleção de uma amostra é chamado de amostragem.

A estatística inferencial utiliza amostras para inferir, a partir de suas características observadas, as propriedades ou os parâmetros de toda a população. Uma estatística é o valor de uma variável calculado a partir dos dados de uma amostra. Exemplos de estatísticas incluem a média amostral, a variância amostral e a proporção amostral. As distribuições amostrais descrevem como esses valores variam de uma amostra para outra quando o processo de amostragem é repetido a partir da mesma população.

## Média, moda e mediana de uma distribuição amostral

Também para as distribuições amostrais é possível definir a média, a moda e a mediana, cada uma descrevendo de maneira diferente a tendência central da distribuição. A média amostral difere da [média aritmética simples](<../introduction-to-the-mean/>) por representar a média dos valores observados em uma amostra retirada de uma população e por ser usada como estimativa da média populacional. Diferentemente da média aritmética, que descreve um conjunto fixo de dados conhecidos, a média amostral desempenha um papel inferencial, pois varia de uma amostra para outra e segue sua própria distribuição amostral.


Em termos formais, a média amostral é definida como

\[\overline{X} = \frac{1}{n} \sum_{i=1}^{n} X_i \]

  * \( \overline{X} \) representa a média amostral.
  * \( n \) é o tamanho da amostra.
  * \( X_i \) denota o valor da \( i \)-ésima observação na amostra.


Por exemplo, considere uma amostra \( X \) composta por 5 valores observados:

\( i \)| 1| 2| 3| 4| 5  
---|---|---|---|---|---  
\( X_i \)| 4| 6| 5| 7| 8  
  
A média amostral é calculada como

\[\overline{X} = \frac{1}{n} \sum_{i=1}^{n} X_i = \frac{1}{5}(4 + 6 + 5 + 7 + 8) \]

\[\overline{X} = \frac{30}{5} = 6 \]

Portanto, a média amostral é \( \overline{X} = 6 \).

##### Vale observar que essa média é representativa apenas da amostra específica considerada e não de todas as amostras possíveis que poderiam ser retiradas da população, nem da própria população.


A moda amostral, por sua vez, é o valor que ocorre com maior frequência dentro da amostra. Ela representa a observação mais comum e fornece uma indicação de onde os valores da amostra tendem a se concentrar. Formalmente, a moda amostral pode ser expressa como

\[\mathrm{Mode}(X) = x_k \, : \, f(x_k) = \max_{x_i} f(x_i) \]

  * \( X \) denota a variável aleatória que representa os dados da amostra.
  * \( f(x_i) \) denota a frequência do valor \( x_i \) na amostra
  * \( x_k \) é a observação que ocorre com maior frequência.


Considere uma amostra \( X \) composta por 7 valores observados:

\( i \)| 1| 2| 3| 4| 5| 6| 7  
---|---|---|---|---|---|---|---  
\( X_i \)| 4| 6| 5| 6| 8| 6| 7  
  
A moda amostral é o valor que ocorre com maior frequência dentro da amostra. Nesse caso, o valor 6 aparece três vezes, mais do que qualquer outra observação. Portanto, a moda amostral é 6.

É importante observar que a moda é sensível à frequência das observações individuais e pode não ser única; podem existir múltiplas modas se dois ou mais valores ocorrerem com a mesma frequência mais alta. Nesses casos, a distribuição é chamada de multimodal.


A mediana amostral, por sua vez, é definida como o valor central da amostra ordenada.  
Ela divide o conjunto de dados em duas partes iguais, com 50% das observações abaixo e 50% acima desse valor. Formalmente, a mediana amostral pode ser expressa como

\[\tilde{x} = \begin{cases} x_{\frac{n+1}{2}}, & \text{if } n \text{ is odd} \\\\[6pt] \frac{1}{2}\left(x_{\frac{n}{2}} + x_{\frac{n}{2}+1}\right), & \text{if } n \text{ is even} \end{cases} \]

  * \( x_i \) são as observações ordenadas da amostra.
  * \( n \) é o tamanho da amostra.


Considere uma amostra \( X \) composta por 6 valores observados:

\( i \)| 1| 2| 3| 4| 5| 6  
---|---|---|---|---|---|---  
\( X_i \)| 4| 5| 6| 8| 9| 10  
  
Para encontrar a mediana amostral, as observações devem primeiro ser ordenadas do menor para o maior (o que já ocorre neste caso). Quando o tamanho da amostra \( n \) é par, a mediana é calculada como a média dos dois valores centrais:

\[\begin{align} \tilde{x} = \frac{1}{2}\left(x_{\frac{n}{2}} + x_{\frac{n}{2}+1}\right) \end{align} \]

Substituindo os valores correspondentes, temos:

\[\begin{align} \tilde{x} = \frac{1}{2}(x_3 + x_4) = \frac{1}{2}(6 + 8) = 7 \end{align} \]

Portanto, a mediana amostral é \( \tilde{x} = 7 \).

##### A mediana é menos sensível a valores extremos (valores atípicos) em comparação com a média, o que a torna uma medida de tendência central mais robusta em amostras que contêm dados assimétricos ou não simétricos.

## Variância amostral e desvio padrão amostral

A variância amostral mede como as observações de uma amostra se distribuem em relação à média amostral. Valores maiores de variância indicam que as observações estão mais espalhadas em torno da média, enquanto valores menores indicam que estão mais agrupadas.  
Formalmente, dadas \( X_1, X_2, \dots, X_n \) [variáveis aleatórias](<../discrete-random-variables/>), a variância amostral é definida como

\[\begin{align} S^2 = \frac{1}{n - 1} \sum_{i=1}^{n} (X_i - \overline{X})^2 \end{align} \]

  * \( S^2 \) denota a variância amostral
  * \( \overline{X} \) é a média amostral
  * \( n \) é o tamanho da amostra.


A variância amostral difere da [variância simples](<../variance/>) porque divide por \( n - 1 \) em vez de \( n \), em que \( n - 1 \) representa os graus de liberdade. Esse ajuste leva em conta o fato de que a média amostral, sendo usada no cálculo, restringe uma observação e deixa apenas \( n - 1 \) valores livres para variar. Dividir por \( n - 1 \) compensa essa restrição e garante que a variância amostral seja um estimador não viesado da variância populacional.


A variância amostral também pode ser escrita em uma forma computacional equivalente que evita calcular explicitamente a média amostral. Essa expressão alternativa é obtida [expandindo os quadrados das diferenças](<../notable-products/>) e simplificando os termos da fórmula da variância:

\[S^2 = \frac{1}{n(n - 1)} \left[ n \sum_{i=1}^{n} X_i^2 - \left( \sum_{i=1}^{n} X_i \right)^2 \right] \]

Essa formulação é particularmente útil para cálculos manuais ou ao trabalhar com grandes conjuntos de dados, pois reduz a necessidade de subtrair repetidamente a média e minimiza erros de arredondamento.


O desvio padrão amostral é definido como a [raiz quadrada](<../radicals/>) da variância amostral \( S^2 \). Ele fornece uma medida de dispersão expressa nas mesmas unidades dos dados, indicando quanto, em média, as observações se afastam da média amostral.  
Formalmente, é expresso como

\[S = \sqrt{S^2} = \sqrt{\frac{1}{n - 1} \sum_{i=1}^{n} (X_i - \overline{X})^2} \]

Um valor menor de ( S ) indica que os pontos de dados estão agrupados próximos da média, enquanto um valor maior sugere maior variabilidade dentro da amostra.

## Amplitude amostral

A amplitude amostral é definida como a diferença entre o maior e o menor valor observado dentro de uma amostra. Ela fornece uma medida simples de dispersão que indica a extensão total dos dados, embora seja altamente sensível a valores extremos. Formalmente, pode ser expressa como

\[R = X_{\text{max}} - X_{\text{min}} \]

em que \( X_{\text{max}} \) e \( X_{\text{min}} \) representam, respectivamente, as observações máxima e mínima da amostra.

## Conexão com a distribuição normal

Como consequência do [Teorema Central do Limite](<../normal-distribution/>), quando o tamanho da amostra \( n \) se torna grande, a distribuição da média amostral \( \overline{X} \) se aproxima de uma distribuição normal com média \( \mu \) e variância \( \frac{\sigma^2}{n} \). Isso pode ser expresso por meio da variável padronizada

\[Z = \frac{\overline{X} - \mu}{\sigma / \sqrt{n}} \]

que, para \( n \) suficientemente grande, segue aproximadamente a [distribuição normal padrão](<../standard-normal-z-table/>)

\[Z \sim \mathcal{N}(x; 0, 1) \]

independentemente da forma da distribuição populacional. Não existe um valor exato de \( n \) que garanta a normalidade, pois o Teorema Central do Limite descreve um comportamento assintótico.  
No entanto, na prática, a média amostral tende a ser aproximadamente normal quando:

  * \( n \ge 30 \) para a maioria das distribuições populacionais com variância finita.
  * \( n < 30 \) se a população já for próxima da normal.
  * \( n > 50 \) ou \( n > 100 \) se a população for altamente assimétrica ou contiver valores atípicos.


##### Em geral, quanto maior o tamanho da amostra, mais próxima da distribuição normal estará a distribuição amostral da média.

## Exemplo 1

Para mostrar na prática como as distribuições amostrais se conectam à distribuição normal, considere uma empresa que fabrica máquinas industriais cuja vida útil operacional segue uma distribuição normal com média de 5.000 horas e desvio padrão de 200 horas.  
Queremos calcular a probabilidade de que uma amostra aleatória de 25 máquinas tenha uma vida útil média inferior a 4.950 horas.


De acordo com o Teorema Central do Limite, a distribuição amostral de \( \overline{X} \) será aproximadamente normal, com média

\[\mu_{\overline{X}} = 5000 \]

e desvio padrão

\[\sigma_{\overline{X}} = \frac{\sigma}{\sqrt{n}} = \frac{200}{\sqrt{25}} = 40 \]

Para a média amostral observada \( \overline{X} = 4950 \), podemos aplicar a fórmula de padronização para convertê-la em um \( z \)-escore correspondente. A transformação de uma média amostral para uma variável normal padrão é dada por:

\[Z = \frac{\overline{X} - \mu_{\overline{X}}}{\sigma_{\overline{X}}} \]

Substituindo os valores conhecidos, obtemos

\[z = \frac{4.950 - 5.000}{40} = \frac{-50}{40} = -1{,}25 \]

Isso significa que a média amostral de 4950 horas está 1,25 desvios padrão abaixo da média populacional esperada. Podemos, portanto, expressar a probabilidade associada à média amostral em termos da variável padronizada \( Z \). Substituindo o \( z \)-escore correspondente, a probabilidade se torna

\[P(\overline{X} < 4.950) = P(Z < -1{,}25) \]

Usando a [tabela da normal padrão Z](<../standard-normal-z-table/>), encontramos que

\[P(Z < -1{,}25) = 0{,}1056 \]

##### Isso significa que há aproximadamente 10,56% de probabilidade de que a amostra de 25 máquinas tenha uma vida útil média inferior a 4.950 horas.
