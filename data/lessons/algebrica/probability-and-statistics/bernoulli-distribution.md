> Conteúdo adaptado de [Algebrica](https://algebrica.org/bernoulli-distribution/), CC BY-NC 4.0

## Introdução à distribuição de Bernoulli

A distribuição de Bernoulli modela o resultado de um único experimento que pode resultar em apenas dois eventos mutuamente exclusivos: sucesso ou fracasso. Tal experimento é conhecido como ensaio de Bernoulli. Diz-se que uma [variável aleatória discreta](<../discrete-random-variables/>) segue uma distribuição de Bernoulli quando assume o valor 1 se o ensaio resultar em sucesso e o valor 0 se resultar em fracasso. A incerteza do experimento é governada inteiramente por um único parâmetro \( p \), que representa a probabilidade de sucesso nesse ensaio. Um ensaio de Bernoulli deve satisfazer algumas condições básicas:

  * Apenas dois resultados são possíveis: sucesso com probabilidade \( p \), e fracasso com probabilidade \( 1 - p = q\).
  * A estrutura de probabilidade do ensaio é fixa e determinada unicamente pelo valor de \( p \).
  * O resultado é representado por uma variável aleatória \( X \) assumindo valores no conjunto \( {0,1} \).
  * O resultado do ensaio é único e mutuamente exclusivo: ou sucesso ou fracasso.


Formalmente, a distribuição de Bernoulli é definida pela função de probabilidade:

\[P(X = x) = b(x;p) = p^{x}\,(1-p)^{\,1-x} \]

onde:

  * \( x \in {0,1} \) é o resultado observado do ensaio.
  * \( p \) é a probabilidade de sucesso.
  * \( 1 - p = q \) é a probabilidade de fracasso.


##### Este modelo simples constitui a base para distribuições discretas mais complexas, incluindo a [distribuição binomial](<../binomial-distribution/>), que estende a mesma estrutura para um número fixo de ensaios de Bernoulli independentes.

## Características principais

  * \[\text{1. } \quad P(X = x) = b(x;p) = p^{x}(1-p)^{\,1-x} \quad x \in {0,1} \]

  * \[\text{2. } \quad \mu = E(X) = p \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = p(1 - p) \]

  * \[\text{4. } \quad \sigma = \sqrt{\,p(1 - p)\,} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição de Bernoulli, oferecendo uma visão rápida de como ela atribui probabilidades, onde se situa seu resultado médio e como sua variabilidade é determinada.

## Média da distribuição de Bernoulli

A [média](<../introduction-to-the-mean/>), ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>), de uma distribuição de Bernoulli representa o resultado médio de longo prazo de uma sequência de ensaios de Bernoulli idênticos. Como a variável aleatória pode assumir apenas os valores 0 e 1, a média expressa a proporção de sucessos que seria observada ao longo de muitas repetições do mesmo experimento. Para calcular a média formalmente, partimos da definição do valor esperado de uma variável aleatória discreta:

\[\mu = E(X) = \sum_{x \in {0,1}} x \, b(x;p) \]

Para uma distribuição de Bernoulli, a função de probabilidade, isto é, a regra que atribui uma probabilidade a cada valor possível da variável aleatória, é dada por:

\[b(x;p) = p^{x}(1-p)^{\,1-x} \]

então a esperança torna-se:

\[E(X) = 0 \cdot (1-p) \;+\; 1 \cdot p \]

Obtemos:

\[\mu = E(X) = p \]

##### O parâmetro \( p \) da distribuição de Bernoulli é ele próprio a proporção esperada de sucessos. Se o experimento fosse repetido um grande número de vezes, o valor médio das observações se aproximaria de \( p \).

## Variância da distribuição de Bernoulli

A [variância](<../variance-and-covariance-of-a-random-variable/>) de uma distribuição de Bernoulli quantifica o quanto os resultados de um único ensaio de Bernoulli devem flutuar em torno do valor médio \( \mu = p \). Enquanto a média descreve a proporção de sucessos de longo prazo, a variância mede quão dispersos são os resultados ao longo de repetições do mesmo experimento. Formalmente, a variância é definida como:

\[\sigma^{2} = \mathrm{Var}(X) = E(X^{2}) - [E(X)]^{2} \]

Para uma variável aleatória de Bernoulli \( X \), apenas dois resultados são possíveis:  
\[X = 0 \quad \text{ou} \quad X = 1 \] Como elevar ao quadrado não altera esses valores, temos \( X^{2} = X \). Usando essa propriedade, podemos calcular a esperança:

\[E(X^{2}) = 0^{2}(1-p) + 1^{2}p = p \]

Já sabemos que:  
\[E(X) = p \] então, substituindo na fórmula da variância, obtemos:

\[\mathrm{Var}(X) = p - p^{2} = p(1-p) \]

Portanto, a variância de uma distribuição de Bernoulli é:

\[\sigma^{2} = p(1-p) \]

##### À medida que \( p \) se aproxima de 0 ou de 1, a variância diminui, pois o experimento torna-se cada vez mais previsível e o resultado tende a se repetir com pouca flutuação.

## Exemplo 1

Considere um teste de controle de qualidade realizado em um único componente eletrônico. Durante a inspeção, o componente é ligado e deve atingir um nível de tensão específico para ser considerado funcional. Seja \( X \) a variável aleatória que representa o resultado do teste, onde:

  * \( X = 1 \) se o componente atende ao padrão exigido (sucesso).
  * \( X = 0 \) se ele falha no teste (fracasso).


Suponha que, com base em dados históricos, a probabilidade de que um componente selecionado aleatoriamente funcione corretamente seja \( p = 0,85 \), de modo que a variável aleatória \( X \) segue uma distribuição de Bernoulli com parâmetro \( p \). Como a distribuição é de Bernoulli, a função de probabilidade, isto é, a regra que atribui uma probabilidade a cada valor possível da variável aleatória, é dada por:

\[P(X = x) = p^{x}(1-p)^{\,1-x} \]

Para calcular a probabilidade de sucesso (\( X = 1 \)):

\[P(X = 1) = p^{1}(1-p)^{0} = 0,85 \]

De modo semelhante, a probabilidade de fracasso é:

\[P(X = 0) = p^{0}(1-p)^{1} = 0,15 \]

Portanto, a probabilidade de que o componente passe no teste é ( 0,85 ), ou 85%.

##### Este exemplo mostra como observações passadas e a estrutura do teste trabalham juntas na escolha de um modelo. A taxa de sucesso histórica sugere o valor de \( p \), e o fato de o teste ter apenas dois resultados possíveis torna a distribuição de Bernoulli uma maneira natural de descrever a incerteza do experimento.

## O papel da distribuição de Bernoulli no modelo binomial

A distribuição de Bernoulli é a base da [distribuição binomial](<../binomial-distribution>). Uma variável aleatória binomial conta quantos sucessos ocorrem em \( n \) ensaios de Bernoulli independentes, cada um com probabilidade \( p \). Nessa visão, o modelo binomial simplesmente resume os resultados combinados de experimentos de Bernoulli repetidos. Sua função de probabilidade,

\[P(X = k) = \binom{n}{k} p^{k} (1-p)^{\,n-k} \]

descreve todas as maneiras possíveis pelas quais \( k \) sucessos podem surgir de \( n \) ensaios. Dessa estrutura decorrem as principais propriedades da distribuição binomial, incluindo sua média \( np \) e variância \( np(1-p) \), que derivam diretamente das do modelo de Bernoulli.


A tabela a seguir oferece uma comparação concisa lado a lado das distribuições de Bernoulli e Binomial. Embora os dois modelos estejam intimamente relacionados, eles diferem em escopo e interpretação: como observado acima, a distribuição de Bernoulli descreve um único experimento de sucesso–fracasso, enquanto a distribuição Binomial estende essa ideia para um número fixo de ensaios independentes e idênticos.

Característica| Bernoulli| Binomial  
---|---|---  
Número de ensaios| 1| \( n \)  
Parâmetros| \( p \)| \( n, p \)  
Suporte| \( {0,1} \)| \( {0, \dots, n} \)  
Média| \( p \)| \( np \)  
Variância| \( p(1-p) \)| \( np(1-p) \)
