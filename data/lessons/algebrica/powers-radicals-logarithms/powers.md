# Potências


## Introdução às potências

Potências são operações matemáticas que mostram quantas vezes um número deve ser multiplicado por ele mesmo. A forma padrão de escrever uma potência é \(a^{\large{n}}\), em que \(a\) é a base e \(n\) é o expoente:
\[a^n = \underbrace{a \cdot a \cdot a \cdots a}_{n \text{ vezes}} \quad \text{com} \quad a \in \mathbb{R}, \quad n \in \mathbb{Z}^+ \tag{1}\]

> Do ponto de vista geométrico, ao considerar um número positivo \( a \), pode-se observar que as expressões \( a^2 \) e \( a^3 \) denotam, respectivamente, a área de um quadrado cujo lado mede \( a \) e o volume de um cubo cuja aresta mede \( a \).


O valor do expoente \( n \) pode ser positivo, negativo ou zero. Quando o expoente é negativo, ele indica uma relação de inverso entre potências, expressa da seguinte forma:
\[a^{-n} = \frac{1}{a^{n}}\]
Isso significa que elevar um número a um expoente negativo é equivalente a tomar o inverso desse mesmo número elevado ao expoente positivo correspondente. Se o expoente for fracionário, por exemplo \( n = \frac{1}{m} \), a potência pode ser reescrita na forma de radical da seguinte maneira:
\[a^{\frac{1}{m}} = \sqrt[m]{a}\]
Essa expressão representa a raiz de índice \(m\) de \( a \). Combinando os dois conceitos, um expoente fracionário negativo pode ser interpretado como o inverso de uma raiz:
\[a^{-\frac{1}{m}} = \frac{1}{\sqrt[m]{a}}\]
Essa notação unificada permite que os expoentes representem tanto potências quanto raízes, simplificando muitas expressões algébricas e tornando as regras de expoentes consistentes em diferentes casos.


A tabela abaixo ilustra valores selecionados de \(a^n\). Cada linha corresponde a uma base fixa \(a\) e cada coluna a um expoente fixo \(n\).

|       | \( a^{-2} \) | \( a^{-1} \) | \( a^{0} \) | \( a^{1} \) | \( a^{2} \) | ... |
|:-----:|:--------------:|:--------------:|:--------------:|:--------------:|:--------------:|:---:|
| \(-2\) | \( \dfrac{1}{4} \) | \( -\dfrac{1}{2} \) | 1 | \( -2 \) | 4 | ... |
| \(-1\) | 1 | \( -1 \) | 1 | \( -1 \) | 1 | ... |
| 0  |, |, |, | 0 | 0 | ... |
| 1  | 1 | 1 | 1 | 1 | 1 | ... |
| 2  | \( \dfrac{1}{4} \) | \( \dfrac{1}{2} \) | 1 | 2 | 4 | ... |
| ...     | ... | ... | ... | ... | ... | ... |

> O símbolo, indica que a expressão é indefinida: expoentes negativos de zero envolvem divisão por zero, e \(0^0\) é uma forma indeterminada.

Se a base \( a \) for negativa, o sinal de \( a^n \) alterna de acordo com a paridade de \( n \). Por exemplo, \( (-1)^n = 1 \) quando \( n \) é par, e \( (-1)^n = -1 \) quando \( n \) é ímpar. Esse comportamento alternado é particularmente significativo na análise de sequências e limites. Além disso, bases negativas com expoentes fracionários devem ser tratadas com cuidado, pois expressões como \( (-1)^{1/2} \) não estão definidas em \( \mathbb{R} \).

## Potências com expoentes reais

A definição \( a^n \) em 1 é válida apenas para inteiros positivos \( n \), mas a ideia de multiplicação repetida não funciona quando o expoente não é um número inteiro. Estender esse conceito para expoentes reais exige uma abordagem diferente, baseada na função exponencial e no logaritmo natural. Para qualquer base positiva \( a > 0 \) e expoente real \( x \in \mathbb{R} \), a potência \( a^x \) é definida da seguinte forma.
\[a^x = e^{x \ln a}\]
Quando \( x \) é um inteiro positivo, isso resulta em multiplicação repetida. Para \( x \) racional, isso coincide com a interpretação por radicais. Para verificar isso, seja \( x = \frac{p}{q} \) com \( p, q \in \mathbb{Z} \) e \( q \neq 0 \). Aplicando a definição, obtém-se o seguinte:

\[e^{\frac{p}{q} \ln a} = \left(e^{\ln a}\right)^{\frac{p}{q}} = a^{\frac{p}{q}}\]

Isso confirma que a definição exponencial se reduz à interpretação usual por radicais quando o expoente é racional, e as duas notações são totalmente consistentes. A necessidade dessa extensão pode ser ilustrada considerando \( 2^{\sqrt{2}} \). Como \( \sqrt{2} \) é irracional e não pode ser escrito como uma fração \( \frac{m}{n} \), a definição por radicais é inaplicável. Aplicando a definição de expoente real, obtém-se o seguinte:
\[2^{\sqrt{2}} = e^{\sqrt{2} \ln 2} \approx e^{0,9803} \approx 2,665\]
Esse valor é bem definido e pode ser aproximado com qualquer grau de precisão especificado. Essa definição também explica por que a base deve satisfazer \( a > 0 \). Se \( a \leq 0 \), a expressão \( \ln a \) é indefinida em \( \mathbb{R} \), e a extensão falha. Isso é consistente com a observação anterior de que bases negativas com expoentes fracionários não produzem números reais. Como resultado, a função \( f(x) = a^x \) é contínua e diferenciável para todos os números reais quando \( a > 0 \).

## Regras fundamentais das potências

As regras a seguir governam a manipulação de expressões que envolvem potências. Elas valem para bases e expoentes reais sob as condições especificadas em cada caso.

Elevar qualquer base diferente de zero a um expoente zero sempre resulta em 1. O valor de \(a\) é restrito porque a operação \(0^0\) não tem significado e é considerada uma forma indeterminada.
\[a^0 = 1 \quad \text{se} \quad a \neq 0\]


Qualquer potência de zero sempre resulta em zero, pois corresponde ao produto de \( n \) zeros, em que \( n \) é o expoente:
\[0^n = 0 \quad \text{para } n > 0\]
A condição \( n > 0 \) é necessária porque \( 0^0 \) é uma forma indeterminada. Dependendo do contexto, ela pode ser abordada como limite de duas maneiras:
\[\lim_{x \to 0^+} 0^x = 0\]
\[\lim_{x \to 0} x^0 = 1\]
A forma \( 0^0 \) é, portanto, deixada indefinida no contexto de limites. De modo mais geral, as expressões a seguir são formas indeterminadas, ou seja, seu valor não pode ser determinado sem uma análise adicional do limite específico: \( 0^0 \), \( 1^{\infty} \) e \( \infty^0 \).

> Na combinatória e na álgebra, no entanto, é convencional atribuir-lhe o valor 1, pois ela surge naturalmente em expressões como o teorema binomial.


O produto de duas ou mais potências de mesma base \(a\) é uma potência com a mesma base e expoente igual à soma dos expoentes:
\[a^n \cdot a^m = a^{n+m}\]
Para entender por que isso vale, observe que \( a^n \) representa o produto de \( n \) fatores iguais a \( a \), e \( a^m \) representa o produto de \( m \) desses fatores. Concatenando esses dois produtos, obtém-se um total de \( n+m \) fatores, que é precisamente \( a^{n+m} \). Em termos formais, o argumento é o seguinte:
\[a^n \cdot a^m = \underbrace{a \cdot a \cdots a}_{n \text{ vezes}} \cdot \underbrace{a \cdot a \cdots a}_{m \text{ vezes}} = \underbrace{a \cdot a \cdots a}_{n+m \text{ vezes}} = a^{n+m}\]
Esse raciocínio se aplica diretamente a expoentes inteiros positivos, pois se baseia na contagem de fatores. Para expoentes inteiros, racionais ou reais, o mesmo resultado decorre da definição \( a^x = e^{x \ln a} \). Como a função exponencial satisfaz \( e^u \cdot e^v = e^{u+v} \), temos o seguinte:
\[a^n \cdot a^m = e^{n \ln a} \cdot e^{m \ln a} = e^{(n+m) \ln a} = a^{n+m}\]


O produto de potências com bases diferentes \(a\) e \(b\), mas mesmo expoente \(n\), é uma potência cuja base é o produto das bases originais.
\[a^{n} \cdot b^n = (ab)^n\]

> Considere a expressão \(2^3 \cdot 5^3\). Como ambos os fatores têm o mesmo expoente, eles podem ser combinados em uma única potência do produto das bases, resultando em \(2^3 \cdot 5^3 = (2 \cdot 5)^3 = 10^3\).


O quociente de duas potências de mesma base \(a\) é uma potência com a mesma base e expoente igual à diferença entre os expoentes.
\[\frac{a^n}{a^m} = a^{n-m}\]
Isso decorre diretamente da regra do produto já estabelecida. Dividir por \(a^m\) é equivalente a multiplicar por \(a^{-m}\), então o quociente pode ser reescrito da seguinte forma.
\[\frac{a^n}{a^m} = a^n \cdot a^{-m} = a^{n+(-m)} = a^{n-m}\]
A condição \(a \neq 0\) é necessária para que \(a^{-m}\) esteja definido.


O quociente de potências com bases diferentes \(a\) e \(b\), mas mesmo expoente \(n\), é uma potência cuja base é o quociente das bases originais.
\[\frac{a^n}{b^n} = \left(\frac{a}{b}\right)^n\]

> Considere a expressão \(\dfrac{6^3}{2^3}\). Como ambos os termos têm o mesmo expoente, o quociente pode ser reescrito como uma única potência da razão das bases, resultando em \(\dfrac{6^3}{2^3} = \left(\dfrac{6}{2}\right)^3 = 3^3 = 27\).


A potência de uma potência é uma potência com a mesma base e expoente igual ao produto dos dois expoentes.
\[(a^m)^n = a^{m \cdot n}\]

> Considere a expressão \((2^3)^4\). Aplicando a regra da potência de uma potência, os dois expoentes são multiplicados, resultando em \((2^3)^4 = 2^{3 \cdot 4} = 2^{12}\).


Quando uma base \(a\) é elevada a um expoente negativo, o resultado é o inverso dessa mesma base elevada ao expoente positivo correspondente.
\[a^{-n} = \frac{1}{a^n} \quad \text{com} \quad a \neq 0 \quad \text{e} \quad n > 0\]


Quando o expoente é um número racional da forma \( \frac{m}{n} \), a potência pode ser expressa como um radical.
\[a^{\frac{m}{n}} = \sqrt[n]{a^m} \quad \text{em que} \quad m, n \in \mathbb{N} \quad \text{e} \quad n \neq 0\]

> As propriedades das potências transformam multiplicações e divisões de números elevados a potências em operações mais simples, tornando os cálculos mais rápidos e mais fáceis de gerenciar, especialmente em expressões algébricas.

## Resumo

|                          |                                                        |                                  |
| :----------------------- | :----------------------------------------------------: | :------------------------------- |
| Expoente zero            |                    \[ a^0 = 1 \]                     | \[ a \neq 0 \]                 |
| Potência de zero            |                    \[ 0^n = 0 \]                     | \[ n > 0 \]                    |
| Produto (mesma base)      |            \[ a^n \cdot a^m = a^{n+m} \]             | \[ a \in \mathbb{R} \]         |
| Produto (mesmo expoente)  |             \[ a^n \cdot b^n = (ab)^n \]             | \[ a, b \in \mathbb{R} \]      |
| Quociente (mesma base)     |           \[ \dfrac{a^n}{a^m} = a^{n-m} \]           | \[ a \neq 0 \]                 |
| Quociente (mesmo expoente) | \[ \dfrac{a^n}{b^n} = \left(\dfrac{a}{b}\right)^n \] | \[ b \neq 0 \]                 |
| Potência de uma potência         |                \[ (a^m)^n = a^{mn} \]                | \[ a \in \mathbb{R} \]         |
| Expoente negativo        |            \[ a^{-n} = \dfrac{1}{a^n} \]             | \[ a \neq 0,\ n > 0 \]         |
| Expoente racional        |        \[ a^{\frac{m}{n}} = \sqrt[n]{a^m} \]         | \[ a > 0,\ n \neq 0 \]         |
| Expoente real            |               \[ a^x = e^{x \ln a} \]                | \[ a > 0,\ x \in \mathbb{R} \] |
## Por que \( a^0 = 1 \)?

Entre as propriedades dos expoentes, o resultado \(a^0 = 1\) pode parecer contraintuitivo à primeira vista, mas esse resultado decorre diretamente da regra do quociente, que afirma que dividir qualquer potência por ela mesma resulta em 1.
\[\frac{a^n}{a^n} = 1\]
Aplicando a regra do quociente ao lado esquerdo, obtém-se o seguinte.
\[\frac{a^n}{a^n} = a^{n-n} = a^0\]
Esse raciocínio estabelece que \( a^0 = 1 \). A condição \( a \neq 0 \) é uma consequência direta do argumento, pois a expressão \( \frac{a^n}{a^n} \) só está definida quando \( a \neq 0 \).

## Potência e exponencial

Às vezes, as pessoas confundem equivocadamente os conceitos de potência e função exponencial. Uma potência é uma operação aritmética em que uma base \(a\) é multiplicada por ela mesma \(n\) vezes, sendo \(n\) chamado de expoente. A função exponencial, por outro lado, é uma função em que a variável aparece no expoente, e não na base, assumindo a forma:
\[f(x) = e^x \quad \text{ou} \quad f(x) = a^x\]
em que \(a > 0\) e \(a \neq 1\).

## Potências com expoentes complexos

A definição \( a^x = e^{x \ln a} \) se estende naturalmente para casos em que o expoente é complexo. Quando o expoente é puramente imaginário, isto é, quando \( x = i\theta \) com \( \theta \in \mathbb{R} \), a expressão \( e^{i\theta} \) é bem definida desde que se interprete a exponencial por meio de sua expansão em série de Taylor. Lembrando que:

\[e^z = \sum_{n=0}^{\infty} \frac{z^n}{n!}\]

e substituindo \( z = i\theta \), a série se separa em partes real e imaginária explorando a periodicidade das potências de \( i \), o que resulta na fórmula de Euler.

\[e^{i\theta} = \cos\theta + i\sin\theta\]

Esse resultado estabelece uma conexão profunda entre a função exponencial e a trigonometria, mostrando que as duas são, de fato, expressões diferentes da mesma estrutura subjacente sobre os números complexos. Ele permite representar qualquer número complexo na forma exponencial como \( z = re^{i\theta} \), em que \( r \) denota o módulo e \( \theta \) o argumento. Uma consequência notável é uma das identidades mais celebradas da matemática, obtida fazendo \( \theta = \pi \):

\[e^{i\pi} + 1 = 0\]

Essa equação, conhecida como identidade de Euler, reúne cinco constantes matemáticas fundamentais em uma única expressão. Uma discussão abrangente sobre expoentes complexos, incluindo métodos para calcular potências e raízes de números complexos, é apresentada na página números complexos na forma exponencial.
