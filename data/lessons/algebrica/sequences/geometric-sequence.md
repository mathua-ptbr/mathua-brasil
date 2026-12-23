> Conteúdo adaptado de [Algebrica](https://algebrica.org/geometric-sequence/), CC BY-NC 4.0

## O que é uma progressão geométrica

Uma [sequência](<../sequences>) \( a_n \) é chamada de **progressão geométrica** se for composta por números dispostos de tal forma que a razão entre qualquer termo e o anterior seja constante. Ela é caracterizada por termos da forma:

\[a_1, a_2, \ldots, a_n \quad \text{com} \quad \frac{a_n}{a_{n-1}} = r \]

  * Por convenção, o primeiro termo de uma progressão geométrica é normalmente indexado com \( n = 1 \).
  * \( r \) representa a razão entre dois termos consecutivos de uma progressão geométrica e é conhecida como razão da progressão.
  * Se \( r > 1 \), a progressão é crescente ([exponencialmente](<../exponential-function/>)).
  * Se \( 0 < r < 1 \), a progressão é decrescente em direção a zero.
  * Se \( r = 1 \), a progressão é constante.
  * Se \( r < 0 \), a progressão alterna de sinal.


Consideremos, por exemplo, a sequência de termo geral:

\[a_n = 3 \cdot 2^{n-1}\]

Essa sequência é uma progressão geométrica que começa em 3, em que cada termo é obtido multiplicando o anterior por \( r = 2 \).

![](/diagrams/algebrica/geometri-sequence-1.png)


Uma progressão geométrica também pode ser definida de forma recursiva, ou seja, cada termo é determinado a partir do anterior. A definição recursiva é dada por:

\[\begin{cases} a_1 = a \\\\[0.5em] a_n = a_{n-1} \cdot r \quad \text{para } n \geq 2 \end{cases} \]

  * \( a \in \mathbb{R} \) é o primeiro termo,
  * \( r \in \mathbb{R} \) é a razão da progressão,
  * \( a_n \) é o termo geral da sequência.


![](/diagrams/algebrica/geometri-sequence-2-1.png)

Uma progressão geométrica exibe um padrão característico de crescimento exponencial, em que a razão entre termos consecutivos permanece constante, levando a aumentos (ou reduções) rápidos de magnitude.

##### Uma [progressão aritmética](<../arithmetic-sequence/>), por outro lado, exibe um padrão característico de crescimento linear, em que a diferença entre termos consecutivos permanece constante, resultando em um aumento (ou redução) constante ao longo do tempo.


Em uma progressão geométrica, cada termo \( a_n \) é obtido multiplicando o primeiro termo \( a_1 \) pela razão \( r \) elevada à potência \( (n - 1) \). Isso fornece a fórmula geral do \( n \)-ésimo termo:

\[a_n = a_1 \cdot r^{n - 1} \quad \text{para } n \geq 1 \]

Essa fórmula permite calcular qualquer termo da sequência diretamente, sem conhecer ou listar todos os anteriores.

A principal diferença entre a forma explícita e a forma recursiva de uma sequência está em como cada termo é definido:

  * Na forma explícita, cada termo \( a_n \) é definido diretamente como uma função de \( n \).  
Você pode calcular qualquer termo de forma independente, sem precisar dos anteriores.

  * Na forma recursiva, cada termo \( a_n \) é definido com base em um ou mais termos anteriores da sequência. Para calcular um determinado termo, é preciso conhecer antes os termos que o precedem.


**Exemplo**

Vamos definir uma progressão geométrica com primeiro termo \( a_1 = 2 \) e razão ( r = 3 ). Usamos a fórmula:

\[a_n = a_1 \cdot r^{n - 1} \]

Substituímos os valores:

\[a_n = 2 \cdot 3^{n - 1} \]

Agora calculamos os primeiros termos:

  * \( a_1 = 2 \)
  * \( a_2 = 2 \cdot 3^1 = 6 \)
  * \( a_3 = 2 \cdot 3^2 = 18 \)
  * \( a_4 = 2 \cdot 3^3 = 54 \)
  * \( a_5 = 2 \cdot 3^4 = 162 \)


A sequência resultante é: \[2,\ 6,\ 18,\ 54,\ 162,\ \dots \]

## Soma dos \( n \) termos de uma progressão geométrica

A soma \( S_n \) dos primeiros \( n \) termos \( a_1, a_2, \dots, a_n \) de uma progressão geométrica é dada pela fórmula:

\[S_n = a_1 \cdot \frac{1 - r^n}{1 - r} \quad \text{para } r \neq 1 \]

Essa fórmula permite calcular rapidamente a soma total de um número finito de termos de uma progressão geométrica. Por exemplo, considere a progressão geométrica:

\[2,\ 4,\ 8,\ 16,\ 32 \]

Queremos calcular a soma dos primeiros 5 termos (\( n = 5 \)). Usando a fórmula, temos:

\[S_5 = 2 \cdot \frac{1 - 2^5}{1 - 2} = 2 \cdot \frac{1 - 32}{-1} = 2 \cdot 31 = 62 \]

## Comportamento no limite de uma progressão geométrica

Em relação aos [limites](<../limits>) de uma progressão geométrica, observamos o seguinte comportamento:

  * Ela diverge para \( +\infty \) se \( r > 1 \).
  * Ela é constante (ou seja, \( a_n = a_0 \) para todo \( n \in \mathbb{N} \)) se \( q = 1 \), e portanto \(\lim_{n \to +\infty} a_n = a_0 = 1.\)
  * Ela é infinitesimal se \( |r| < 1 \), ou seja, os termos se aproximam de zero.
  * Ela é oscilante (irregular) se \( r \leq -1 \), devido à alternância de sinais e ao crescimento ilimitado.


A progressão mostrada anteriormente:

\[a_n = 2 \cdot 3^{n - 1} \]

diverge porque a razão entre seus termos é \( r = 3 \), que satisfaz \( r > 1 \). Como resultado, os termos crescem exponencialmente e tendem a \( +\infty \) à medida que \( n \) aumenta.


Consideremos, por exemplo, a progressão geométrica mostrada na figura:

\[a_n = (-2)^{n - 1} \]

Expandindo a sequência, observamos que a razão é \( r = -2 \), que satisfaz \( r \leq -1 \). Como resultado, a sequência apresenta um comportamento oscilante irregular, alternando o sinal de cada termo enquanto os valores absolutos crescem exponencialmente.

![](/diagrams/algebrica/geometri-sequence-3-2.png)
