> Conteúdo adaptado de [Algebrica](https://algebrica.org/binomial-distribution/), CC BY-NC 4.0

## Introdução à distribuição binomial

A **distribuição binomial** é uma distribuição de probabilidade discreta que modela o número de sucessos em uma sequência de experimentos independentes, cada um seguindo uma [distribuição de Bernoulli](<../bernoulli-distribution/>) com a mesma probabilidade de sucesso. Nesse sentido, o modelo binomial é derivado diretamente de ensaios de Bernoulli repetidos. Em cada ensaio, apenas dois resultados são possíveis: sucesso ou fracasso. O modelo binomial, portanto, quantifica, para cada valor possível de \( x \), a probabilidade de observar exatamente \( x \) sucessos em um total de \( n \) ensaios, supondo que a probabilidade de sucesso em cada ensaio permaneça constante e igual a \( p \). Esse tipo de experimento deve satisfazer uma série de propriedades:

  * Há apenas dois resultados possíveis para cada ensaio: sucesso, com probabilidade \( p \), e fracasso, com probabilidade \( 1 - p \).
  * Os ensaios são independentes.
  * A probabilidade de sucesso \( p \) permanece constante em todos os ensaios.
  * O número total de ensaios \( n \) é fixado previamente.
  * A variável aleatória \( X \) representa o número de sucessos obtidos na sequência de ensaios.
  * Cada ensaio produz um único resultado, mutuamente exclusivo, seja sucesso ou fracasso.


Formalmente, a distribuição binomial é expressa como

\[P(X = x) = b(x; n, p) = \binom{n}{x} p^{x} q^{n - x} \]

onde:

  * \( q = 1 - p \).
  * \( n \) representa o número total de ensaios independentes.
  * \( x \) é o número de sucessos observados.
  * \( p \) é a probabilidade de sucesso em cada ensaio individual.
  * \( q \) é a probabilidade de fracasso, igual a ( 1 - p ).
  * \( \dbinom{n}{x} \) é o [coeficiente binomial](<../binomial-coefficient>), que conta o número de maneiras distintas de obter \( x \) sucessos em \( n \) ensaios.


Considerando que \( p + q = 1 \), o modelo binomial satisfaz a condição fundamental exigida de qualquer distribuição de probabilidade:

\[\sum_{x = 0}^{n} b(x; n, p) = 1 \]

Essa relação garante que a probabilidade total em todos os resultados possíveis seja igual a um, ou seja, que a distribuição descreva completamente todos os resultados possíveis dos \( n \) ensaios de Bernoulli.

##### A distribuição binomial está diretamente relacionada ao [teorema binomial](<../binomial-theorem>), que afirma que a expansão de \( (p + q)^n \) produz todas as combinações possíveis de sucessos e fracassos ao longo de \( n \) ensaios. Cada termo dessa expansão corresponde a um possível número de sucessos \( x \), com sua probabilidade associada dada precisamente pela fórmula binomial acima.

## Características principais

  * \[\text{1. } \quad P(X = x) = b(x; n, p) = \binom{n}{x}\, p^{x}\, q^{\,n - x} \quad x = 0,1,\dots,n \]

  * \[\text{2. } \quad \mu = E(X) = np \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = np(1 - p) \]

  * \[\text{4. } \quad \sigma = \sqrt{\,np(1 - p)\,} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição binomial, resumindo como ela modela o número de sucessos, onde está seu comportamento médio e como sua variabilidade aumenta com o número de ensaios.

## Média da distribuição binomial

A [média](<../introduction-to-the-mean/>), ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>), de uma distribuição binomial representa o número médio de sucessos que se pode esperar ao longo de um grande número de experimentos idênticos. Para calcular a média formalmente, partimos da definição do valor esperado:

\[\mu = E(X) = \sum_{x=0}^{n} x \, P(X = x) = n p \]

Substituindo a função de probabilidade da distribuição binomial, temos:

\[E(X) = \sum_{x=0}^{n} x \, \binom{n}{x} p^{x} (1 - p)^{n - x} \]

Usando a identidade, que conecta dois coeficientes binomiais relacionados, reduzindo tanto \( n \) quanto \( x \) em uma unidade:

\[x \binom{n}{x} = n \binom{n-1}{x-1} \]

a expressão se torna:

\[E(X) = n p \sum_{x=1}^{n} \binom{n-1}{x-1} p^{x-1} (1 - p)^{(n-1)-(x-1)} \]

O termo do somatório é igual a 1, pois corresponde à probabilidade total de uma distribuição binomial com parâmetros \( n - 1 \) e \( p \). Portanto, obtemos:

\[\mu = E(X) = n p \]

Isso mostra que a média de uma distribuição binomial depende linearmente tanto do número de ensaios quanto da probabilidade de sucesso em cada ensaio. Em média, esperamos que \( n p \) dos \( n \) experimentos produzam um resultado de sucesso.


Esse resultado também pode ser obtido observando que a variável aleatória binomial \( X \) pode ser expressa como a soma de ( n ) variáveis aleatórias de Bernoulli independentes \( X_1, X_2, \ldots, X_n \), cada uma assumindo o valor 1 (sucesso) com probabilidade \( p \) e 0 (fracasso) com probabilidade \( 1 - p \):

\[X = X_1 + X_2 + \cdots + X_n \]

Pela linearidade do valor esperado:

\[E(X) = E(X_1) + E(X_2) + \cdots + E(X_n) = n p \]

## Variância da distribuição binomial

A [variância](<../variance-and-covariance-of-a-random-variable/>) de uma distribuição binomial mede o quanto se espera que o número de sucessos observados varie em torno do valor médio \( \mu = n p \). Enquanto a média descreve a tendência central da distribuição, a variância quantifica sua dispersão, isto é, quão concentrados ou dispersos estão os resultados ao longo de experimentos repetidos. Formalmente, a variância é definida como:

\[\sigma^2 = \mathrm{Var}(X) = E(X^2) - [E(X)]^2 = n p q \]

Para calculá-la, lembramos que a variável binomial \( X \) pode ser expressa como a soma de \( n \) variáveis de Bernoulli independentes \( X_1, X_2, \ldots, X_n \), em que cada ensaio tem probabilidade de sucesso \( p \):

\[X = X_1 + X_2 + \cdots + X_n \]

Como a variância de uma variável de Bernoulli é \( \mathrm{Var}(X_i) = p(1 - p) \), e os ensaios são independentes, a variância de sua soma é simplesmente a soma das variâncias individuais:

\[\mathrm{Var}(X) = \mathrm{Var}(X_1) + \mathrm{Var}(X_2) + \cdots + \mathrm{Var}(X_n) \]

Portanto, a variância da distribuição binomial é:

\[\sigma^2 = n p q \]

##### Esse resultado mostra que a variabilidade da distribuição aumenta linearmente com o número de ensaios \( n \), e depende tanto da probabilidade de sucesso \( p \) quanto da probabilidade de fracasso \( (1 - p) \).

## Exemplo 1

Considere uma fábrica que produz sensores eletrônicos. Cada sensor é testado para verificar se opera corretamente sob condições específicas de temperatura. Suponha que 6 sensores sejam selecionados aleatoriamente de um lote de produção, e a probabilidade de que um único sensor passe no teste seja ( p = 0.7 ). Queremos encontrar a probabilidade de que exatamente 4 dos 6 sensores funcionem corretamente durante o teste.


Supondo que cada teste seja independente, a probabilidade é dada por:

\[\begin{align} b(4; 6, 0{,}7) &= \binom{6}{4} (0{,}7)^4 (0{,}3)^2 \\\\[5pt] &= \frac{6!}{4! \, 2!} (0{,}7)^4 (0{,}3)^2 \\\\[10pt] &= 15 \times 0{,}2401 \times 0{,}09 = 0{,}324135 \end{align} \]

##### O símbolo de [fatorial](<../factorial>) \((!)\) indica o produto de todos os inteiros positivos até um determinado número.

Portanto, a probabilidade de que exatamente quatro sensores em seis passem no teste é aproximadamente 0,324, ou 32,4%.

## Distribuição binomial acumulada

Em alguns contextos, o objetivo não é encontrar a probabilidade de obter exatamente \( x \) sucessos, mas sim a probabilidade de obter no máximo um certo número de sucessos \( r \) em \( n \) ensaios de Bernoulli. Esse tipo de probabilidade é obtido somando todos os termos individuais da distribuição binomial de \( x = 0 \) até \( x = r \):

\[B(r; n, p) = \sum_{x = 0}^{r} b(x; n, p) \]

onde \( b(x; n, p) \) representa a função de probabilidade da distribuição binomial. Os valores da distribuição binomial acumulada são frequentemente fornecidos em tabelas dedicadas, semelhantes em propósito à [tabela Z da normal padrão](<../standard-normal-z-table/>). Cada entrada nessas tabelas corresponde à probabilidade acumulada de obter até um determinado número de sucessos, para combinações específicas de \( n \) e \( p \).

Em termos mais formais, a probabilidade acumulada da distribuição binomial pode ser expressa como:

\[P[X \le c] = \sum_{x = 0}^{c} \binom{n}{x} p^{x} (1 - p)^{n - x} \]

Essa probabilidade é frequentemente calculada usando tabelas binomiais acumuladas, que listam valores pré-calculados de \( P[X \le c] \) para valores selecionados de \( n \) e \( p \). Uma porção simplificada de tal tabela é mostrada abaixo.

n| c| p = 0,05| p = 0,10| p = 0,20| p = 0,30| p = 0,40| p = 0,50| …  
---|---|---|---|---|---|---|---|---  
1| 0| 0,950| 0,900| 0,800| 0,700| 0,600| 0,500| …  
1| 1| 1,000| 1,000| 1,000| 1,000| 1,000| 1,000| …  
2| 0| 0,903| 0,810| 0,640| 0,490| 0,360| 0,250| …  
2| 1| 0,998| 0,990| 0,960| 0,910| 0,840| 0,750| …  
2| 2| 1,000| 1,000| 1,000| 1,000| 1,000| 1,000| …  
…| …| …| …| …| …| …| …| …  
  
Essas tabelas permitem que os usuários encontrem rapidamente probabilidades acumuladas sem calcular cada termo do somatório, da mesma forma que a [tabela Z da normal padrão](<../standard-normal-z-table/>) é usada para determinar probabilidades acumuladas sob a distribuição normal. A interseção entre uma linha e uma coluna fornece a probabilidade acumulada \( P[X \le c] \), isto é, a probabilidade de obter até \( c \) sucessos para o valor correspondente de \( n \) e \( p \).

##### Tais valores tabelados permitem uma estimativa rápida das probabilidades binomiais sem realizar manualmente o somatório completo, assim como a tabela Z simplifica o cálculo de probabilidades sob a [distribuição normal](<../normal-distribution>).

## Aproximação normal da distribuição binomial

Em certos casos, a distribuição binomial, que é inerentemente discreta, pode ser efetivamente aproximada por uma [distribuição normal](<../normal-distribution>) contínua. Essa aproximação é adequada quando a distribuição binomial exibe uma forma aproximadamente simétrica e em forma de sino, assemelhando-se de perto ao perfil de uma curva normal. Tais situações ocorrem tipicamente quando o número de ensaios \( n \) é grande e a probabilidade de sucesso \( p \) não está muito próxima de 0 ou 1.

Nessas condições, a variável aleatória \( X \), distribuída como \( \mathrm{Bin}(n, p) \), pode ser aproximada por uma distribuição normal com a mesma média e variância:

\[X \approx \mathcal{N}(x; n p, n p q) \]

Esse método simplifica os cálculos e permite estimar probabilidades binomiais usando as ferramentas e [tabelas Z](https://algebrica.org/standard-normal-z-table/) associadas à distribuição normal, fornecendo resultados precisos na maioria das aplicações práticas.


Se \( X \) é uma variável aleatória binomial com média \( \mu = n p \) e variância \( \sigma^2 = n p q \), então a distribuição limite da variável padronizada \( Z \), definida como:

\[\frac{X - n p}{\sqrt{n p q}} \xrightarrow{d} \mathcal{N}(x; 0, 1) \quad \text{as } n \to \infty \]

é a [distribuição normal padrão](<../normal-distribution/>):

\[Z \sim \mathcal{N}(x; 0, 1) \]

##### A notação \( \xrightarrow{d} \) denota convergência em distribuição, significando que a distribuição de probabilidade da variável padronizada se aproxima gradualmente da distribuição normal padrão à medida que \( n \) aumenta.

## Exemplo 2

Para ilustrar melhor a aproximação normal da distribuição binomial, considere uma empresa que produz pequenos componentes eletrônicos. Durante o controle de qualidade, cada item é testado para verificar se atende às especificações elétricas exigidas. Suponha que 100 componentes sejam testados e que a probabilidade de um único componente passar no teste seja \( p = 0{,}9 \). Queremos encontrar a probabilidade de que entre 85 e 92 componentes passem na inspeção com sucesso.


Seja \( X \) a variável aleatória discreta que representa o número de componentes que passam no teste. Então a probabilidade de interesse pode ser escrita como:

\[P(85 \le X \le 92) = \sum_{x=85}^{92} b(x; 100, 0{,}9) \]

Como \( n \) é grande e \( p \) não está muito próximo de 0 ou 1, podemos usar a aproximação normal com:

\[\mu = n p = 100 \times 0{,}9 = 90 \] \[\sigma = \sqrt{n p q} = \sqrt{100 \times 0{,}9 \times 0{,}1} = 3 \]

Como a variável binomial \( X \) é discreta (assume apenas valores [inteiros](<../integers/>)) e a distribuição normal é contínua, a probabilidade de \( X \) estar entre 85 e 92 é melhor aproximada pela área sob a curva normal de meia unidade abaixo de 85 até meia unidade acima de 92. Por esse motivo, substituímos os limites discretos por

\[x_1 = 84{,}5 \quad \text{and} \quad x_2 = 92{,}5 \]


Em seguida, calculamos os valores padronizados correspondentes usando a [transformação](<../normal-distribution>):

\[z = \frac{x - \mu}{\sigma} \]

o que dá:

\[z_1 = \frac{84{,}5 - 90}{3} = -1{,}83, \quad z_2 = \frac{92{,}5 - 90}{3} = 0{,}83 \]

Podemos escrever:

\[P(85 \le X \le 92) = \sum_{x=85}^{92} b(x; 100, 0{,}9) \approx P(-1{,}83 \le Z \le 0{,}83) \]


De acordo com a distribuição normal padrão, temos:

\[P(-1{,}83 \le Z \le 0{,}83) = P(Z \le 0{,}83) - P(Z \le -1{,}83) \]

Da [tabela Z da normal padrão](<../standard-normal-z-table/>):

\[P(Z \le 0{,}83) = 0{,}7967, \quad P(Z \le -1{,}83) = 0{,}0336 \]


Assim obtemos:

\[P(-1{,}83 \le Z \le 0{,}83) = 0{,}7967 - 0{,}0336 = 0{,}7631 \]

Portanto, a probabilidade de que entre 85 e 92 componentes passem no teste de qualidade é aproximadamente 0,763, ou 76,3%:

## Comparação entre as distribuições binomial e hipergeométrica

A distribuição binomial se aplica quando cada ensaio tem a mesma probabilidade de sucesso e quando um ensaio não influencia o próximo. Esse cenário é adequado para amostragem com reposição ou para situações em que a população é grande o suficiente para que a remoção de um único item não altere sua composição geral. Em muitos problemas do mundo real, no entanto (como no controle de qualidade), os itens selecionados não são repostos. Nesses casos, a composição da população muda após cada retirada, e as suposições binomiais deixam de ser válidas. O modelo correto passa a ser a [distribuição hipergeométrica](<../hypergeometric-distribution>).

Quando o tamanho da população \(N\) não é grande em comparação com o tamanho da amostra \(n\), a probabilidade de sucesso não pode mais ser tratada como constante entre os ensaios. O modelo binomial deve então ser substituído por sua contraparte de população finita:

\[X \sim \text{Hyp}(N, K, n) \]

onde \(K\) é o número de sucessos na população. Passar da distribuição binomial para a hipergeométrica reflete a mudança de ensaios independentes com probabilidades fixas para o cenário mais realista de amostragem sem reposição.

## Conexão entre a distribuição binomial e a de Poisson

Quando o número de ensaios \( n \) é grande e a probabilidade de sucesso \( p \) é pequena, mantendo \( n p = \lambda \) constante, a distribuição binomial converge para a [distribuição de Poisson](<../poisson-distribution/>):

\[P(X = x) = \frac{e^{-\lambda}\lambda^x}{x!} \]

##### A distribuição binomial serve, assim, como a base a partir da qual o modelo de Poisson surge no limite, oferecendo uma representação simplificada de eventos raros e independentes que ocorrem ao longo do tempo ou do espaço.
