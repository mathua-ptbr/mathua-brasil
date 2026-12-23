> Conteúdo adaptado de [Algebrica](https://algebrica.org/poisson-distribution/), CC BY-NC 4.0

## Introdução à distribuição de Poisson

A **distribuição de Poisson** é uma distribuição de probabilidade discreta que descreve quantas vezes um determinado evento pode ocorrer dentro de um período fixo de tempo ou espaço. Ela é aplicada quando os eventos ocorrem de forma aleatória, independentemente uns dos outros e com uma taxa média constante ao longo do [intervalo](<../intervals/>) observado. Essa distribuição é particularmente útil para modelar ocorrências raras ou aleatórias, como o número de clientes que chegam por hora ou a frequência de falhas de rede em um dia.

Formalmente, a distribuição de Poisson é expressa como

\[p(x; \lambda) = P(X = x) = \frac{e^{-\lambda} \lambda^x}{x!} \]

onde:

  * \( X \) representa a variável aleatória discreta que conta o número de eventos que ocorrem em um dado intervalo.
  * \( x \) é o número específico de ocorrências observadas.
  * \( \lambda \) é a taxa média de ocorrência, ou seja, o número esperado de eventos por intervalo.
  * \( e \) é o [número de Euler](<../euler-number-limit-sequence/>).
  * \( x! \) denota o [fatorial](<../factorial>) de \( x \).


O parâmetro \( \lambda \) caracteriza completamente a distribuição de Poisson e deve ser positivo (\( \lambda > 0 \)).

## O processo de Poisson

A distribuição de Poisson está intimamente relacionada ao processo de Poisson, que modela a ocorrência e o acúmulo aleatórios de eventos ao longo do tempo ou do espaço, enquanto a distribuição de Poisson expressa a probabilidade de observar um número específico desses eventos dentro de um intervalo fixo. Um processo pode ser definido como um processo de Poisson se satisfizer as seguintes condições:

  * Os eventos ocorrem um de cada vez, nunca simultaneamente.
  * Os eventos são independentes, ou seja, a ocorrência de um não influencia a probabilidade de outro.
  * A taxa média de ocorrência (λ) permanece constante ao longo do tempo ou do espaço.
  * A probabilidade de mais de um evento ocorrer em um intervalo infinitesimalmente pequeno é desprezível.


Sob essas hipóteses, o número de eventos observados em qualquer intervalo fixo de duração \( t \) segue uma distribuição de Poisson com parâmetro \( \lambda t \), que representa o número esperado de ocorrências durante esse intervalo. Formalmente, a probabilidade de que exatamente \( x \) eventos ocorram no tempo \( t \) é dada por:

\[p(x; \lambda t) = P(X = x) = \frac{e^{-\lambda t}(\lambda t)^x}{x!} \] \[x = 0, 1, 2, \ldots \]

Quando \( t = 1 \), a expressão se reduz à forma padrão da distribuição de Poisson com parâmetro \( \lambda \).

## Características principais

  * \[\text{1. } \quad P(X = x) = \dfrac{\lambda^{x} e^{-\lambda}}{x!} \quad x = 0,1,2,\dots \]

  * \[\text{2. } \quad \mu = E(X) = \lambda \]

  * \[\text{3. } \quad \sigma^{2} = \mathrm{Var}(X) = \lambda \]

  * \[\text{4. } \quad \sigma = \sqrt{\lambda} \]


##### Cada expressão destaca uma propriedade fundamental da distribuição de Poisson, descrevendo como ela modela a frequência de eventos raros, onde se situa seu valor médio e como sua variabilidade está diretamente ligada ao parâmetro de taxa \(\lambda\).

## Média da distribuição de Poisson

A [média](<../introduction-to-the-mean/>), ou [valor esperado](<../mean-or-expected-value-of-a-random-variable/>), de uma distribuição de Poisson representa o número médio de eventos que se pode esperar que ocorram em um intervalo fixo de tempo ou espaço. Ela fornece uma medida direta da tendência central da distribuição. Formalmente, o valor esperado é definido como:

\[\mu = E(X) = \sum_{x=0}^{\infty} x \, P(X = x) = \lambda \]

Substituindo a função de probabilidade da distribuição de Poisson, temos:

\[E(X) = \sum_{x=0}^{\infty} x \frac{e^{-\lambda}\lambda^x}{x!} \]

Como o termo com \( x = 0 \) é igual a zero, podemos iniciar o somatório a partir de \( x = 1 \):

\[E(X) = e^{-\lambda} \sum_{x=1}^{\infty} \frac{x \lambda^x}{x!}. \]

Usando a identidade do [fatorial](<../factorial>) ( x/x! = 1/(x - 1)! ), a expressão pode ser reescrita como:

\[E(X) = e^{-\lambda} \lambda \sum_{x=1}^{\infty} \frac{\lambda^{x-1}}{(x-1)!}. \]

Fazendo a mudança do índice do somatório \( x-1 = k \), obtemos:

\[E(X) = e^{-\lambda} \lambda \sum_{k=0}^{\infty} \frac{\lambda^{k}}{k!}. \]

A soma infinita é igual a \( e^{\lambda} \), o que cancela o termo \(e^{-\lambda} \), resultando em:

\[\mu = E(X) = \lambda \]

Esse resultado mostra que, para uma distribuição de Poisson, o valor médio é igual ao parâmetro \( \lambda \), que também representa o número esperado de eventos que ocorrem dentro do intervalo dado. Em outras palavras, \( \lambda \) caracteriza tanto a média quanto a taxa com que os eventos ocorrem.

## Variância da distribuição de Poisson

A [variância](<../variance-and-covariance-of-a-random-variable/>) de uma distribuição de Poisson descreve o quanto o número de eventos observados tende a flutuar em torno do valor médio \( \mu = \lambda \). Enquanto a média expressa a frequência esperada de ocorrência, a variância indica o quanto as contagens reais podem se afastar dessa média quando o experimento é repetido muitas vezes. Por definição, a variância é escrita como:

\[\sigma^2 = \mathrm{Var}(X) = E(X^2) - [E(X)]^2 = \lambda \]

Podemos reescrever \( x^2 \) como \( x[(x-1)+1] \), o que dá:

\[E(X^2) = \lambda e^{-\lambda} \left[ \sum_{x=1}^{\infty} \frac{\lambda^{x-1}}{(x-1)!} + \sum_{x=2}^{\infty} \frac{\lambda^{x-2}}{(x-2)!} \right] \]

Como essas somas correspondem a séries exponenciais, a expressão pode ser reescrita como:

\[E(X^2) = \lambda e^{-\lambda} (\lambda e^{\lambda} + e^{\lambda}) = \lambda(\lambda + 1) \]

Como a média da distribuição de Poisson é \( E(X) = \lambda \), a variância é obtida como:

\[\mathrm{Var}(X) = E(X^2) - [E(X)]^2 = \lambda(\lambda + 1) - \lambda^2 = \lambda \]

Assim, a variância de uma distribuição de Poisson é igual à sua média:

\[\sigma^2 = \lambda \]

##### Essa igualdade entre média e variância é uma propriedade que define o modelo de Poisson, indicando que a frequência esperada de eventos \( \lambda \) também determina a variabilidade observada dentro de qualquer intervalo fixo de tempo ou espaço.

## Distribuição de Poisson acumulada

Em muitas aplicações, o foco não está em encontrar a probabilidade de observar exatamente \( x \) eventos, mas sim em determinar a probabilidade de observar no máximo um certo número de eventos dentro de um intervalo fixo de tempo ou espaço. Esse conceito é descrito pela distribuição de Poisson acumulada, obtida somando as probabilidades de todos os resultados de \( x = 0 \) até um valor escolhido \( x = r \):

\[F(r; \lambda) = \sum_{x=0}^{r} \frac{e^{-\lambda}\lambda^x}{x!}. \]

Portanto, a probabilidade acumulada de que a [variável aleatória](<../discrete-random-variables/>) \( X \) assuma um valor menor ou igual a \( r \) é:

\[P(X \le r) = e^{-\lambda}\sum_{x=0}^{r}\frac{\lambda^x}{x!} \]

Cada termo dessa soma representa a probabilidade de exatamente \( x \) eventos ocorrerem, enquanto a soma total expressa a probabilidade de observar no máximo \( r \) eventos no intervalo dado. Essas probabilidades são geralmente obtidas a partir de tabelas de Poisson acumuladas que fornecem valores pré-calculados de \( P(X \le r) \) para diferentes valores do parâmetro \( \lambda \). Sua estrutura é semelhante à da [tabela Z normal padrão](<../standard-normal-z-table/>):

λ| x = 0| 1| 2| 3| 4| …  
---|---|---|---|---|---|---  
0,02| 0,980| 1,000| | | | …  
0,04| 0,961| 0,999| 1,000| | | …  
0,06| 0,942| 0,998| 1,000| | | …  
0,08| 0,923| 0,997| 1,000| | | …  
0,10| 0,905| 0,995| 1,000| | | …  
0,15| 0,861| 0,990| 0,999| 1,000| | …  
…| …| …| …| …| …| …  
  
Nessa tabela, cada valor representa uma probabilidade acumulada da distribuição de Poisson. Para usá-la, localize o valor de \(\lambda\) nas linhas, que indica o número médio esperado de eventos, e encontre o valor de x nas colunas, que representa o número máximo de eventos considerados. A célula na interseção desses dois valores fornece a probabilidade acumulada \( P(X \le x) \), ou seja, a probabilidade de que o número observado de eventos seja menor ou igual a x para o \(\lambda\) escolhido.

##### Onde nenhum valor numérico é exibido, a probabilidade é extremamente pequena ou praticamente igual a um e, portanto, é omitida para maior clareza.

## Exemplo 1

Considere uma central de atendimento que recebe ligações de clientes ao longo do dia. Dados históricos mostram que, em média, cinco ligações são recebidas a cada dez minutos. Queremos determinar a probabilidade de que exatamente oito ligações sejam recebidas durante um intervalo de dez minutos.


Seja \( X \) a variável aleatória que representa o número de ligações recebidas em dez minutos. Supondo que as ligações cheguem de forma independente e a uma taxa média constante, \( X \) segue uma distribuição de Poisson com parâmetro \( \lambda = 5 \). A função de probabilidade é:

\[P(X = x) = \frac{e^{-\lambda}\lambda^x}{x!} \]

Substituindo \( x = 8 \) e \( \lambda = 5 \), obtemos:

\[P(X = 8) = \frac{e^{-5}5^8}{8!} \]

Temos:

\[P(X = 8) = \frac{e^{-5} \cdot 390625}{40320} \approx 0,0653 \]

Assim, a probabilidade de que exatamente oito ligações sejam recebidas em dez minutos é aproximadamente 0,065, ou 6,5%.


No entanto, os cálculos nem sempre são simples e, nesses casos, muitas vezes é mais conveniente usar tabelas de Poisson acumuladas. Nessas tabelas, cada entrada representa uma probabilidade acumulada até um certo valor de \( x \). Portanto, para encontrar a probabilidade de exatamente oito ligações, subtraímos a probabilidade acumulada até \( x = 7 \) da probabilidade acumulada até \( x = 8 \), já que ambos os valores incluem todos os resultados até seus respectivos limites.

\[P(X \le 8) = 0,9319, \quad P(X \le 7) = 0,8666 \]

A diferença entre eles dá:

\[P(X = 8) = 0,9319 - 0,8666 = 0,0653 \]

Portanto, a probabilidade de que exatamente oito ligações sejam recebidas durante um intervalo de dez minutos é aproximadamente 0,0653, o que significa que há cerca de \(6,5%\) de chance de observar essa contagem específica de ligações sob as condições supostas.

## Da distribuição binomial à distribuição de Poisson

A distribuição de Poisson pode ser obtida como uma forma limite da [distribuição binomial](<../binomial-distribution>) quando o número de tentativas se torna muito grande e a probabilidade de sucesso em cada tentativa se torna muito pequena. Imagine dividir um intervalo de tempo fixo \( T \) em \( n \) subintervalos menores, cada um de comprimento \( T/n \). Supomos que:

  * Em cada subintervalo, no máximo um evento pode ocorrer.
  * A probabilidade de ocorrência em qualquer subintervalo é proporcional ao seu comprimento: \[P(E_k) = \frac{\lambda}{n} \quad (k=1,2, \ldots, n) \] onde \( \lambda = cT \) representa o número esperado de eventos em todo o intervalo.
  * Todos os eventos são independentes entre si.


Sob essas condições, o número de eventos observados \( X \) segue uma distribuição binomial: \[P(X = x) = \binom{n}{x} p^x (1 - p)^{n - x} \quad \text{com } p = \frac{\lambda}{n} \]

Agora considere o [limite](<../limits>) quando \( n \) cresce indefinidamente e \( p \) se torna muito pequeno, mantendo seu produto \( n p = \lambda \) constante. Nesse limite, a expressão binomial se aproxima de:

\[p(x; \lambda) = P(X = x) = \frac{e^{-\lambda} \lambda^x}{x!} \]

que é exatamente a distribuição de Poisson. Vejamos a dedução formalmente:

\[P(X = x) = \binom{n}{x} \left(\frac{\lambda}{n}\right)^x \left(1 - \frac{\lambda}{n}\right)^{n - x} \]

\[= \frac{n!}{x!(n - x)!} \frac{\lambda^x}{n^x} \left(1 - \frac{\lambda}{n}\right)^n \left(1 - \frac{\lambda}{n}\right)^{-x} \]

À medida que \( n \) aumenta:

\[\left(1 - \frac{\lambda}{n}\right)^n \to e^{-\lambda}, \quad \frac{n!}{(n - x)! n^x} \to 1 \]

e assim obtemos o limite:

\[p(x; \lambda) = P(X = x) = \frac{e^{-\lambda} \lambda^x}{x!} \]

##### Essa relação de limite mostra que a distribuição de Poisson pode ser vista como uma aproximação da lei binomial para eventos raros que ocorrem de forma independente e pouco frequente ao longo do tempo ou do espaço.
