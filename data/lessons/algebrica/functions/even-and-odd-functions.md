> Conteúdo adaptado de [Algebrica](https://algebrica.org/even-and-odd-functions/), CC BY-NC 4.0

## Comportamento de uma função

Ao analisar o comportamento de uma [função](<../functions>), é útil investigar se a função apresenta simetria em relação aos eixos coordenados. Nesse contexto, as funções podem ser classificadas como **pares**, apresentando simetria em relação ao eixo \(y\), ou **ímpares**, exibindo simetria em relação à origem. Em geral, uma função pode ser:

  * par
  * ímpar
  * nem par nem ímpar


## Função par

Mais especificamente, suponha que temos uma função \( f(x): \mathbb{R} \rightarrow \mathbb{R} \), e seja \( D \subseteq \mathbb{R} \) o seu [domínio](<../determining-the-domain-of-a-function/>). Dizemos que a função \( f \) é **par** se a seguinte condição for satisfeita:

\[f(x) = f(-x) \quad \text{para todo } x \in D \]

![](/diagrams/algebrica/even-odd-functions-1.png)

Como mostra a figura, a função \( f(x) = x^2 \) é uma [parábola](<../parabola>) simétrica em relação ao eixo \(y\). Em geral, funções da forma \( f(x) = x^4 \), \( x^6 \), ou mais geralmente \( x^{2n} \), em que o expoente é par, são exemplos de funções pares.

![](/diagrams/algebrica/even-odd-functions-2-1.png)

Outro exemplo de função par é a [função cosseno](<../cosine-function>). Trata-se de uma função periódica de período \( 2\pi \), e seu gráfico é simétrico em relação ao eixo \(y\). De fato, é fácil verificar que: \[\cos(\pi) = \cos(-\pi) = -1 \]

Outra função par é a [função valor absoluto](<../absolute-value-function/>).


De modo mais geral, ao considerar a família de funções da forma \(f(x) = x^{n}\) com \(n \in \mathbb{N},\) a paridade da função é inteiramente determinada pelo expoente: a função se comporta como uma função par sempre que \(n\) é um [número inteiro](<../integers/>) par, enquanto se comporta como uma função ímpar sempre que \(n\) é ímpar.

## Integral definida de função par

Uma das consequências úteis de uma função ser par é a simplificação que ela permite em [integrais definidas](<../definite-integrals/>) sobre intervalos simétricos. Se \( f(x) \) é uma função [contínua](<../continuous-functions/>) e par, então seu gráfico é simétrico em relação ao eixo \(y\).

Essa simetria influencia diretamente a forma como calculamos integrais definidas sobre intervalos da forma \([ -a, a ]\). Especificamente, vale a seguinte identidade:

\[\int_{-a}^{a} f(x),dx = 2\int_0^a f(x),dx \]

![](/diagrams/algebrica/definite-integrals-5.png)

Ou seja, a área total sob a curva de \(-a\) a \(a\) é simplesmente o dobro da área de 0 a (a). Isso funciona porque a parte do gráfico no lado negativo do eixo \(x\) é uma imagem espelhada do lado positivo e contribui com o mesmo valor para a integral.

## Função ímpar

Suponha que temos uma função \( f(x): \mathbb{R} \rightarrow \mathbb{R} \), e seja \( D \subseteq \mathbb{R} \) o seu domínio. Dizemos que a função \( f \) é **ímpar** se a seguinte condição for satisfeita:

\[f(-x) = -f(x) \quad \text{para todo } x \in D \]

![](/diagrams/algebrica/even-odd-functions-3.png)

Como mostra a figura, a função \( f(x) = x^3 \) é simétrica em relação à origem. Funções da forma \( f(x) = x^3 \), \( x^5 \), ou mais geralmente \( x^{2n+1} \), em que o expoente é ímpar, são exemplos de funções ímpares.

![](/diagrams/algebrica/even-odd-functions-4-1.png)

Outro exemplo de função ímpar é a [função seno](<../sine-function>). Trata-se de uma função periódica de período \( 2\pi \), e seu gráfico é simétrico em relação à origem. De fato, é fácil verificar que:  
\[\sin(-\pi) = -\sin(\pi) = 0 \]

## Integral definida de função ímpar

No caso de uma função ímpar, a área entre \( [-a, 0] \) é igual em módulo, mas de sinal oposto à área entre \( [0, a] \). Portanto, a integral definida é igual a:

\[\int_{-a}^{a} f(x) \, dx = 0 \]

![](/diagrams/algebrica/definite-integrals-6.png)

Em ambas as situações, a área delimitada entre o gráfico de \( f(x) \) e o eixo \( x \) no intervalo \( [-a, a] \) é dada por:

\[S = \int_{0}^{a} |f(x)| \, dx \]

## A única função que é ao mesmo tempo par e ímpar

A função \( f(x) = 0 \) é a única função que é ao mesmo tempo par e ímpar, pois satisfaz tanto \( f(-x) = f(x) \) quanto \( f(-x) = -f(x) \) para todo \( x \in \mathbb{R} \). De fato, se uma função fosse ao mesmo tempo par e ímpar, teríamos:

  * \(f(-x) = f(x)\) quando a função é par.
  * \(f(-x) = -f(x)\) quando a função é ímpar.


Portanto, a função nula é o único caso que satisfaz ambas as propriedades.

## Propriedades

  * A soma de duas funções pares é par.
  * O produto de uma função par por uma constante é par.
  * O produto de duas funções pares é uma função par.
  * A [derivada](<../derivatives>) de uma função par é uma função ímpar.
  * A soma de duas funções ímpares é ímpar.
  * O produto de uma função ímpar por uma constante é ímpar.
  * O produto de duas funções ímpares é uma função par.
  * A derivada de uma função ímpar é uma função par.
  * O produto de uma função par e uma função ímpar é uma função ímpar.
