> Conteúdo adaptado de [Algebrica](https://algebrica.org/uniform-continuity/), CC BY-NC 4.0

# Continuidade Uniforme

## Introdução

A [continuidade comum](<../continuous-functions/>) descreve o comportamento local de uma [função](<../functions/>), em que pequenas variações na entrada próximas a cada ponto resultam em pequenas variações na saída. Essa propriedade pode depender do ponto específico e, em muitos contextos, é necessária uma forma mais robusta de continuidade para garantir a regulação consistente das oscilações em todo o [domínio](<../determining-the-domain-of-a-function/>). A continuidade uniforme atende a essa necessidade ao exigir que uma única tolerância para as variações da entrada seja válida em todos os pontos do conjunto.

Essa propriedade de estabilidade leva a várias consequências importantes:

  * Funções contínuas podem ser estendidas de subconjuntos densos para seus fechos.
  * As operações de [integração](<../indefinite-integrals/>) e [limite](<../limits/>) comportam-se de maneira controlada e previsível.
  * Oscilações descontroladas próximas ao infinito são evitadas sempre que o domínio é compacto.


###### As oscilações referem-se à variação dos valores de saída de uma função em uma dada região, especificamente o quanto a função sobe e desce dentro de uma pequena porção do domínio. Por exemplo, a função \(\sin(1/x)\) próxima da origem exibe oscilações infinitas dentro de qualquer intervalo pequeno, o que torna seu comportamento cada vez mais difícil de controlar.

## Definição

Considere uma função \( f : A \subset \mathbb{R} \to \mathbb{R} \). A função é uniformemente contínua em \( A \) se, para todo \( \varepsilon > 0 \), existe um \( \delta > 0 \) tal que, para todos \( x, y \in A \), vale a seguinte implicação:

\[|x - y| < \delta \to |f(x) - f(y)| < \varepsilon \]

A característica essencial dessa definição é que o valor de \( \delta \) depende apenas de \( \varepsilon \), e não dos pontos particulares \( x \) e \( y \). O mesmo \( \delta \) deve ser válido para todo par de pontos do domínio.

![Continuidade uniforme.](/diagrams/algebrica/uniform-continuity-1.png)

O gráfico mostra a natureza global da condição, destacando que o mesmo \( \delta \) controla a variação da função em todo o domínio. Especificamente, sempre que \( |x - y| < \delta \), segue que \( |f(x) - f(y)| < \varepsilon \) para todos \( x, y \in A \).


A distinção entre [continuidade](https://algebrica.org/continuous-functions/) e continuidade uniforme fica clara ao comparar com a definição padrão de continuidade em um ponto \( x_0 \). Uma função é contínua em \( x_0 \) se, para todo \( \varepsilon > 0 \), existe um \( \delta > 0 \), que pode depender de \( x_0 \), tal que:

\[|x - x_0| < \delta \to |f(x) - f(x_0)| < \varepsilon \]

A distinção está na dependência de \( \delta \):

  * Para a continuidade comum, \( \delta \) pode variar com cada ponto do domínio.
  * Para a continuidade uniforme, um único valor de \( \delta \) é válido para todos os pontos do conjunto.


## Teorema de Heine–Cantor

O teorema de Heine–Cantor estabelece as condições sob as quais a continuidade implica continuidade uniforme. Especificamente, em conjuntos compactos, a propriedade local da continuidade é suficiente para garantir a existência de um único parâmetro global de controle \( \delta \) aplicável a todo o domínio.

Seja \( K \subset \mathbb{R} \) um conjunto compacto. Se uma função \( f : K \to \mathbb{R} \) é contínua em \( K \), então ela é uniformemente contínua em \( K \). Em particular, como a compacidade em \( \mathbb{R} \) é equivalente ao conjunto ser fechado e limitado, o teorema admite a seguinte formulação equivalente:

Se \( f : [a,b] \to \mathbb{R} \) é contínua em um intervalo fechado e limitado \( [a,b] \), então \( f \) é uniformemente contínua em \( [a,b] \).

###### O teorema identifica a compacidade como a propriedade estrutural precisa do domínio que impede que a continuidade local degenere em comportamento puramente pontual, garantindo, em vez disso, uma forma global de regularidade.

## Caracterização sequencial

A continuidade uniforme pode ser formulada de maneira equivalente em termos de [sequências](<../sequences/>). Especificamente, uma função \( f : A \to \mathbb{R} \) é uniformemente contínua em \( A \) se, e somente se, para todo par de sequências \( (x_n) \) e \( (y_n) \) em \( A \) que satisfazem \(|x_n - y_n| \to 0\), também temos:

\[|f(x_n) - f(y_n)| \to 0 \]

Essa formulação destaca que funções uniformemente contínuas preservam a proximidade infinitesimal entre sequências, o que também explica por que elas levam [sequências de Cauchy](<../cauchy-sequence/>) em sequências de Cauchy.

###### Esse critério é particularmente útil para estabelecer que uma função não é uniformemente contínua, como mostrado no Exemplo 1.

## Exemplo 1

Considere a função \( f(x) = x^2 \) no intervalo \( \mathbb{R} \). Essa função é contínua em todos os pontos, pois é um [polinômio](<../polynomials/>), mas não é uniformemente contínua em \( \mathbb{R} \). A razão é que a função cresce cada vez mais rápido à medida que \( |x| \) aumenta. Para pontos distantes da origem, mesmo uma pequena variação em ( x ) pode produzir uma grande variação em \( f(x) \) e nenhum \( \delta \) único pode controlar esse comportamento simultaneamente em toda a reta real.

Em contrapartida, quando a função é restrita a um intervalo fechado e limitado \( [a, b] \), ela se torna uniformemente contínua. Nesses domínios, o crescimento da função é efetivamente limitado. Isso pode ser tornado preciso usando a caracterização sequencial e considerando as sequências definidas por \( x_n = n + \frac{1}{n} \) e \( y_n = n. \) A diferença entre essas sequências é dada por:

\[|x_n - y_n| = \frac{1}{n} \to 0\]

A diferença entre as imagens dessas sequências sob a função satisfaz:

\[|f(x_n) - f(y_n)| = \left(n + \frac{1}{n}\right)^2 - n^2 = 2 + \frac{1}{n^2} \to 2\]

Como \( |f(x_n) - f(y_n)| \) não tende a zero, a função falha no critério sequencial para continuidade uniforme, portanto, a função não é uniformemente contínua em \( \mathbb{R} \).


Esse exemplo esclarece a relação entre continuidade e continuidade uniforme. Em termos gerais, temos:

  * A continuidade não implica continuidade uniforme. Uma função pode ser contínua em todos os pontos de seu domínio sem satisfazer um único \( \delta \) global que funcione uniformemente para todos os pares de pontos.

  * A continuidade uniforme, no entanto, é uma condição mais forte. Se uma função é uniformemente contínua em \( A \), então ela é necessariamente contínua em todos os pontos de \( A \).


## Continuidade de Lipschitz

Uma forma particular de continuidade uniforme é a continuidade de Lipschitz. Dizemos que uma função \( f : A \subset \mathbb{R} \to \mathbb{R} \) é lipschitziana em \( A \) se existe uma constante \( L > 0 \), chamada constante de Lipschitz, tal que, para todos ( x,y \in A ), temos:

\[|f(x) - f(y)| \le L |x - y| \]

Essa condição garante que pontos próximos são levados a valores próximos e estabelece uma limitação linear global sobre a oscilação da função: a variação da saída é proporcional à variação da entrada. A mesma constante \( L \) deve funcionar em todo o domínio. A implicação para a continuidade uniforme segue diretamente. Dado qualquer \( \varepsilon > 0 \), escolher \( \delta = \varepsilon / L \) garante que:

\[|x - y| < \delta \to |f(x) - f(y)| \le L |x - y| < L \delta = \varepsilon \]

Portanto, toda função lipschitziana é uniformemente contínua.

No entanto, a recíproca não vale em geral. Uma função pode ser uniformemente contínua sem satisfazer nenhuma limitação linear global dessa forma. Assim, a continuidade de Lipschitz constitui uma condição estritamente mais forte.

Um critério útil relaciona a continuidade de Lipschitz à [diferenciabilidade](<../derivatives/>). Se uma função \( f \) é diferenciável em um intervalo e sua derivada é limitada, isto é, existe \( M > 0 \) tal que, para todo \( x \) no intervalo:

\[|f'(x)| \le M \]

Então, pelo [Teorema do Valor Médio](<../lagrange-theorem/>), \( f \) é lipschitziana com constante de Lipschitz \( L = M \). Para quaisquer dois pontos \( x, y \) no intervalo, existe \( c \) entre eles tal que:

\[f(x) - f(y) = f'(c)(x - y) \]

Tomando [valores absolutos](<../absolute-value/>), obtemos \( |f(x) - f(y)| \leq M|x - y| \), que é a condição de Lipschitz com constante \( L = M \).

###### Geometricamente, a continuidade de Lipschitz restringe a inclinação do gráfico. As inclinações de todas as retas secantes são uniformemente limitadas em módulo por \( L \). Assim, a função não pode oscilar mais rapidamente do que uma taxa linear fixa.

## Exemplo 2

###### O teorema de Heine–Cantor garante a continuidade uniforme sempre que o [domínio](<../determining-the-domain-of-a-function/>) é compacto. No entanto, a compacidade é uma condição suficiente, mas não necessária, e a continuidade uniforme também pode valer em domínios que não são compactos. Este exemplo demonstra essa situação.

Considere a função \( f(x) = \sin(x) \) definida em toda a reta real \( \mathbb{R} \). O domínio é ilimitado e não compacto, então a continuidade uniforme não é garantida a priori e deve ser verificada diretamente.

Dado \( \varepsilon > 0 \) e \( x, y \in \mathbb{R} \) arbitrários, o objetivo é encontrar um único \( \delta > 0 \), dependendo apenas de \( \varepsilon \), tal que, sempre que \( |x - y| < \delta \), segue que \( |\sin(x) - \sin(y)| < \varepsilon \). Aplicando a [identidade de soma para produto](<../trigonometric-identities/>), obtemos:

\[|\sin(x) - \sin(y)| = 2\left|\cos\\!\left(\frac{x+y}{2}\right)\sin\\!\left(\frac{x-y}{2}\right)\right|\]

Como \( |\cos(\cdot)| \leq 1 \) em todos os pontos, isso se simplifica para:

\[|\sin(x) - \sin(y)| \leq 2\left|\sin\\!\left(\frac{x-y}{2}\right)\right|\]

Aplicando a desigualdade padrão \( |\sin(t)| \leq |t| \), válida para todo \( t \in \mathbb{R} \), obtemos:

\[|\sin(x) - \sin(y)| \leq 2 \cdot \frac{|x - y|}{2} = |x - y|\]

Isso satisfaz a condição de Lipschitz com constante \( L = 1 \), que vale para todo par de pontos em \( \mathbb{R} \) sem restrição. Escolhendo \( \delta = \varepsilon \), sempre que \( |x - y| < \delta \), segue que:

\[|\sin(x) - \sin(y)| \leq |x - y| < \delta = \varepsilon\]

Aqui, \( \delta \) depende apenas de \( \varepsilon \), portanto, \( f \) é uniformemente contínua em \( \mathbb{R} \).

###### A razão subjacente é geométrica: a [função seno](<../sine-function/>) oscila indefinidamente, mas suas oscilações permanecem permanentemente limitadas em amplitude, e sua inclinação nunca excede um em valor absoluto, pois \( |f'(x)| = |\cos(x)| \leq 1 \) em todos os pontos. Essa limitação global sobre a taxa de variação impede o crescimento descontrolado observado no Exemplo 1 e garante que um \( \delta \) uniforme seja atingível em toda a reta real.

## Resumo  
  
---  
A continuidade pontual não implica continuidade uniforme.  
A continuidade uniforme implica continuidade pontual.  
A continuidade de Lipschitz implica continuidade uniforme.  
  
## Referências selecionadas

  * **MIT, S. Rodriguez**. [Uniform Continuity and Derivative](https://ocw.mit.edu/courses/18-100a-real-analysis-fall-2020/mit18_100af20_lec17.pdf)

  * **University of Wisconsin–Madison, J.W. Robbin**. [Continuity and Uniform Continuity](https://people.math.wisc.edu/~jwrobbin/521dir/cont.pdf)

  * **University of Maryland, D. Cellarosi**. [Uniform Continuity](https://www.math.umd.edu/~immortal/MATH410/lecturenotes/ch3-4.pdf)

  * **University of California, N. Donaldson**. [Continuity and Uniform Continuity](https://www.math.uci.edu/~ndonalds/math140b/1contrev.pdf)

  * **Michigan State University, J. Shapiro**. [Notes on Uniform Continuity](https://users.math.msu.edu/users/shapiro/Teaching/classes/320/Handouts/Unif_contin_notes.pdf)
