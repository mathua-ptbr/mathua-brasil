> Conteúdo adaptado de [Algebrica](https://algebrica.org/geometric-distribution/), CC BY-NC 4.0

## Introdução à distribuição geométrica

A **distribuição geométrica** descreve o número de tentativas independentes necessárias para observar o primeiro sucesso em um experimento repetido. O contexto envolve uma sequência de [ensaios de Bernoulli](<../bernoulli-distribution/>) idênticos, cada um com a mesma probabilidade de sucesso, de modo que a distribuição modela um tempo de espera, e não um número fixo de sucessos. Diferentemente das distribuições baseadas em amostragem sem reposição, por exemplo a [distribuição hipergeométrica](<../hypergeometric-distribution/>), em que a probabilidade de sucesso muda após cada retirada, a distribuição geométrica assume que a probabilidade de sucesso permanece constante em todas as tentativas.

Para formalizar esse contexto, considere uma sequência de tentativas em que cada resultado pode ser classificado como sucesso ou fracasso. A probabilidade de sucesso é denotada por \( p \), e as tentativas são consideradas independentes. A variável aleatória \( X \) representa a tentativa em que ocorre o primeiro sucesso. Esse arcabouço baseia-se nas seguintes hipóteses:

  * Cada tentativa produz um de dois resultados: sucesso ou fracasso.
  * A probabilidade de sucesso \( p \) é constante em todas as tentativas.
  * As tentativas são mutuamente independentes.
  * A variável \( X \) conta quantas tentativas são necessárias antes que o primeiro sucesso apareça.


Formalmente, a distribuição geométrica é definida pela função de probabilidade:

\[P(X = k) = (1 - p)^{\,k - 1}\, p \]

em que:

  * \( p \) é a probabilidade de sucesso em uma única tentativa.
  * \( 1 - p \) representa a probabilidade de fracasso.
  * \( k \) denota o índice da tentativa em que ocorre o primeiro sucesso, \(k = 1, 2, 3, \dots\)
  * O termo \( (1 - p)^{k - 1} \) corresponde a observar \( k - 1 \) fracassos consecutivos.


##### Essa distribuição é apropriada sempre que se está interessado no tempo de espera até o primeiro sucesso sob condições probabilísticas constantes e independentes. Ela é frequentemente usada em estudos de confiabilidade, processos de comunicação e cenários que envolvem tentativas repetidas até que um resultado favorável seja alcançado.

## Características principais

  * \[\text{1. } \quad P(X = k) = (1 - p)^{\,k - 1}\, p \qquad k = 1, 2, 3, \dots \]

  * \[\text{2. } \quad \mu = E(X) = \frac{1}{p} \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \frac{1 - p}{p^{2}} \]

  * \[\text{4. } \quad \sigma = \sqrt{\frac{1 - p}{p^{2}}} \]


##### Cada expressão destaca um aspecto central da distribuição geométrica: a probabilidade de observar o primeiro sucesso na \(k\)-ésima tentativa, o tempo médio de espera e a variabilidade associada a experimentos de Bernoulli independentes repetidos em que a probabilidade de sucesso permanece constante.

## Dedução da distribuição geométrica

Para compreender a lei de probabilidade da distribuição geométrica, considere uma sequência de ensaios de Bernoulli independentes \( Y_1, Y_2, \dots \), cada um com probabilidade de sucesso \( p \). A variável aleatória \( X \) representa o índice da primeira tentativa em que ocorre um sucesso. Para determinar sua distribuição, examinamos o que significa \( X \) assumir um valor específico.

  * Se \( X = 1 \), a primeira tentativa já deve ser um sucesso, o que ocorre com probabilidade \( p. \)
  * Se \( X = 2 \), a primeira tentativa deve ser um fracasso e a segunda um sucesso, o que dá probabilidade \( (1 - p)p. \)
  * De modo semelhante, \( X = 3 \) exige dois fracassos iniciais seguidos de um sucesso: \( (1 - p)^{2}p \).
  * Em geral, o evento \( X = k \) significa que as primeiras \( k - 1 \) tentativas não produzem sucesso e a \( k \)-ésima tentativa produz. Como as tentativas são independentes, a probabilidade de observar esse padrão é:


\[P(X = k) = (1 - p)^{\,k - 1} p \]

Esse raciocínio mostra que a distribuição geométrica surge naturalmente da repetição de experimentos de Bernoulli idênticos até que ocorra o primeiro sucesso. O fator \( (1 - p)^{k-1} \) contabiliza a sequência de fracassos consecutivos, enquanto o \( p \) final corresponde ao sucesso que encerra o tempo de espera.

##### Como observar o primeiro sucesso em uma tentativa mais distante exige uma sequência mais longa de fracassos consecutivos, a probabilidade \(P(X = k)\) torna-se menor à medida que \(k\) aumenta.

## Média da distribuição geométrica

A [média](<../introduction-to-the-mean/>) ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>) de uma distribuição geométrica representa o número médio de tentativas independentes necessárias para observar o primeiro sucesso. Como cada tentativa é um experimento de Bernoulli com a mesma probabilidade de sucesso \( p \), a distribuição geométrica modela um tempo de espera sob condições probabilísticas idênticas e independentes. Para calcular a média formalmente, começamos com a definição do valor esperado para [variáveis aleatórias discretas](<../discrete-random-variables/>):

\[\mu = E(X) = \sum_{k=1}^{\infty} k\, P(X = k) \]

Substituindo a função de probabilidade da distribuição geométrica, obtemos:

\[E(X) = \sum_{k=1}^{\infty} k\, (1 - p)^{\,k - 1} p \]

Para simplificar essa expressão, recordamos uma identidade padrão de séries envolvendo a soma de uma [progressão geométrica](<../geometric-sequence/>) ponderada:

\[\sum_{k=1}^{\infty} k\, r^{\,k - 1} = \frac{1}{(1 - r)^{2}} \qquad |r| < 1 \]

Fazendo \( r = 1 - p \), obtemos:

\[\sum_{k=1}^{\infty} k\, (1 - p)^{\,k - 1} = \frac{1}{p^{2}} \]

Multiplicando esse resultado por \( p \), obtemos o valor esperado da distribuição geométrica:

\[E(X) = p \cdot \frac{1}{p^{2}} = \frac{1}{p} \]

##### Esse resultado mostra que a média de uma distribuição geométrica depende apenas da probabilidade de sucesso \( p \). Em média, espera-se realizar \( 1/p \) tentativas independentes antes que o primeiro sucesso ocorra, o que reflete a natureza constante da probabilidade em todas as repetições.

## Variância da distribuição geométrica

A [variância](<../variance-and-covariance-of-a-random-variable/>) de uma distribuição geométrica quantifica o quanto se espera que o número de tentativas necessárias para obter o primeiro sucesso flutue em torno do valor médio \( \mu = 1/p \). Enquanto a média representa o tempo médio de espera, a variância descreve quão amplamente os tempos de espera estão distribuídos quando cada tentativa é um experimento de Bernoulli independente com a mesma probabilidade de sucesso. Formalmente, a variância de uma variável aleatória discreta é definida como:

\[\sigma^{2} = \mathrm{Var}(X) = E(X^{2}) - [E(X)]^{2} \]

Para calculá-la, começamos recordando a função de probabilidade da distribuição geométrica:

\[P(X = k) = (1 - p)^{\,k - 1} p \]

O segundo momento \(E(X^2)\) pode ser obtido usando uma identidade de séries conhecida para somas geométricas ponderadas:

\[\sum_{k=1}^{\infty} k^{2}\, r^{\,k - 1} = \frac{1 + r}{(1 - r)^{3}} \qquad |r| < 1 \]

Fazendo \( r = 1 - p \), temos:

\[E(X^{2}) = p \sum_{k=1}^{\infty} k^{2} (1 - p)^{,k - 1} = p \cdot \frac{1 + (1 - p)}{p^{3}} = \frac{2 - p}{p^{3}} \]

Usando esse resultado juntamente com a expressão da média \( E(X) = 1/p \), a variância torna-se:

\[\mathrm{Var}(X) = \frac{2 - p}{p^{3}} - \left(\frac{1}{p}\right)^{2} \]

Simplificando a expressão, obtemos a fórmula fechada padrão para a distribuição geométrica:

\[\sigma^{2} = \frac{1 - p}{p^{2}} \]

##### Essa fórmula mostra que a variabilidade da distribuição geométrica depende apenas da probabilidade de sucesso ( p ). Quando ( p ) é pequeno, os sucessos são raros e o tempo de espera torna-se mais disperso; quando ( p ) é grande, os resultados concentram-se em torno de um número menor de tentativas.

## Exemplo 1

Um técnico está testando um sensor digital que ocasionalmente falha em detectar um sinal. Cada tentativa de detecção é independente, e a probabilidade de que o sensor registre corretamente o sinal em uma única tentativa é \( p = 0{,}2 \). Seja \( X \) o número de tentativas necessárias até que ocorra a primeira detecção bem-sucedida.

Escreva a função de probabilidade de \( X \). Como \( X \) conta o número de tentativas independentes até o primeiro sucesso, ela segue uma distribuição geométrica com parâmetro \( p = 0{,}2 \). Portanto, \[P(X = k) = (1 - p)^{k - 1} p = (0{,}8)^{k - 1}(0{,}2), \qquad k = 1, 2, 3, \dots \]


Calcule o valor esperado \( E(X) \). A média de uma distribuição geométrica é \[E(X) = \frac{1}{p} = \frac{1}{0{,}2} = 5 \]


Calcule a variância \( \mathrm{Var}(X) \). Usando a expressão fechada para a variância, temos: \[\mathrm{Var}(X) = \frac{1 - p}{p^{2}} = \frac{0{,}8}{(0{,}2)^{2}} = \frac{0{,}8}{0{,}04} = 20 \]

Para uma distribuição geométrica com \(p = 0{,}2\), a média é \(E(X) = 5\) e a variância é \(\mathrm{Var}(X) = 20\).

## Conexão entre as distribuições geométrica e exponencial

A distribuição geométrica é comumente vista como o análogo discreto da [distribuição exponencial](<../exponential-distribution/>), pois ambas descrevem quanto tempo se deve esperar antes que um evento ocorra pela primeira vez. A diferença está em como o tempo é representado. No contexto geométrico, o tempo avança em passos discretos, cada um correspondendo a um ensaio de Bernoulli com probabilidade de sucesso constante \( p \). A variável aleatória \( X \) conta quantos desses ensaios ocorrem antes do primeiro sucesso.

No tempo contínuo, esse papel é desempenhado pela distribuição exponencial, em que os eventos ocorrem a uma taxa constante \( \lambda \). O tempo de espera \( T \) até o primeiro evento é uma variável aleatória contínua com densidade \[f(t;\lambda) = \begin{cases} \lambda e^{-\lambda t} & t > 0 \\\ 0 & t \le 0 \end{cases} \]

Embora uma distribuição seja discreta e a outra contínua, elas compartilham uma propriedade estrutural distintiva: a ausência de memória. Para a distribuição geométrica, \[P(X > m + n \mid X > m) = P(X > n) \] e a distribuição exponencial satisfaz a identidade correspondente, \[P(T > s + t \mid T > s) = P(T > t) \]

Essa propriedade mostra que a probabilidade de esperar um tempo adicional não depende de quanto tempo já se esperou. Entre as distribuições padrão, a geométrica é a única lei discreta com essa característica, e a exponencial é a única contínua.
