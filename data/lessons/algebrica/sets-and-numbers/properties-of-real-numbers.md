# Propriedades dos Números Reais


## Ordem das operações

Antes de discutir as propriedades algébricas dos números reais, é essencial esclarecer como as operações são realizadas em uma expressão. As propriedades fundamentais dos números reais nos permitem manipular expressões, mas a ordem das operações garante que toda expressão tenha um valor bem definido e sem ambiguidade. Quando uma expressão envolve várias operações ao mesmo tempo, seguimos uma sequência precisa e universalmente aceita. Um recurso mnemônico comumente usado é PEMDAS:

- P = Parênteses  
- E = Expoentes  
- M = Multiplicação  
- D = Divisão  
- A = Adição  
- S = Subtração  

Isso significa que as expressões dentro dos parênteses são calculadas primeiro. Os expoentes são calculados em seguida. A multiplicação e a divisão são realizadas da esquerda para a direita. A adição e a subtração são então realizadas da esquerda para a direita.  

> A multiplicação e a divisão têm a mesma precedência (assim como a adição e a subtração). Quando duas operações têm a mesma prioridade, elas são calculadas da esquerda para a direita.


+ Considere \(3 + 4 \cdot 2\). Pela precedência, a multiplicação vem antes da adição: \(4 \cdot 2 = 8\) então \(3 + 8 = 11\).

+ Considere agora \((3 + 4) \cdot 2\). Os parênteses alteram a prioridade natural: \(3 + 4 = 7\) então \(7 \cdot 2 = 14\).

+ Considere a expressão \(5 + 2^3 \cdot 4\). Primeiro calcule o expoente: \(2^3 = 8.\) Depois multiplique: \(8 \cdot 4 = 32\). Por fim, some: \(5 + 32 = 37\).
## Densidade e completude em \(\mathbb{R}\)

Diz-se que os números reais são densos: entre quaisquer dois números reais distintos, sempre existe outro. Formalmente, para todo \(a, b \in \mathbb{R}\) com \(a < b\), existe \(c \in \mathbb{R}\) tal que \(a < c < b\). Uma escolha natural é a média aritmética \(c = (a+b)/2\), mas existem infinitos valores com essa propriedade.

Isso distingue \(\mathbb{R}\) dos números inteiros, onde as lacunas são claramente visíveis: não há número inteiro entre 2 e 3. Os números racionais \(\mathbb{Q}\) também são densos, mas incompletos: eles contêm lacunas em pontos como \(\sqrt{2}\) e \(\pi\), que são reais, mas não racionais.

> Os números reais se distinguem por serem simultaneamente densos e completos: toda lacuna é preenchida, e a reta numérica não tem pontos faltantes. A completude é uma propriedade estrutural mais profunda: todo subconjunto não vazio de \(\mathbb{R}\) limitado superiormente tem um supremo (menor limite superior) em \(\mathbb{R}\), e toda sequência de Cauchy de números reais converge para um limite real. Em contrapartida, \(\mathbb{Q}\) é denso, mas não completo: existem sequências de Cauchy de racionais que convergem para um limite irracional.

## Propriedade do fechamento

Entre todas as propriedades que caracterizam os números reais, o fechamento é, de certo modo, a mais fundamental: ele garante que o conjunto \(\mathbb{R}\) é autossuficiente em relação às suas operações básicas. Formalmente, para todos \(a, b \in \mathbb{R}\):

\[
a + b \in \mathbb{R}
\]

\[
a \cdot b \in \mathbb{R}
\]

Em termos simples: quando você soma ou multiplica dois números reais, você sempre obtém um número real como resultado. O resultado nunca escapa do conjunto. Isso pode soar como uma observação trivial, mas o fechamento está longe de ser automático quando trabalhamos com outras coleções de números. Os números inteiros, por exemplo, são fechados em relação à adição e à multiplicação, mas a divisão permite escapar: \(1 \div 2\) não é um número inteiro. Vá um passo além e subtraia dentro dos números naturais: \(3 - 5\) não tem resposta ali. O fechamento, portanto, não é um direito de nascença de todo conjunto numérico, mas algo que precisa ser conquistado, verificado operação por operação, conjunto por conjunto.

> No tratamento axiomático dos números reais, o fechamento é tipicamente listado como o primeiro axioma de corpo. Sem ele, escrever \(a + b\) não teria significado, não haveria garantia de que a soma de dois números reais é ela mesma um número real, e toda a aritmética de \(\mathbb{R}\) repousaria sobre terreno incerto.

## Propriedade comutativa

A propriedade comutativa expressa uma simetria estrutural do sistema dos números reais. Ela afirma que o resultado de uma operação não depende da ordem dos operandos. Dentro dos números reais, essa propriedade vale tanto para a adição quanto para a multiplicação. Formalmente, para todos os números reais \( a, b \in \mathbb{R} \):

\[
a + b = b + a
\]

\[
a \cdot b = b \cdot a
\]

Essa propriedade não é um atalho computacional, mas uma característica intrínseca da estrutura algébrica de \( \mathbb{R} \). De fato, os números reais formam um corpo comutativo, o que significa que tanto a adição quanto a multiplicação são operações binárias comutativas. É importante observar que a comutatividade não se aplica a toda operação algébrica. A subtração e a divisão, por exemplo, não são comutativas em geral:

\[
a - b \neq b - a \quad \text{e} \quad
\frac{a}{b} \neq \frac{b}{a}
\]

Assim, a comutatividade caracteriza operações específicas e desempenha um papel fundamental na simplificação de expressões e na reorganização de termos. Sejam \( a = 3 \) e \( b = 7 \). Então \(3 + 7 = 10\) e \(7 + 3 = 10\). Da mesma forma, \(3 \cdot 7 = 21\) e \(7 \cdot 3 = 21.\) A igualdade dos resultados ilustra que a ordem dos operandos não afeta o resultado.

> De modo mais geral, na manipulação algébrica, a comutatividade nos permite reordenar termos dentro de somas ou produtos. Por exemplo \(2x + 5 = 5 + 2x\), o que pode ser útil ao agrupar termos semelhantes ou organizar expressões em uma forma padrão.

## Propriedade associativa

A propriedade associativa diz respeito à forma como os operandos são agrupados quando mais de dois números são combinados sob a mesma operação. Enquanto a propriedade comutativa nos permite mudar a ordem dos termos, a propriedade associativa nos permite mudar o agrupamento deles sem afetar o resultado. Para os números reais, a associatividade vale tanto para a adição quanto para a multiplicação. Formalmente, para todos \( a, b, c \in \mathbb{R} \):

\[
a + (b + c) = (a + b) + c
\]

\[
a \cdot (b \cdot c) = (a \cdot b) \cdot c
\]

Essas igualdades afirmam que, ao somar ou multiplicar três números reais, a posição dos parênteses não altera o valor final. A operação pode, portanto, ser realizada em etapas sucessivas sem ambiguidade. Como no caso comutativo, a associatividade não vale para todas as operações. A subtração e a divisão não são associativas em geral:

\[
a - (b - c) \neq (a - b) - c
\]

\[
a \div (b \div c) \neq (a \div b) \div c
\]

Assim, a associatividade é uma propriedade estrutural específica da adição e da multiplicação nos números reais.


Sejam \( a = 2 \), \( b = 3 \) e \( c = 4 \). Para a adição:

\[
2 + (3 + 4) = 2 + 7 = 9
\]

\[
(2 + 3) + 4 = 5 + 4 = 9
\]

Para a multiplicação:

\[
2 \cdot (3 \cdot 4) = 2 \cdot 12 = 24
\]

\[
(2 \cdot 3) \cdot 4 = 6 \cdot 4 = 24
\]

Em ambos os casos, o valor não se altera com o reagrupamento. De uma perspectiva estrutural, a associatividade garante que expressões envolvendo adições ou multiplicações repetidas possam ser escritas sem parênteses. Por exemplo, \(a + b + c\) é inequívoca porque qualquer agrupamento produz o mesmo resultado. Essa propriedade é fundamental na álgebra, pois permite que somas e produtos longos sejam manipulados, simplificados e reorganizados sem alterar seu significado.

## Propriedade distributiva

A propriedade distributiva descreve a interação entre a multiplicação e a adição. Enquanto a comutatividade e a associatividade dizem respeito a uma única operação, a propriedade distributiva conecta duas operações distintas e explica como uma se distribui sobre a outra. Nos números reais, a multiplicação se distribui sobre a adição. Formalmente, para todos \( a, b, c \in \mathbb{R} \):

\[
a \cdot (b + c) = a \cdot b + a \cdot c
\]

\[
(b + c) \cdot a = b \cdot a + c \cdot a
\]

Essa propriedade afirma que multiplicar uma soma por um número real é equivalente a multiplicar cada termo da soma individualmente e depois somar os resultados. A lei distributiva também se estende naturalmente à subtração, já que a subtração pode ser interpretada como a adição do inverso aditivo:

\[
a \cdot (b - c) = a \cdot b - a \cdot c
\]


Sejam \( a = 3 \), \( b = 4 \) e \( c = 5 \). Calcule o lado esquerdo:

\[
3 \cdot (4 + 5) = 3 \cdot 9 = 27
\]

Agora calcule o lado direito:

\[
3 \cdot 4 + 3 \cdot 5 = 12 + 15 = 27
\]

Ambas as expressões produzem o mesmo resultado, confirmando a propriedade distributiva. A propriedade distributiva é fundamental na manipulação algébrica. Ela nos permite expandir expressões como \(a(x + y)\) em \(ax + ay\) e, inversamente, fatorar expressões como \(ax + ay\) em \(a(x + y)\).

Assim, a lei distributiva está na base tanto da expansão quanto da fatoração. Ela fornece a ponte estrutural entre a adição e a multiplicação no sistema dos números reais e é essencial para simplificar expressões, resolver equações e desenvolver a álgebra dos polinômios.

> No âmbito dos números reais, a propriedade distributiva é um dos axiomas que definem um corpo, garantindo a coerência entre as estruturas aditiva e multiplicativa.

## Propriedades do elemento neutro

As propriedades do elemento neutro descrevem a existência de elementos especiais nos números reais que deixam outros elementos inalterados sob uma dada operação. Esses elementos são chamados de elementos neutros porque preservam o valor de um número quando combinados com ele. No sistema dos números reais, existem dois elementos neutros: um para a adição e um para a multiplicação.


Existe um único número real, denotado por 0, tal que, para todo \( a \in \mathbb{R} \):

\[
a + 0 = a \quad \text{e} \quad 0 + a = a
\]

O número 0 é chamado de elemento neutro aditivo porque somar zero não altera o valor de um número real. A unicidade desse elemento é importante. Se um número \( n \) satisfaz \(a + n = a \quad \forall \\, a \in \mathbb{R}\), então necessariamente \( n = 0 \).


Existe também um único número real, denotado por 1, tal que, para todo \( a \in \mathbb{R} \):

\[
a \cdot 1 = a \quad \text{e} \quad 1 \cdot a = a
\]

O número 1 é chamado de elemento neutro multiplicativo porque multiplicar por um deixa todo número real inalterado. Como no caso aditivo, esse elemento neutro é único. Se um número \( n \) satisfaz \(a \cdot n = a \quad \forall \\, a \in \mathbb{R}\), então necessariamente \( n = 1 \).

> A existência de elementos neutros é uma das características que definem os números reais como um corpo. O elemento neutro aditivo 0 ancora a estrutura aditiva, enquanto o elemento neutro multiplicativo 1 ancora a estrutura multiplicativa.

## Propriedade do inverso

A propriedade do inverso complementa a propriedade do elemento neutro. Enquanto os elementos neutros deixam os números inalterados, os elementos inversos "desfazem" uma operação e retornam ao elemento neutro. No sistema dos números reais, todo elemento tem um inverso aditivo, e todo elemento não nulo tem um inverso multiplicativo.

Para todo \( a \in \mathbb{R} \), existe um número real, denotado por \( -a \), tal que:

\[
a + (-a) = 0
\]

O número \( -a \) é chamado de inverso aditivo (ou oposto) de \( a \). Sua propriedade definidora é que, quando somado a \( a \), o resultado é o elemento neutro aditivo 0. O inverso aditivo é único. Se um número \( b \) satisfaz \(a + b = 0\), então necessariamente \( b = -a \).


Para todo número real não nulo \(a \in \mathbb{R}\), existe um único número real \(\dfrac{1}{a}\) tal que:

\[
a \cdot \frac{1}{a} = 1
\]

O número \( \dfrac{1}{a} \) é chamado de inverso multiplicativo (ou recíproco) de \( a \). Ele é definido apenas para \( a \neq 0 \), pois nenhum número real multiplicado por 0 pode produzir o elemento neutro multiplicativo 1. Como no caso aditivo, o inverso multiplicativo é único. Se um número \( b \) satisfaz \(a \cdot b = 1\), então necessariamente \( b = \dfrac{1}{a} \).
