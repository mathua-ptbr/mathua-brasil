> Conteúdo adaptado de [Algebrica](https://algebrica.org/little-o-notation/), CC BY-NC 4.0

## O que é a notação o pequeno

O símbolo \( o(x) \), chamado de o pequeno de \(x\), pertence à família dos símbolos de Landau, que são usados para caracterizar relações assintóticas entre funções. Essa notação indica que uma função é desprezível em comparação com outra quando a entrada se aproxima de um determinado limite. Assim, \( o(x) \) formaliza o controle [assintótico](<../asymptotes/>) ao significar que a taxa de crescimento de uma função é insignificante em relação à outra no [limite](<../limits/>).

Sejam \( f, g : A \to \mathbb{R} \) (ou \( \mathbb{C} \)) duas [funções](<../functions/>), e seja \( x_0 \) um ponto de acumulação de \( A \). Dizemos que \( f(x) \) é o pequeno de \( g(x) \) quando \( x \to x_0 \) se \( g(x) \neq 0 \) em uma vizinhança de \( x_0 \) (exceto possivelmente no próprio \( x_0 \)) e:

\[\lim_{x \to x_0} \frac{f(x)}{g(x)} = 0 \]

De forma equivalente, para todo \( \varepsilon > 0 \) existe \( \delta > 0 \) tal que, sempre que \( 0 < |x - x_0| < \delta \), temos \( |f(x)| \le \varepsilon \cdot |g(x)| \). Essa definição significa que \( f(x) \) cresce assintoticamente mais devagar que \( g(x) \) perto de \( x_0 \).

> Essa notação se aplica a limites no infinito substituindo \( x \to x_0 \) por \( x \to \infty \). Ela também se aplica a [sequências](<../sequences/>), em que a variável independente \( x \) é substituída por \( n \to \infty \).

## Exemplo 1

Para tornar o conceito mais claro, consideremos um exemplo simples dado pelo seguinte limite:

\[\lim_{x \to 0} \frac{x^2}{x} = \lim_{x \to 0} x = 0 \]

Esse limite demonstra que \( x^2 \) cresce assintoticamente mais devagar que \( x \) quando \( x \) se aproxima de 0. Portanto, podemos escrever:

\[x^2 = o(x) \quad \text{quando} \quad x \to 0 \]

Vamos explorar por que isso acontece. Se compararmos \(x\) e \(x^2\) quando \(x\) se aproxima de zero, observamos que ambas as funções tendem a zero, mas a taxas diferentes. O gráfico mostra claramente que, perto de zero, \(x^2\) é muito menor que \(x\).

![](/diagrams/algebrica/little-o-1.png)

Aqui estão alguns exemplos:

  * Se \(x = 0,1\), então \(x = 0,1\) e \(x^2 = 0,01\).
  * Se \(x = 0,01\), então \(x = 0,01\) e \(x^2 = 0,0001\).
  * Se \(x = 0,001\), então \(x = 0,001\) e \(x^2 = 0,000001\).


Como esses exemplos mostram, \(x^2\) se torna muito menor que \(x\) quando \(x\) se aproxima de zero. Essa é a ideia central por trás da notação o pequeno: ela captura o fato de que uma função pode se tornar assintoticamente desprezível em comparação com outra quando a entrada se aproxima de um determinado valor.

## Exemplo 2

A notação o pequeno continua aplicável quando a entrada cresce sem limite. O limite a seguir ilustra isso quando \( x \to \infty \):

\[\lim_{x \to \infty} \frac{x}{x^2} = \lim_{x \to \infty} \frac{1}{x} = 0 \]

Como a razão tende a zero, vale a seguinte expressão:

\[x = o(x^2) \quad \text{quando} \quad x \to \infty \]

Esse resultado indica que \( x \) cresce assintoticamente mais devagar que \( x^2 \) quando \( x \) cresce sem limite. De modo mais geral, para quaisquer dois polinômios \( x^a \) e \( x^b \) com \( a < b \), vale a seguinte relação:

\[x^a = o(x^b) \quad \text{quando} \quad x \to \infty \]

Outro exemplo compara uma função logarítmica com uma função potência. Como:

\[\lim_{x \to \infty} \frac{\log x}{x} = 0 \]

segue que \( \log x = o(x) \) quando \( x \to \infty \). Esse resultado é particularmente relevante na análise de algoritmos, pois confirma que o crescimento logarítmico é estritamente dominado pelo crescimento linear.

> A condição de o pequeno no infinito é análoga à condição em um ponto finito: a razão das duas funções deve tender a zero quando a entrada cresce sem limite, em vez de quando ela se aproxima de um valor fixo.

## O significado de \( o(1) \)

O símbolo \( o(1) \) representa a classe de funções que tendem a zero quando \( x \) se aproxima de um ponto específico \( x_0 \). Em outras palavras, dizemos que uma função \( f(x) \) pertence a \( o(1) \) quando ela se torna infinitesimalmente pequena em comparação com uma constante, especificamente 1, no limite \( x \to x_0 \). Formalmente, escrevemos \(f(x) = o(1)\) quando \(x \to x_0\) se, e somente se:

\[\lim_{x \to x_0} \frac{f(x)}{1} = \lim_{x \to x_0} f(x) = 0 \]

O conjunto de todas as funções que pertencem a \( o(1) \) pode ser descrito da seguinte forma:

\[o_{x_0}(1) = \lbrace f : B(x_0, \delta) \setminus \\{x_0\\} \to \mathbb{R} \,\Big|\, \lim_{x \to x_0} f(x) = 0 \rbrace \]

Na prática, essa expressão é usada para descrever o conceito de \( o(1) \) especificando que:

  * As funções consideradas devem estar definidas em uma vizinhança de \( x_0 \), excluindo o próprio ponto \( x_0 \).
  * A função deve tender a zero quando \( x \) se aproxima de \( x_0 \).
  * A notação \( o(1) \) representa o conjunto de todas as funções que são infinitesimais em comparação com uma constante, especificamente com 1.
  * O símbolo \( B(x_0, \delta) \) denota uma vizinhança aberta de \( x_0 \) com raio \( \delta \), na qual a função está definida e o limite é tomado.


## Exemplo 3

Consideremos o limite:

\[\lim_{x \to 0} \frac{\sin(x)}{x} \]

Usando a expansão de Taylor de \( \sin(x) \) perto de zero, temos:

\[\sin(x) = x - \frac{x^3}{6} + o(x^3) \quad \text{quando} \quad x \to 0 \]


Dividindo ambos os lados por \( x \), obtemos:

\[\frac{\sin(x)}{x} = 1 - \frac{x^2}{6} + o(x^2) \quad \text{quando} \quad x \to 0 \]

Agora observe que tanto o termo \( \frac{x^2}{6} \) quanto o resto \( o(x^2) \) tendem a zero quando \( x \to 0 \).

Portanto, quando \(x \to 0\) podemos escrever:

\[\frac{\sin(x)}{x} = 1 + o(1) \]

> Essa expressão mostra que a diferença entre \( \frac{\sin(x)}{x} \) e a constante 1 tende a zero no limite, e os termos de correção são assintoticamente menores que 1.

## Propriedades

Uma propriedade fundamental da notação o pequeno é que, por definição, se \( g(x) = o(f(x)) \) quando \( x \to x_0 \), então a razão das duas funções tende a zero. Em termos formais:

\[\lim_{x \to x_0} \frac{o(f(x))}{f(x)} = 0 \]


Multiplicar uma função por uma constante não nula não altera seu comportamento assintótico na notação o pequeno. Para qualquer constante \( c \in \mathbb{R} \) e função \( g(x) \), quando \(x \to x_0\), temos:

\[o(c \cdot g(x)) = o(g(x)) \]

\[c \cdot o(g(x)) = o(g(x)) \]

> Isso mostra que a notação o pequeno trata do crescimento relativo: multiplicar por um fator constante não afeta o comportamento assintótico perto de \( x_0 \).


Os termos o pequeno também se comportam de forma previsível sob adição. A soma de dois termos o pequeno da mesma função continua sendo um termo o pequeno dessa função. Formalmente, quando \(x \to x_0\):

\[o(f(x)) + o(f(x)) = o(f(x)) \]

> Isso significa que somar duas funções que são, cada uma, assintoticamente menores que \( f(x) \) não altera o fato de que a soma ainda é assintoticamente menor que \( f(x) \).


Ao multiplicar um termo o pequeno por uma função, o resultado é um novo termo o pequeno em que o comportamento assintótico se ajusta de acordo. Especificamente, para funções \( f(x) \) e \( g(x) \), quando \(x \to x_0\):

\[f(x) \, o(g(x)) = o(f(x)g(x)) \]

Por exemplo, se \( g(x) = x \) e \( o(g(x)) = o(x) \), então multiplicando por \( f(x) = x^2 \) obtemos:

\[x^2 \cdot o(x) = o(x^3) \]


Outra propriedade importante da notação o pequeno envolve potências de funções. Se uma função \( f(x) \) é assintoticamente menor que \( g(x) \) quando \( x \to x_0 \), então elevar ambas as funções à mesma potência positiva preserva a relação o pequeno. Formalmente, para \( a > 0 \), se \(f(x) = o(g(x)) \) quando \(x \to x_0\), então \([f(x)]^a = o([g(x)]^a)\) quando \(x \to x_0\).

Essa propriedade demonstra que o comportamento assintótico permanece consistente quando escalado por potências positivas. Se \( f(x) \) se torna desprezível em comparação com \( g(x) \), então \( [f(x)]^a \) também é desprezível em comparação com \( [g(x)]^a \) quando \( x \to x_0 \). Por exemplo, se \( f(x) = o(x) \) quando \( x \to 0 \), então quando \(x \to x_0\) temos:

\[[f(x)]^2 = o(x^2) \]


A notação o pequeno apresenta transitividade. Especificamente, se \( f(x) = o(g(x)) \) e \( g(x) = o(h(x)) \) quando \( x \to x_0 \), então:

\[f(x) = o(h(x)) \quad \text{quando} \quad x \to x_0 \]

Esse resultado decorre diretamente da definição. Como ambas as razões tendem a zero, seu produto também tende a zero e, portanto, \( f(x)/h(x) \to 0 \). Por exemplo, como \( x^3 = o(x^2) \) e \( x^2 = o(x) \) quando \( x \to 0 \), segue que \( x^3 = o(x) \) quando \( x \to 0 \).

> Essa propriedade permite compor cadeias de comparações assintóticas: se \(f\) cresce mais devagar que \(g\), e \(g\) cresce mais devagar que \(h\), então \(f\) também cresce mais devagar que \(h\).


A composição de dois termos o pequeno se reduz a um único termo. Especificamente, se \( h(x) = o(g(x)) \) e \( g(x) = o(f(x)) \) quando \( x \to x_0 \), então qualquer função que seja o pequeno de \( g \) também é o pequeno de \( f \). Em notação compacta:

\[o(o(f(x))) = o(f(x)) \quad \text{quando} \quad x \to x_0 \]

Esse resultado decorre diretamente da propriedade de transitividade: se \( h = o(g) \) e \( g = o(f) \), então \( h = o(f) \). Por exemplo, como \( x^2 = o(x) \) quando \( x \to 0 \), qualquer função que seja \( o(x^2) \) também é \( o(x) \).

> Essa propriedade é especialmente útil para simplificar expressões assintóticas aninhadas, pois garante que termos o pequeno iterados podem ser representados por um único termo.

## Distinção entre a notação o pequeno e a notação O grande

A notação o pequeno e a [notação O grande](<../big-o-notation/>) são ambas membros da família dos símbolos de Landau, mas descrevem comportamentos assintóticos distintos. A notação O grande fornece um limite superior para uma função a menos de um múltiplo constante, enquanto a notação o pequeno impõe uma exigência mais estrita: a razão das duas funções deve tender a zero no limite.

Formalmente, \( f(x) = O(g(x)) \) quando \( x \to x_0 \) se existem constantes \( M > 0 \) e \( \delta > 0 \) tais que: \(|f(x)| \leq M |g(x)| \) sempre que \(0 < |x - x_0| < \delta\). Essa distinção é ilustrada pelo exemplo a seguir.

Quando \( x \to 0 \), \( x^2 = o(x) \), o que também implica \( x^2 = O(x) \). No entanto, \( x = O(x) \) não implica \( x = o(x) \), como demonstrado abaixo:

\[\lim_{x \to 0} \frac{x}{x} = 1 \neq 0 \]

O limite não se anula, então a condição de o pequeno não é satisfeita. Essa assimetria é o cerne da distinção: o pequeno exige que a razão tenda a zero, enquanto O grande exige apenas que ela permaneça limitada.

Essa relação pode ser visualizada em termos de inclusão de conjuntos: o conjunto de funções que satisfazem \( f = o(g) \) está estritamente contido no conjunto de funções que satisfazem \( f = O(g) \). Toda relação o pequeno é também uma relação O grande, mas a recíproca não vale.

> A notação o pequeno exclui funções que apenas acompanham \( g \), admitindo somente aquelas que ficam estritamente atrás no limite.

## A notação o pequeno em expansões de Taylor

Nas [expansões de Taylor](<../taylor-series/>), a notação o pequeno fornece um arcabouço rigoroso para quantificar o erro introduzido ao truncar uma série infinita em uma ordem finita. Em vez de enumerar cada termo restante, o resto é representado por um único símbolo que especifica sua ordem assintótica precisa. Dada uma função \( f(x) \) que é \( n \) vezes diferenciável em \( x_0 \), sua expansão de Taylor até a ordem \( n \) assume a forma:

\[f(x) = f(x_0) + f'(x_0)(x - x_0) + \frac{f''(x_0)}{2!}(x - x_0)^2 + \cdots + \frac{f^{(n)}(x_0)}{n!}(x - x_0)^n + o\bigl((x - x_0)^n\bigr) \]

O resto \( o((x - x_0)^n) \) transmite informação assintótica precisa. Especificamente, o erro decresce mais rapidamente que \( (x - x_0)^n \) quando \( x \to x_0 \), tornando-o desprezível em comparação com o último termo explícito da expansão.


A tabela a seguir apresenta as expansões de Taylor de funções comumente encontradas perto de \( x = 0 \), cada uma expressa com um resto o pequeno explícito:

|   
---|---  
\[e^x \]| \[1 + x + \dfrac{x^2}{2!} + \dfrac{x^3}{3!} + o(x^3) \]  
\[\sin x \]| \[x - \dfrac{x^3}{6} + o(x^3) \]  
\[\cos x \]| \[1 - \dfrac{x^2}{2} + \dfrac{x^4}{24} + o(x^4) \]  
\[\ln(1+x) \]| \[x - \dfrac{x^2}{2} + \dfrac{x^3}{3} + o(x^3) \]  
\[(1+x)^\alpha \]| \[1 + \alpha x + \dfrac{\alpha(\alpha-1)}{2}x^2 + o(x^2) \]  
  
Essas expansões são particularmente eficazes para calcular limites envolvendo formas indeterminadas. Substituir a função original por sua expansão de Taylor transforma o problema em uma manipulação algébrica, na qual o resto o pequeno se anula no limite. O exemplo a seguir demonstra essa abordagem:

\[\lim_{x \to 0} \frac{e^x - 1 - x}{x^2} = \lim_{x \to 0} \frac{\dfrac{x^2}{2} + o(x^2)}{x^2} = \frac{1}{2} \]

Quando \( x \to 0 \), o termo o pequeno se torna desprezível, permitindo que o limite seja determinado pelo coeficiente principal.

> Em uma [expansão de Taylor](<../taylor-series/>), o resto o pequeno não indica apenas termos omitidos; ele especifica a taxa com que a aproximação melhora, ancorando assim o truncamento a uma escala assintótica precisa.

Definição

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

2

Requer

0

Habilita

Os seguintes conceitos, [Funções](https://algebrica.org/functions/), [Limites](https://algebrica.org/limits/), são exigidos como pré-requisitos para este verbete.
