> Conteúdo adaptado de [Algebrica](https://algebrica.org/harmonic-series/), CC BY-NC 4.0

## O que é uma série harmônica

A **série harmônica** é definida como a soma infinita:

\[\sum_{k=1}^{\infty} \frac{1}{k} \]

em que cada termo é o inverso de um [número natural](<../natural-numbers>). Apesar de os termos tenderem a zero, a [série](<../series>) diverge, ou seja, a soma cresce sem limite. Em particular, como a série harmônica é uma série de [termos positivos](<../series-with-positive-terms/>), pode-se mostrar que ela diverge para mais infinito. De fato, como a série tem termos positivos, o limite da sequência de suas somas parciais existe:

\[S = \lim_{n \to +\infty} s_n = \lim_{n \to +\infty} \sum_{k=1}^{n} \frac{1}{k} \]

À primeira vista, poderíamos pensar que, como \( n \to \infty \), os termos da série harmônica tendem a zero e, portanto, a própria série poderia convergir. No entanto, isso é um erro lógico: embora os termos \( \frac{1}{n} \) se aproximem de zero, eles não o fazem rápido o suficiente para que a série convirja.

![](/diagrams/algebrica/harmonic-series-1-2.png)

##### Aqui está o gráfico das somas parciais da série harmônica até \(n = 100.\) Como se pode ver, a curva sobe lentamente, mas sem cessar, confirmando que a série é divergente.


Há várias maneiras de demonstrar que a série harmônica diverge. Uma abordagem envolve o uso de [somas parciais](<../series/>), como mostrado a seguir:

\[\sum_{k=1}^{\infty} \frac{1}{k} = 1 + \frac{1}{2} + \left( \frac{1}{3} + \frac{1}{4} \right) + \left( \frac{1}{5} + \frac{1}{6} + \frac{1}{7} + \frac{1}{8} \right) + \cdots \]

Cada grupo contém o dobro de termos do grupo anterior. Observando que cada grupo acrescenta pelo menos \( \frac{1}{2} \) à soma, concluímos que a série como um todo cresce sem limite:

\[\sum_{k=1}^{\infty} \frac{1}{k} = \infty \]

Portanto, a série harmônica diverge.

Saber como a série harmônica e suas variantes se comportam é útil, pois o teste da comparação frequentemente nos permite relacionar uma série complexa a uma série harmônica para verificar se ela converge.

## Série harmônica generalizada (série-p)

Vamos considerar uma versão generalizada da série harmônica, em que o denominador é elevado a uma [potência](<../powers>) \( a \):

\[\sum_{k=1}^{\infty} \frac{1}{k^a} \]

Essa série, conhecida como **série harmônica generalizada**, tem uma característica adicional em relação à série harmônica padrão: sua convergência ou divergência depende do valor do expoente \( a \). Temos:

  * Se \( a > 1 \), a série converge.
  * Se \( a \leq 1 \), a série diverge.


Uma condição necessária para a convergência de uma série \( \sum a_k \) é que o termo geral tenda a zero:

\[\lim_{k \to \infty} a_k = 0. \]

Se essa condição não for satisfeita, isto é, se \( \lim_{k \to \infty} a_k \neq 0 \), então a série diverge. No caso da série harmônica generalizada com expoente \( a \leq 1 \), essa condição falha. Por exemplo, quando \( a = 0 \), os termos tornam-se constantes \( a_k = 1 \), e:

\[\lim_{k \to \infty} \frac{1}{k^0} = \lim_{k \to \infty} 1 = 1 \neq 0. \]

Portanto, a série diverge porque seu termo geral não tende a zero.


Quando \( a > 1 \), podemos aplicar o [teste da integral](<../integral-test-for-series-convergence/>) para determinar a convergência da série. Considerando a integral imprópria correspondente, temos:

\[\int_1^{\infty} \frac{1}{x^a} \, dx \]

Como \( a > 1 \), temos:

\[\int_1^{\infty} \frac{1}{x^a} \, dx = \lim_{t \to \infty} \int_1^t x^{-a} \, dx \]

Calculando a integral nos extremos, obtemos:

\[\lim_{t \to \infty} \left[ \frac{x^{1-a}}{1 - a} \right]_1^t = \lim_{t \to \infty} \left( \frac{t^{1 - a}}{1 - a} - \frac{1}{1 - a} \right) \]

Como \( a > 1 \), o expoente \( 1 - a < 0 \), logo \( t^{1 - a} \to 0 \). Portanto:

\[\int_1^{\infty} \frac{1}{x^a} \, dx = \frac{1}{a - 1} \]

que é finita. Assim, a série converge para todo \( a > 1 \).

## Série harmônica modificada por logaritmo

Por fim, consideremos a seguinte série:

\[\sum_{k=2}^{\infty} \frac{1}{k (\log^\alpha k)} \]

Esta é uma série dita **modificada por logaritmo**, em que a presença do termo [logarítmico](<../logarithms>) afeta a taxa com que a série converge ou diverge. A convergência da série depende do expoente \( \alpha \) no termo logarítmico:

  * Se \( \alpha > 1 \), a série converge.
  * Se \( \alpha \leq 1 \), a série diverge.


O somatório começa em \( k = 2 \) para evitar as singularidades em \( k = 0 \) (em que \( \log 0 \) é indefinido) e em \( k = 1 \) (em que \( \log 1 = 0 \), causando divisão por zero).


Para demonstrar a convergência, aplicamos o teste da integral imprópria. Consideramos a função:

\[f(x) = \frac{1}{x (\log x)^\alpha} \]

que é positiva, [contínua](<../continuous-functions/>) e [decrescente](<../increasing-and-decreasing-functions/>) para \( x \geq 2 \). Em seguida, calculamos a integral imprópria:

\[\int_2^{\infty} \frac{1}{x (\log x)^\alpha} \, dx \]

Usando a substituição \( u = \log x \), obtemos:

\[\int_2^{\infty} \frac{1}{x (\log x)^\alpha} \, dx = \int_{\log 2}^{\infty} \frac{1}{u^\alpha} \, du \]

Essa integral converge se e somente se \( \alpha > 1 \). Portanto, pelo teste da integral, a série converge se e somente se \( \alpha > 1 \).

## Exemplo

Vamos determinar a natureza da seguinte série:

\[\sum_{n=2}^{\infty} \frac{1}{n \sqrt{\log n}} \]


Observamos que essa série tem a forma geral:

\[\sum_{n=2}^{\infty} \frac{1}{n (\log n)^\alpha} \]

com \( \alpha = \frac{1}{2} \). Esta é conhecida como uma série harmônica modificada por logaritmo. De acordo com os resultados conhecidos, a série converge se e somente se \( \alpha > 1 \).

Como \( \alpha = \frac{1}{2} < 1 \), a série diverge.

Concluímos que a série diverge por comparação com uma série harmônica divergente modificada por um termo logarítmico.
