> Conteúdo adaptado de [Algebrica](https://algebrica.org/hypergeometric-distribution/), CC BY-NC 4.0

## Introdução à distribuição hipergeométrica

A distribuição hipergeométrica é uma distribuição de probabilidade discreta que descreve o número de sucessos obtidos em uma população finita sem reposição. Diferentemente da [distribuição binomial](<../binomial-distribution/>), em que cada tentativa é independente e a probabilidade de sucesso permanece constante, o cenário hipergeométrico envolve retiradas que alteram a composição da população a cada passo. Como consequência, a probabilidade de selecionar um sucesso varia após cada extração.

Para formalizar esse cenário, consideramos uma população finita dividida em duas categorias: sucessos e fracassos. Uma amostra de tamanho fixo é retirada sem reposição, e a variável aleatória representa o número de sucessos observados nessa amostra. Esse modelo baseia-se nas seguintes hipóteses:

  * A população tem tamanho fixo, com um número conhecido de sucessos e fracassos.
  * Uma amostra de tamanho predeterminado é retirada da população.
  * As retiradas são feitas sem reposição.
  * Cada retirada resulta na seleção de um sucesso ou de um fracasso.
  * A [variável aleatória discreta](<../discrete-random-variables/>) \(X\) conta quantos sucessos são observados na amostra.


Formalmente, a distribuição hipergeométrica é definida como:

\[P(X = x) = \frac{\binom{K}{x}\,\binom{N-K}{n-x}}{\binom{N}{n}} \]

em que:

  * \(N\) é o tamanho total da população.
  * \(K\) é o número de sucessos na população.
  * \(N - K\) é o número de fracassos na população.
  * \(n\) é o tamanho da amostra retirada sem reposição.
  * \(x\) é o número de sucessos observados.
  * \(\binom{K}{x}\) é o [coeficiente binomial](<../binomial-coefficient/>), que conta o número de maneiras de escolher \(x\) sucessos entre os \(K\) disponíveis.
  * \(\binom{N-K}{n-x}\) conta o número de maneiras de escolher os itens restantes entre os fracassos.
  * \(\binom{N}{n}\) representa o número total de amostras distintas de tamanho \(n\) que podem ser retiradas de uma população de tamanho \(N\).


##### Essa distribuição é usada quando a independência não se verifica e a probabilidade de sucesso muda após cada retirada. Ela fornece um modelo confiável para amostragem de populações finitas, como no controle de qualidade, em que itens são inspecionados sem reposição de um lote com números conhecidos de unidades defeituosas e não defeituosas.

## Características principais

  * \[\text{1. } \quad P(X = x) = \frac{\binom{K}{x}\,\binom{N-K}{\,n-x,}}{\binom{N}{n}} \quad x = 0,1,\dots,n \]

  * \[\text{2. } \quad \mu = E(X) = n\,\frac{K}{N} \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = n\,\frac{K}{N}\left(1 - \frac{K}{N}\right)\frac{N-n}{N-1} \]

  * \[\text{4. } \quad \sigma = \sqrt{\,n\,\frac{K}{N}\left(1 - \frac{K}{N}\right)\frac{N-n}{N-1}\,} \]


##### Cada expressão resume um aspecto fundamental da distribuição hipergeométrica, capturando como ela modela o número de sucessos retirados sem reposição, onde se situa seu valor esperado e como sua variabilidade é moldada pelo tamanho da amostra e pela natureza finita da população.

## Média da distribuição hipergeométrica

A [média](<../introduction-to-the-mean/>), ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>), de uma distribuição hipergeométrica representa o número médio de sucessos que se pode esperar ao retirar uma amostra sem reposição de uma população finita. Para calcular a média formalmente, começamos com a definição do valor esperado:

\[\mu = E(X) = \sum_{x=0}^{n} x \, P(X = x) \]

Substituindo a função de probabilidade da distribuição hipergeométrica, obtemos:

\[E(X) = \sum_{x=0}^{n} x \,\frac{\binom{K}{x}\,\binom{N-K}{\,n-x\,}}{\binom{N}{n}} \]

Para simplificar essa expressão, usamos uma identidade combinatória que relaciona dois coeficientes binomiais associados, reduzindo tanto o número de sucessos disponíveis quanto o tamanho da amostra em uma unidade:

\[x\,\binom{K}{x} = K\,\binom{K-1}{\,x-1\,} \]

Aplicando essa identidade ao somatório, obtemos:

\[E(X) = \frac{K}{\binom{N}{n}} \sum_{x=1}^{n} \binom{K-1}{\,x-1\,}\binom{N-K}{\,n-x\,} \]

Reconhecemos agora que o somatório corresponde à probabilidade total de uma distribuição hipergeométrica com parâmetros \(N-1\), \(K-1\) e tamanho de amostra \(n-1\). Portanto, o somatório é igual a:

\[\binom{N-1}{\,n-1\,} \]

Substituindo isso na expressão acima, obtemos:

\[E(X) = \frac{K}{\binom{N}{n}} \, \binom{N-1}{\,n-1\,} \]

Usando a identidade:

\[\frac{\binom{N-1}{\,n-1\,}}{\binom{N}{n}} = \frac{n}{N} \]

obtemos a expressão final para a média:

\[\mu = E(X) = n\,\frac{K}{N} \]

##### Esse resultado mostra que a média de uma distribuição hipergeométrica depende do tamanho da amostra \(n\) e da proporção de sucessos na população \(K/N\). Em média, esperamos observar uma fração \(K/N\) de sucessos em qualquer amostra de tamanho \(n\), ainda que as retiradas sejam feitas sem reposição.

## Variância da distribuição hipergeométrica

A [variância](<../variance-and-covariance-of-a-random-variable/>) de uma distribuição hipergeométrica mede o quanto se espera que o número de sucessos observados varie em torno do valor médio \( \mu = n\,K/N \). Enquanto a média descreve a tendência central da distribuição, a variância quantifica sua dispersão, isto é, o quão concentrados ou dispersos são os resultados ao amostrar sem reposição de uma população finita. Formalmente, a variância é definida como:

\[\sigma^{2} = \mathrm{Var}(X) = E(X^{2}) - [E(X)]^{2} \]

Para calculá-la, lembramos que o experimento hipergeométrico consiste em retirar \(n\) itens sem reposição de uma população finita de tamanho \(N\) contendo \(K\) sucessos e \(N-K\) fracassos. Embora as retiradas não sejam independentes, a variância pode ser obtida considerando variáveis indicadoras para cada retirada. Seja \(X\) o número total de sucessos na amostra, e seja cada retirada representada por uma variável indicadora:

\[X = X_{1} + X_{2} + \cdots + X_{n} \]

em que \(X_{i} = 1\) se a \(I\)-ésima retirada for um sucesso e \(X_{i} = 0\) caso contrário. Cada indicadora tem esperança:

\[E(X_{i}) = \frac{K}{N} \]

e variância:

\[\mathrm{Var}(X_{i}) = \frac{K}{N}\left(1 - \frac{K}{N}\right) \]

No entanto, como a amostragem é feita sem reposição, cada retirada altera ligeiramente a composição da população. Após a retirada de um sucesso, restam menos sucessos; após a retirada de um fracasso, restam menos fracassos. Como resultado, as retiradas influenciam umas às outras, e a variabilidade total é reduzida em comparação com o caso binomial. Levando esse efeito em conta, a variância torna-se:

\[\mathrm{Var}(X) = n\,\frac{K}{N}\left(1 - \frac{K}{N}\right)\frac{N-n}{\,N-1\,} \]

Portanto, a variância da distribuição hipergeométrica é:

\[\sigma^{2} = n\,\frac{K}{N}\left(1 - \frac{K}{N}\right)\frac{N-n}{\,N-1\,} \]

##### Essa expressão mostra como a dispersão da distribuição depende não apenas da proporção de sucessos \(K/N\), mas também do fato de a amostragem ser feita sem reposição.

## Exemplo 1

Um lote contém 800 itens, dos quais 12% são defeituosos. Um inspetor seleciona uma amostra de 25 itens para controle de qualidade. Determine a distribuição da variável aleatória \(X\) que conta o número de itens defeituosos encontrados na amostra. Embora isso possa parecer semelhante a um modelo com tentativas independentes, a situação é diferente: uma vez que um item é selecionado, ele não é devolvido ao lote. A probabilidade de retirar um item defeituoso muda após cada retirada porque a composição do lote muda. Por esse motivo, as retiradas não são independentes.

O problema pode ser tratado com raciocínio combinatório básico. O número de amostras possíveis de 25 itens que podem ser retiradas de um lote de 800 é:

\[\binom{800}{25} \]

No lote original, há \(0,12 \times 800 = 96\) itens defeituosos e \(800 - 96 = 704\) itens não defeituosos. A probabilidade de que a amostra contenha exatamente \(x\) itens defeituosos é:

\[P(X = x) = \frac{ \binom{96}{x}\, \binom{704}{25 - x} }{ \binom{800}{25} } \]

Assim, \(X\) segue uma distribuição hipergeométrica com parâmetros \(N = 800\), \(K = 96\) e \(n = 25\).

## Comparação com a distribuição binomial

A distribuição hipergeométrica é frequentemente comparada à [distribuição binomial](<../binomial-distribution/>) porque ambas descrevem o número de sucessos observados em um número fixo de tentativas. A diferença essencial está no esquema de amostragem.

  * A distribuição binomial pressupõe tentativas independentes com probabilidade de sucesso constante, como se cada retirada fosse feita de uma população infinita ou como se o item amostrado fosse reposto antes da retirada seguinte.
  * A distribuição hipergeométrica, por sua vez, modela a amostragem sem reposição de uma população finita, de modo que cada retirada altera ligeiramente a composição dos itens restantes. Como consequência, a probabilidade de sucesso varia entre as retiradas e os resultados não são independentes.


Apesar dessas diferenças, as duas distribuições estão intimamente relacionadas. Quando o tamanho da população \(N\) é grande em comparação com o tamanho da amostra \(n\), o efeito de remover alguns itens torna-se desprezível. Nesse caso, a distribuição hipergeométrica é bem aproximada por uma distribuição binomial com parâmetro \(p = K/N\):

\[\text{Hyp}(N, K, n) \;\approx\; \text{Bin}\!\left(n, \frac{K}{N}\right) \]

##### Essa aproximação destaca como os dois modelos descrevem situações semelhantes sob perspectivas diferentes: a binomial concentra-se em tentativas independentes idealizadas, enquanto a hipergeométrica captura o comportamento mais realista da amostragem de uma população finita.


  * **Amostragem**  
Hipergeométrica: sem reposição  
Binomial: com reposição ou tentativas independentes

  * **Probabilidade de sucesso**  
Hipergeométrica: muda após cada retirada  
Binomial: permanece constante

  * **Independência**  
Hipergeométrica: retiradas dependentes  
Binomial: tentativas independentes

  * **População**  
Hipergeométrica: a população finita importa explicitamente  
Binomial: a população é tratada como infinita ou irrelevante

  * **Quando é usada**  
Hipergeométrica: amostragem de lotes, controle de qualidade, problemas com cartas  
Binomial: [experimentos de Bernoulli](<../bernoulli-distribution/>) repetidos

  * **Ideia conceitual**  
Hipergeométrica: remover itens altera as probabilidades futuras  
Binomial: cada retirada deixa as probabilidades inalteradas
