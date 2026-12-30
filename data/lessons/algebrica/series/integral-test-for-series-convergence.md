> Conteúdo adaptado de [Algebrica](https://algebrica.org/integral-test-for-series-convergence/), CC BY-NC 4.0

## O que é o teste da integral

Determinar a soma de uma [série](<../series>) infinita e avaliar sua convergência ou divergência nem sempre é simples. Vários métodos estão disponíveis para estudar a convergência, um dos quais envolve comparar a série a uma [integral imprópria](<../improper-integrals>). Este teste se aplica a [séries de termos positivos](<../series-with-positive-terms/>) e baseia-se no princípio de que a convergência da série pode ser determinada comparando-a ao comportamento de uma integral imprópria associada.


Seja \( f \) uma [função decrescente](<../increasing-and-decreasing-functions/>) positiva definida em \( [1, +\infty) \), como uma [função racional](<../rational-functions>) ou [polinomial](<../polynomial-function/>). Então a série

\[\sum_{n=1}^{\infty} f(n) \]

converge ou diverge se, e somente se, a integral imprópria

\[\int_{1}^{\infty} f(x) \, dx \]

fizer o mesmo, supondo que \( f \) seja [contínua](<../continuous-functions/>) em \( [1, +\infty). \)


![](/diagrams/algebrica/integral-test-series-1.png)

O gráfico ilustra a conexão entre uma série e uma integral imprópria, conforme enunciado pelo teste da integral.

  * A curva \( f(x) \) representa a [função](<../functions>) contínua.
  * A área cinza mostra uma parte da integral imprópria (a área sob a curva de \( x = 1 \) até algum \( x = n \)).
  * Os retângulos verticais representam os termos da série \( f(n) \), cada um com base 1 e altura \( f(n) \).


##### Esta visualização ajuda a comparar a soma discreta (a série) e a acumulação contínua (a integral). Como os retângulos superestimam ou subestimam a área dependendo do comportamento da função, a integral pode ser usada para determinar a convergência da série.

## Demonstração

Consideremos a soma parcial da série:

\[s_k = \sum_{n=1}^{k} f(n) \quad k \in \mathbb{N} \]

Esta representa a soma dos primeiros \( k \) termos da série \( \sum f(n) \). Como a série tem termos positivos, a [sequência](<../sequences>) de somas parciais \( {s_k} \) é crescente e admite um limite quando \( k \to \infty \):

\[\lim_{k \to +\infty} s_k = s \in [0, +\infty] \]

Assim como a série é definida pelo limite de suas somas parciais, a integral imprópria é definida como o limite da integral definida quando o limite superior tende ao infinito:

\[\lim_{k \to +\infty} \int_1^k f(x)\, dx = \int_1^{+\infty} f(x)\, dx \]

Pela linearidade da integral, e em particular por sua aditividade sobre intervalos adjacentes, podemos escrever:

\[\int_1^k f(x)\,dx = \sum_{n=1}^{k-1} \int_n^{n+1} f(x)\,dx \]

Isso vale porque a integral definida sobre \([1, k]\) pode ser decomposta em uma soma de integrais sobre os subintervalos de comprimento unitário \([n, n+1]\), que são disjuntos e consecutivos. Como \( f \) é suposta decrescente, obtemos a seguinte desigualdade para todo \( x \in [n, n+1] \):

\[f(n+1) \leq f(x) \leq f(n) \]

Aplicando a desigualdade dentro da integral, obtemos:

\[\int_n^{n+1} f(n+1)\,dx \leq \int_n^{n+1} f(x)\,dx \leq \int_n^{n+1} f(n)\,dx \]

Pelas propriedades das integrais definidas, o primeiro e o terceiro termos representam integrais de funções constantes. Portanto, as constantes podem ser colocadas em evidência fora das integrais, resultando em:

\[f(n+1) \leq \int_n^{n+1} f(x), dx \leq f(n) \]

Agora, somando essas desigualdades de \( n = 1 \) até \( k-1 \):

\[\sum_{n=1}^{k-1} f(n+1) \leq \sum_{n=1}^{k-1} \int_n^{n+1} f(x)\, dx \leq \sum_{n=1}^{k-1} f(n) \]

Tomando o limite quando \( k \to \infty \), obtemos:

\[\sum_{n=2}^{\infty} f(n) \leq \int_1^{\infty} f(x)\, dx \leq \sum_{n=1}^{\infty} f(n) \]

o que mostra que a integral imprópria está limitada entre duas versões da série que diferem apenas pelo primeiro termo \( f(1) \). Como a integral está entre duas versões da série que diferem apenas pelo primeiro termo, se a integral converge, a série também converge, e se a integral diverge, a série também diverge.

## Exemplo

Determine se a seguinte série converge ou diverge usando o teste da integral:

\[\sum_{n=2}^{\infty} \frac{1}{n \log n} \]


Primeiro, considere a função associada:

\[f(x) = \frac{1}{x \log x} \]

definida no intervalo \( x \geq 2 \). Esta função é positiva, contínua e decrescente em \( [2, +\infty) ,\) portanto as condições para usar o teste da integral estão satisfeitas.


Agora avaliamos a integral imprópria:

\[\int_2^{\infty} \frac{1}{x \log x} \, dx \]

Para calculá-la, use a [substituição](<../integration-by-substitution/>) \( u = \log x \), o que implica \( du = \frac{1}{x} dx \). A integral se torna:

\[\int_{\log 2}^{\infty} \frac{1}{u} \, du = \lim_{t \to \infty} \int_{\log 2}^{t} \frac{1}{u} \, du = \lim_{t \to \infty} [\log u]_{\log 2}^{t} = \infty \]

Como a integral diverge, o teste da integral nos diz que a série também diverge.

## Glossário

  * Série infinita: uma expressão da forma \( \sum_{n=1}^{\infty} a_n = a_1 + a_2 + a_3 + \dots \), em que \( a_n \) são os termos da série.

  * Convergência de uma série: uma série infinita converge se sua sequência de somas parciais se aproxima de um limite finito.

  * Divergência de uma série: uma série infinita diverge se sua sequência de somas parciais não se aproxima de um limite finito (ou vai ao infinito ou oscila).

  * Integral imprópria: uma integral definida em que pelo menos um dos limites de integração é infinito, ou o integrando tem uma descontinuidade dentro do intervalo de integração.

  * Função decrescente: uma função \( f(x) \) é decrescente em um intervalo se, para quaisquer \( x_1 < x_2 \) nesse intervalo, \( f(x_1) \geq f(x_2) .\)

  * Função contínua: uma função cujo gráfico pode ser desenhado sem levantar a caneta, ou seja, sem saltos ou quebras abruptas.

  * Soma parcial \( s_k \): a soma dos primeiros \( k \) termos de uma série infinita, denotada por \( s_k = \sum_{n=1}^{k} a_n \).

  * Limite de uma sequência: o valor do qual os termos de uma sequência se aproximam quando o índice tende ao infinito.

  * Aditividade das integrais: a propriedade de que a integral definida sobre um intervalo composto é a soma das integrais definidas sobre os subintervalos disjuntos que compõem o intervalo composto.
