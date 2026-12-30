> Conteúdo adaptado de [Algebrica](https://algebrica.org/big-o-notation/), CC BY-NC 4.0

## O que é a notação Big O

O símbolo \( O(x) \), comumente conhecido como big O de \( x \), faz parte da família dos símbolos de Landau. Ele representa o conceito de cotas superiores [assintóticas](<../asymptotes/>), indicando que uma [função](<../functions>) não cresce mais rápido que outra função quando a entrada se aproxima de um [limite](<../limits>) especificado. Formalmente, ele indica que a razão entre as duas funções permanece limitada quando a entrada se aproxima do limite.

Sejam \(f(x)\) e \(g(x)\) duas funções definidas em um conjunto \(A\), e seja \(x_0\) um ponto de acumulação de \(A\). Se existirem constantes positivas \(M\) e \(\delta\) tais que, para todo \(x\) em uma vizinhança de \(x_0\) (excluindo o próprio \(x_0\)), tenhamos \(|f(x)| \leq M|g(x)|\), então dizemos que \(f(x)\) é big O de \(g(x)\) quando \(x\) se aproxima de \(x_0\). Em símbolos:

\[\exists \, M > 0, \, \delta > 0 : |x - x_0| < \delta \rightarrow |f(x)| \leq M|g(x)| \quad \rightarrow \quad f(x) = O_{x_0}(g(x))\]

Essa notação indica que \(f(x)\) cresce assintoticamente não mais rápido que \(g(x)\) nas proximidades de \(x_0\). Para ilustrar essa definição, sejam \( f(x) = 3x^2 + 2x + 1 \) e \( g(x) = x^2 \). O gráfico exibe \( f(x) \) juntamente com \( 6x^2 = M \cdot g(x) \), que serve como a cota superior assintótica.

![](/diagrams/algebrica/big-o-notation-1.png)

Para todo \( x \geq 1 \), a curva \( f(x) \) permanece inteiramente abaixo de \( 6x^2 \). Embora ambas as curvas apresentem a mesma taxa de crescimento, \( f(x) \) não ultrapassa sua cota. Essa relação representa a interpretação geométrica de \( f(x) = O(x^2) \).

## Exemplo

Para tornar o conceito mais claro, consideremos um exemplo simples. Considere a função \(f(x) = 3x^2 + 2x + 1\) quando \(x \to \infty\). Queremos mostrar que \(f(x) = O(x^2)\).

Para valores grandes de \(x\), podemos analisar:

\[\frac{3x^2 + 2x + 1}{x^2} = 3 + \frac{2}{x} + \frac{1}{x^2}\]

Quando \(x \to \infty\), essa razão se aproxima de 3. Mais precisamente, para \(x \geq 1\):

\[\frac{3x^2 + 2x + 1}{x^2} = 3 + \frac{2}{x} + \frac{1}{x^2} \leq 3 + 2 + 1 = 6\]

Portanto, podemos escolher \(M = 6\) e concluir:

\[3x^2 + 2x + 1 = O(x^2) \quad \text{quando} \quad x \to \infty\]

Vamos explorar por que isso acontece. Se compararmos \(f(x) = 3x^2 + 2x + 1\) e \(g(x) = x^2\) quando \(x\) tende ao infinito, observamos que \(f(x)\) cresce no máximo tão rápido quanto um múltiplo constante de \(x^2\).

Aqui estão alguns exemplos:

  * Se \(x = 10\), então \(f(x) = 300 + 20 + 1 = 321\) e \(6x^2 = 600\).
  * Se \(x = 100\), então \(f(x) = 30000 + 200 + 1 = 30201\) e \(6x^2 = 60000\).
  * Se \(x = 1000\), então \(f(x) = 3000000 + 2000 + 1 = 3002001\) e \(6x^2 = 6000000\).


Como esses exemplos mostram, \(f(x)\) é sempre limitada superiormente por \(6x^2\) para \(x \geq 1\). Essa é a ideia central por trás da notação big O: ela captura o fato de que uma função cresce no máximo tão rápido quanto outra (a menos de um fator constante) quando a entrada se aproxima de um determinado valor.

## O significado de \( O(1) \)

O símbolo \(O(1)\) representa a classe das funções que permanecem limitadas quando \(x\) se aproxima de um ponto específico \(x_0\). Em outras palavras, dizemos que uma função \(f(x)\) pertence a \(O(1)\) quando ela permanece limitada em relação a uma constante quando \(x \to x_0\). Formalmente, escrevemos \(f(x) = O(1)\) quando \(x \to x_0\) se, e somente se:

\[\exists M > 0, \delta > 0 : |x - x_0| < \delta \Rightarrow |f(x)| \leq M\]

O conjunto de todas as funções que pertencem a \(O(1)\) pode ser descrito da seguinte forma:

\[O_{x_0}(1) = \left\lbrace f : B(x_0, \delta) \setminus {x_0} \to \mathbb{R} ,\Big|, \exists M > 0 : |f(x)| \leq M \text{ para } x \text{ próximo de } x_0 \right\rbrace \]

Na prática, essa expressão é usada para descrever o conceito de \(O(1)\) especificando que:

  * As funções consideradas devem estar definidas em uma vizinhança de \(x_0\), excluindo o próprio ponto \(x_0\).
  * A função deve permanecer limitada quando \(x\) se aproxima de \(x_0\).
  * A notação \(O(1)\) representa o conjunto de todas as funções que são limitadas em relação a uma constante, especificamente a 1.
  * O símbolo \(B(x_0, \delta)\) denota uma vizinhança aberta de \(x_0\) com raio \(\delta\), onde a função está definida.


## Exemplo 1

Consideremos a função:

\[f(x) = \frac{\sin(x)}{x} \quad \text{quando} \quad x \to 0\]

Usando a expansão de Taylor de \(\sin(x)\) próximo de zero, quando \(x \to 0\), temos:

\[\sin(x) = x - \frac{x^3}{6} + O(x^5) \]

Dividindo ambos os lados por \(x\), quando \(x \to 0\), obtemos:

\[\frac{\sin(x)}{x} = 1 - \frac{x^2}{6} + O(x^4) \]

Agora observe que o termo \(\dfrac{x^2}{6}\) e o resto \(O(x^4)\) permanecem ambos limitados quando \(x \to 0\). Portanto, quando \(x \to 0\) podemos escrever:

\[\frac{\sin(x)}{x} = O(1)\]

Essa expressão mostra que a função permanece limitada nas proximidades de \(x = 0\), embora a função tenha uma singularidade removível nesse ponto

## Exemplo 2

A notação big O surge frequentemente no contexto das expansões de Taylor para caracterizar o termo do resto. Por exemplo, considere a expansão de Taylor de \( \cos(x) \) próximo de zero:

\[\cos(x) = 1 - \frac{x^2}{2} + \frac{x^4}{24} - \cdots \]

Truncando a série após o segundo termo, obtém-se um resto que é limitado por um múltiplo constante de \( x^4 \) para \( x \) próximo de zero. Portanto, ele pode ser expresso como:

\[\cos(x) = 1 - \frac{x^2}{2} + O(x^4) \quad \text{quando} \quad x \to 0 \]

Isso significa que existe uma constante \( M > 0 \) tal que:

\[\left| \cos(x) - 1 + \frac{x^2}{2} \right| \leq M x^4 \]

para todo \( x \) em uma vizinhança de zero. Como o próximo termo da série é \( x^4/24 \), segue que \( M = 1/24 \) é suficiente para \( x \) suficientemente pequeno. Essa aplicação da notação big O é comum em análise: em vez de reter toda a série infinita, mantêm-se apenas os termos de interesse, e todas as contribuições de ordem superior são incorporadas em um único termo de resto \( O(x^n) \).

## Propriedades

Uma propriedade fundamental da notação big O é que, por definição, se \(g(x) = O(f(x))\) quando \(x \to x_0\), então a razão entre as duas funções permanece limitada. Em termos formais:

\[\limsup_{x \to x_0} \left|\frac{O(f(x))}{f(x)}\right| < \infty\]


Multiplicar uma função por uma constante não nula não altera seu comportamento assintótico na notação big O. Para qualquer constante \(c \neq 0\) e função \(g(x)\), quando \(x \to x_0\), temos:

\[O(c \cdot g(x)) = O(g(x))\] \[c \cdot O(g(x)) = O(g(x))\]

##### Isso mostra que a notação big O absorve fatores constantes: multiplicar por um fator constante não nulo não afeta a cota superior assintótica nas proximidades de \(x_0\).


Os termos big O também se comportam de maneira previsível sob adição. A soma de dois termos big O da mesma função permanece um termo big O dessa função. Formalmente, quando \(x \to x_0\):

\[O(f(x)) + O(f(x)) = O(f(x))\]

##### Isso significa que somar duas funções, cada uma assintoticamente limitada por \(f(x)\), resulta em uma soma que ainda é assintoticamente limitada por \(f(x)\) (possivelmente com uma constante maior).


Ao multiplicar um termo big O por uma função, o resultado é um novo termo big O em que o comportamento assintótico se ajusta de acordo. Especificamente, para funções \(f(x)\) e \(g(x)\), quando (x \to x_0):

\[f(x) , O(g(x)) = O(f(x)g(x))\]

Por exemplo, se \(g(x) = x\) e \(O(g(x)) = O(x)\), então multiplicando por \(f(x) = x^2\) obtemos:

\[x^2 \cdot O(x) = O(x^3)\]


Outra propriedade importante da notação big O envolve potências de funções. Se uma função \(f(x)\) é assintoticamente limitada por \(g(x)\) quando \(x \to x_0\), então elevar ambas as funções à mesma potência positiva preserva a relação big O. Formalmente, para \(a > 0\), se \(f(x) = O(g(x)\) quando \(x \to x_0\), então:

\[[f(x)]^a = O([g(x)]^a)\]

Essa propriedade mostra que a cota superior assintótica se ajusta de forma consistente sob potências positivas: se \(f(x)\) é limitada por um múltiplo de \(g(x)\), então \([f(x)]^a\) também é limitada por um múltiplo de \([g(x)]^a\) quando \(x \to x_0\). Por exemplo, se \(f(x) = O(x)\) quando \(x \to \infty\), então quando \(x \to \infty\) temos:

\[[f(x)]^2 = O(x^2)\]


A notação big O demonstra a propriedade de transitividade. Especificamente, se \( f(x) = O(g(x)) \) e \( g(x) = O(h(x)) \) quando \( x \to x_0 \), então:

\[f(x) = O(h(x)) \quad \text{quando} \quad x \to x_0 \]

A demonstração é direta. Por hipótese, existem constantes positivas \( M_1 \) e \( M_2 \), bem como uma vizinhança de \( x_0 \), tais que \( |f(x)| \leq M_1|g(x)| \) e \( |g(x)| \leq M_2|h(x)| \) valem simultaneamente.

Combinando essas desigualdades, obtemos \( |f(x)| \leq M_1 M_2 |h(x)| \), logo \( f(x) = O(h(x)) \) com constante \( M = M_1 M_2 \). Por exemplo, \( x^3 = O(x^4) \) e \( x^4 = O(x^5) \) quando \( x \to \infty \), então, por transitividade, \( x^3 = O(x^5) \) quando \( x \to \infty \).

##### A transitividade permite encadear cotas assintóticas: se \( f \) é limitada por \( g \) e \( g \) é limitada por \( h \), então \( f \) também é limitada por \( h \).

## Relação com a notação little-o

É importante observar a relação entre a notação big O e a [notação little-o](<../little-o-notation/>).

  * Se \(f(x) = o(g(x))\), então \(f(x) = O(g(x))\): little-o implica big O.
  * A recíproca não é necessariamente verdadeira: \(f(x) = O(g(x))\) não implica \(f(x) = o(g(x))\). Por exemplo, \(f(x) = x\) e \(g(x) = x\) satisfazem \(f(x) = O(g(x))\), mas não \(f(x) = o(g(x))\) quando \(x \to \infty\), pois \(\lim_{x \to \infty} \frac{x}{x} = 1 \neq 0.\)


## Referências selecionadas

  * **MIT**. [Big O Notation](https://web.mit.edu/16.070/www/lecture/big_o.pdf)

  * **University of Illinois, A. J. Hildebrand**. [Asymptotic Notations](https://faculty.math.illinois.edu/~hildebr/595ama/ama-ch2.pdf)

  * **Rice University, J. A. Dobelman**. [Big O and Little o](https://www.stat.rice.edu/~dobelman/notes_papers/math/big_O.little_o.pdf)

  * **Simon Fraser University, R. Lockhart**. [Landau Notation: Big O and Little o](https://www.sfu.ca/~lockhart/richard/830/20_3/lectures/Landau/web.pdf)
