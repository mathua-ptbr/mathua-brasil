# Trinômios


## Definição

Um trinômio é definido como um polinômio constituído por exatamente três termos não nulos e dois a dois distintos. De modo mais geral, em um anel comutativo com unidade, um trinômio na indeterminada \(x\) é qualquer expressão da forma:

\[ a_n x^n + a_m x^m + a_k x^k\]
\[n > m > k \geq 0\]

Os coeficientes \(a_n, a_m, a_k\) são elementos não nulos do anel. Quando o anel subjacente é \(\mathbb{R}\), os coeficientes são números reais e o grau do trinômio é \(n\).

> Um anel é um conjunto munido de adição e multiplicação que satisfazem os axiomas algébricos usuais: associatividade, distributividade e existência de elemento neutro e inversos aditivos. Um anel comutativo com unidade exige adicionalmente a comutatividade da multiplicação e um elemento neutro multiplicativo. Exemplos típicos são \(\mathbb{Z}\), \(\mathbb{R}\) e \(\mathbb{C}.\)


O trinômio quadrático em uma variável, que tem grau dois, é o caso mais frequentemente estudado e assume a seguinte forma canônica, em que \(a, b, c \in \mathbb{R}\) e \(a \neq 0\):

\[ ax^2 + bx + c \tag{1}\]

A exigência \(a \neq 0\) é essencial porque, se omitida, o termo dominante se anula e a expressão deixa de ser quadrática. O coeficiente \(a\) é chamado de coeficiente dominante, \(b\) de coeficiente linear e \(c\) de termo constante.

Nem todo polinômio com três termos é da forma (1). Por exemplo, expressões como \(x^3 + 2x + 1\), \(x^4 - x^2 + 3\) e \(x^2 y + xy^2 - 1\) são todas trinômios, cada uma representando uma classe distinta. A discussão a seguir aborda principalmente o caso quadrático, com uma seção dedicada a trinômios de grau superior que podem ser reduzidos a essa forma por meio de substituição.


O trinômio quadrático (1) define a função quadrática \(f(x) = ax^2 + bx + c\), cujo gráfico é uma parábola. A forma canônica indica que o vértice da parábola está localizado em

\[ \left( -\frac{b}{2a}, \\, -\frac{\Delta}{4a} \right) \]

A parábola tem concavidade voltada para cima se \(a > 0\) e para baixo se \(a < 0\).

O número de interseções com o eixo \(x\) corresponde ao número de raízes reais distintas. O sinal de \(\Delta\) fornece uma interpretação geométrica: \(\Delta > 0\) indica duas interseções com o eixo \(x\), \(\Delta = 0\) indica tangência ao eixo \(x\) e \(\Delta < 0\) indica ausência de interseção real.


## Classificação dos trinômios

Os trinômios são classificados segundo dois critérios principais: grau e número de variáveis. Em relação ao grau, os trinômios mais simples não triviais em uma variável são os trinômios quadráticos (grau 2). Trinômios cúbicos, como \(x^3 + px + q\), são importantes na teoria das equações cúbicas, enquanto trinômios de grau quatro surgem no estudo das equações biquadradas.

No caso de duas variáveis, trinômios da forma \(ax^2 + bxy + cy^2\) representam formas quadráticas homogêneas. Os trinômios homogêneos merecem uma breve menção: um trinômio \(ax^n + bx^{n-1}y + cy^{n-2}\) não é homogêneo a menos que os três termos tenham o mesmo grau total. O trinômio \(x^2 + xy + y^2\), por exemplo, é homogêneo de grau 2, enquanto \(x^2 + xy + y\) não é.


![A mesma parábola desenhada duas vezes: como o coeficiente $a > 0$ a concavidade é voltada para cima, e como $a < 0$ ela é voltada para baixo.](/diagrams/algebrica/trinomials-1.svg)

## O discriminante

As propriedades algébricas do trinômio quadrático \(ax^2 + bx + c\) são determinadas por uma única quantidade conhecida como discriminante, definida a seguir:

\[ \Delta = b^2 - 4ac \tag{2} \]

O discriminante determina a natureza das raízes da equação do 2º grau \(ax^2 + bx + c = 0\) e, consequentemente, a estrutura de fatoração do trinômio sobre os números reais \(\mathbb{R}\) e os números complexos \(\mathbb{C}\). Três casos distintos surgem conforme o valor do discriminante.

Se \(\Delta > 0\), o trinômio possui duas raízes reais distintas, \(x_1\) e \(x_2\), dadas pela fórmula de Bhaskara:

\[ x_{1,2} = \frac{-b \pm \sqrt{\Delta}}{2a} \tag{3} \]

Se \(\Delta = 0\), as duas raízes coincidem, resultando em um único valor \(x_0 = -b/(2a)\), chamado de raiz dupla ou raiz de multiplicidade dois.

Se \(\Delta < 0\), o trinômio não tem raízes reais e é irredutível sobre \(\mathbb{R}\), pois não pode ser expresso como produto de dois fatores lineares com coeficientes reais. No entanto, sobre os números complexos \(\mathbb{C}\), a fórmula (3) permanece válida, com \(\sqrt{\Delta}\) interpretado como \(i\sqrt{|\Delta|}\), resultando em um par conjugado de raízes complexas.


Se \(\Delta \geq 0\), o trinômio da equação (1) pode ser completamente fatorado sobre os números reais:

\[ ax^2 + bx + c = a(x - x_1)(x - x_2) \tag{4} \]

\(x_1\) e \(x_2\) denotam as raízes especificadas na equação (3). No caso de raiz dupla, essa fatoração se simplifica para

\[ ax^2 + bx + c = a(x - x_0)^2 \]

A fatoração da equação (4) representa a forma fatorada do trinômio. Essa forma é fundamental para simplificar expressões racionais, resolver inequações e calcular limites e integrais que envolvem denominadores quadráticos.

## Relações de Girard

Uma consequência imediata da equação (4) é que as raízes satisfazem as seguintes relações, conhecidas como relações de Girard:

\[
\begin{align}
x_1 + x_2 &= -\frac{b}{a} \\\\[6pt]
x_1 x_2 &= \frac{c}{a}
\end{align}
\tag{5}
\]

Essas identidades são obtidas expandindo \(a(x-x_1)(x-x_2)\) e igualando os coeficientes com \(ax^2 + bx + c\). As relações de Girard são particularmente úteis porque permitem verificar uma fatoração sem calcular explicitamente as raízes e fundamentam várias técnicas de fatoração. Por exemplo, para fatorar \(x^2 - 5x + 6\), é necessário identificar dois números cuja soma seja 5 e cujo produto seja 6. Podemos usar este esquema simples para encontrar os números que satisfazem nossas restrições.

\[
\begin{array}{rrrr}
m & n & P & S \\\\ \hline
1 & 6 & 6 & 7 \\\\
-1 & -6 & 6 & -7 \\\\
2 & 3 & 6 & 5 \\\\
-2 & -3 & 6 & -5 \\\\
\end{array}
\]

O par \((2, 3)\) na linha 3 satisfaz ambas as condições, portanto:

\[ x^2 - 5x + 6 = (x - 2)(x - 3) \]

> Essa abordagem de cálculo mental é eficaz sempre que as raízes são racionais.

## Exemplo 1

Fatore o trinômio \(3x^2 - 7x + 2\). O primeiro passo é calcular o discriminante: \(\Delta = (-7)^2 - 4 \cdot 3 \cdot 2 = 49 - 24 = 25 > 0\). Como \(\Delta > 0\), o trinômio tem duas raízes reais distintas, que podem ser determinadas usando a fórmula de Bhaskara:

\[ x_{1,2} = \frac{7 \pm \sqrt{25}}{6} = \frac{7 \pm 5}{6} \]

Esse cálculo resulta em \(x_1 = 12/6 = 2\) e \(x_2 = 2/6 = 1/3\). A fatoração sobre \(\mathbb{R}\) é, portanto,

\[
\begin{align}
3x^2 - 7x + 2 &= 3\left(x - 2\right)\left(x - \tfrac{1}{3}\right) \\\\[6pt]
               &= (x-2)(3x-1)
\end{align}
\]

Como verificação de consistência, as relações de Girard (5) exigem que \(x_1 + x_2 = -b/a\) e \(x_1 x_2 = c/a\). De fato, \(x_1 + x_2 = 2 + 1/3 = 7/3\) e \(x_1 x_2 = 2 \cdot 1/3 = 2/3\), ambos em concordância com \(-b/a = 7/3\) e \(c/a = 2/3\).

A fatoração resulta, portanto, em:
\[(x-2)(3x-1)\]

## Trinômios quadrados perfeitos

Um trinômio é definido como quadrado perfeito se puder ser expresso como o quadrado de um binômio. As duas identidades fundamentais são as seguintes:

\[ (a + b)^2 = a^2 + 2ab + b^2 \]
\[ (a - b)^2 = a^2 - 2ab + b^2 \]

Para identificar um trinômio quadrado perfeito, três condições devem ser verificadas simultaneamente: o primeiro e o último termos devem ser quadrados perfeitos (como \(a^2\) e \(b^2\)), e o termo do meio deve ser exatamente \(\pm 2ab\). Se qualquer uma dessas condições não for satisfeita, o trinômio não é um quadrado perfeito.

Por exemplo, \(9x^2 - 12x + 4\) satisfaz todas as condições: \(9x^2 = (3x)^2\), \(4 = 2^2\) e \(12x = 2 \cdot 3x \cdot 2\). Portanto

\[ 9x^2 - 12x + 4 = (3x - 2)^2 \]

Um erro frequente é supor que \(x^2 + 4x + 8\) é um quadrado perfeito apenas porque o primeiro termo é um quadrado perfeito. Isso está incorreto, pois \(8 \neq (2)^2 = 4\). O cálculo do discriminante confirma isso: \(\Delta = 16 - 32 = -16 < 0\), indicando que o trinômio é irredutível sobre \(\mathbb{R}\).

Um trinômio quadrado perfeito sempre tem discriminante \(\Delta = 0\), pois suas duas raízes são idênticas. Reciprocamente, qualquer trinômio quadrático com \(\Delta = 0\) é um quadrado perfeito.


Por exemplo, determine se \(4x^2 - 12x + 9\) é um quadrado perfeito e fatore-o. Para verificar, observe que \(4x^2 = (2x)^2\), \(9 = 3^2\) e \(12x = 2 \cdot 2x \cdot 3\). Como as três condições são satisfeitas, temos:

\[ 4x^2 - 12x + 9 = (2x - 3)^2 \]

O discriminante \(\Delta = 144 - 144 = 0\) confirma a presença de uma raiz dupla em \(x_0 = 3/2\).

## Exemplo 2

Determine se o polinômio \(x^2 + x + 1\) é redutível sobre \(\mathbb{R}\) e identifique suas raízes complexas. O discriminante é \(\Delta = 1 - 4 = -3 < 0\). Como \(\Delta < 0\), o polinômio não tem raízes reais e é irredutível sobre \(\mathbb{R}\). Ele não pode ser expresso como produto de dois fatores lineares com coeficientes reais.

Sobre \(\mathbb{C}\), a fórmula de Bhaskara se aplica com \(\sqrt{\Delta} = i\sqrt{3}\), resultando em um par de raízes complexas conjugadas:

\[ x_{1,2} = \frac{-1 \pm i\sqrt{3}}{2} \]

Essas raízes são raízes sextas primitivas da unidade, pois satisfazem \(x^6 = 1\), mas \(x^k \neq 1\) para \(k = 1, 2, 3, 4, 5\). A fatoração sobre \(\mathbb{C}[x]\) é, portanto, dada por

\[ x^2 + x + 1 = \left(x - \frac{-1 + i\sqrt{3}}{2}\right)\left(x - \frac{-1 - i\sqrt{3}}{2}\right) \]

Assim, o trinômio é irredutível sobre \(\mathbb{R}\), e suas duas raízes complexas são:
\[x_1 = \dfrac{-1 + i\sqrt{3}}{2} \quad x_2 = \dfrac{-1 - i\sqrt{3}}{2}\]

## O método de completar o quadrado

Completar o quadrado é uma técnica usada para reescrever qualquer trinômio quadrático da forma \(ax^2 + bx + c\) como uma expressão equivalente:

 \[a(x - h)^2 + k\]

\(h\) e \(k\) são constantes determinadas pelos coeficientes originais. Essa forma permite identificar diretamente o vértice da parábola correspondente e serve como passo fundamental na dedução da fórmula de Bhaskara. Para uma discussão abrangente, consulte a página dedicada a completar o quadrado.

## Trinômios redutíveis à forma quadrática

Certos trinômios de grau superior podem ser reduzidos à forma quadrática por meio de uma mudança de variável apropriada. Especificamente, um trinômio da forma:

\[ ax^{2n} + bx^n + c \]

\(n \geq 2\) é um inteiro positivo, torna-se quadrático quando a substituição \(t = x^n\) é aplicada:

\[ at^2 + bt + c \]

As raízes \(t_1, t_2\) da equação do 2º grau resultante correspondem às raízes do trinômio original, que são obtidas resolvendo \(x^n = t_i\) para cada \(i\). O número e o tipo de soluções dependem do valor de \(n\) e do sinal de cada \(t_i\). Quando \(n = 2\), o trinômio é chamado de trinômio biquadrado. Por exemplo, considere

\[ x^4 - 5x^2 + 4 \]

Aplicando a substituição \(t = x^2\), obtém-se:

\[t^2 - 5t + 4 = (t-1)(t-4)\]

Logo, \(t = 1\) ou \(t = 4.\)

Voltando à variável original, \(x^2 = 1\) resulta em \(x = \pm 1\), e \(x^2 = 4\) resulta em \(x = \pm 2\). Assim, a fatoração completa sobre \(\mathbb{R}\) é:

\[ x^4 - 5x^2 + 4 = (x-1)(x+1)(x-2)(x+2) \]

Se algum valor \(t_i\) for negativo e \(n\) for par, a equação \(x^n = t_i\) não admite soluções reais. Nesse caso, o fator correspondente é irredutível sobre \(\mathbb{R}\), mas se decompõe sobre \(\mathbb{C}\).

O trinômio \(x^4 + x^2 + 1\) serve como um exemplo menos direto. Substituindo \(t = x^2\), obtém-se \(t^2 + t + 1\), que tem discriminante \(\Delta = 1 - 4 = -3 < 0\) e é, portanto, irredutível sobre \(\mathbb{R}\). No entanto, o trinômio original pode ser fatorado sobre \(\mathbb{R}\) por métodos alternativos, como mostrado a seguir:

\[
\begin{align}
x^4 + x^2 + 1 &= (x^4 + 2x^2 + 1) - x^2 \\\\[6pt]
               &= (x^2+1)^2 - x^2 \\\\[6pt]
               &= (x^2 + x + 1)(x^2 - x + 1)
\end{align}
\]

Cada fator é um trinômio quadrático com discriminante negativo, de modo que a fatoração não pode ser refinada ainda mais sobre \(\mathbb{R}\).

## Irredutibilidade e raízes complexas

Um trinômio quadrático \(ax^2 + bx + c\) com \(\Delta < 0\) não pode ser decomposto em fatores lineares sobre \(\mathbb{R}\). Sobre \(\mathbb{C}\), todo polinômio quadrático pode ser fatorado completamente. As raízes formam um par conjugado:

\[ x_{1,2} = \frac{-b \pm i\sqrt{|\Delta|}}{2a} \]

A fatoração correspondente é \(a(x - x_1)(x - x_2)\), que vale em \(\mathbb{C}[x]\). Esse resultado decorre do Teorema Fundamental da Álgebra, que afirma que todo polinômio não constante sobre \(\mathbb{C}\) pode ser fatorado completamente em fatores lineares.

> Essa irredutibilidade constitui uma propriedade com implicações significativas na análise real e na teoria da integração. Especificamente, integrais que envolvem um quadrático irredutível no denominador exigem completar o quadrado e substituição, em vez de empregar frações parciais com fatores lineares reais.
