# Decomposição em Frações Parciais


## Introdução

A decomposição em frações parciais é um método que permite reescrever uma função racional como uma soma de frações, com base na ideia de que, quando o denominador pode ser fatorado em seus componentes irredutíveis, a função original pode ser expressa como uma combinação de termos básicos. Considere, por exemplo, uma função racional da forma:

\[\frac{P(x)}{Q(x)}\]

Temos as seguintes restrições:

+ \(P(x)\) e \(Q(x)\) são polinômios.
+ o grau de \(P(x)\) é estritamente menor que o grau de \(Q(x)\).

O procedimento consiste em fatorar \(Q(x)\) e reescrever \(P(x)/Q(x)\) como uma soma de frações cujos denominadores são esses fatores. O resultado é uma soma de frações elementares, um termo para cada fator linear ou quadrático irredutível de \(Q(x)\).

> O método é útil, por exemplo, ao integrar funções racionais: cada fração parcial tem uma primitiva padrão.


## Exemplo 1

Para ilustrar como o método funciona, considere a seguinte função racional:
\[
\frac{5x + 4}{(x - 2)(2x + 3)}
\]
Tanto o numerador quanto o denominador são polinômios, e o grau do numerador é estritamente menor que o grau do denominador. Portanto, a expressão é uma função racional própria, e as condições necessárias para aplicar o método das frações parciais são satisfeitas.

Como primeiro passo, reescrevemos a função como uma soma de dois termos mais simples, cada um tendo como denominador um dos fatores lineares do denominador. Em outras palavras, buscamos constantes \(A\) e \(B\) tais que a expressão possa ser escrita como
\[
\frac{5x + 4}{(x - 2)(2x + 3)} = \frac{A}{x - 2} + \frac{B}{2x + 3} \tag{1}
\]
Neste ponto, nosso objetivo é determinar as constantes \(A\) e \(B\) de modo que a identidade acima seja válida para todos os valores reais de \(x\). Multiplicando ambos os lados da equação \((1)\) por \((x - 2)(2x + 3)\), eliminamos os denominadores e obtemos a identidade polinomial:
\[
5x + 4 = A(2x + 3) + B(x - 2) \tag{2}
\]
Essa relação deve valer para todo valor de \(x\). A vantagem dessa transformação é que ela converte a expressão racional original em uma equação envolvendo apenas polinômios, permitindo determinar os coeficientes desconhecidos por meio de comparação algébrica direta. Para encontrar \(A\) e \(B\), aplicamos um procedimento simples conhecido como regra da cobertura. A ideia é atribuir valores estratégicos a \(x\) de modo a eliminar um coeficiente de cada vez: ao escolher valores que anulam um dos fatores lineares, removemos o termo correspondente da equação e podemos resolver diretamente para o coeficiente restante.

Por exemplo, ao escolher \(x = 2\), eliminamos o termo que envolve \(B\), pois o fator \((x - 2)\) se anula. Substituindo \(x = 2\) na identidade \((2)\), obtemos:
\[
5(2) + 4 = A(2 \cdot 2 + 3) + B(0)
\]
Isso se simplifica para:
\[
14 = 7A
\]
e, portanto:
\[
A = 2
\]
Para determinar \(B\), escolhemos o valor de \(x\) que anula o fator \(2x + 3\). Fazendo \(x = -\dfrac{3}{2}\), eliminamos o termo que envolve \(A\). Substituindo esse valor na identidade \((2)\), obtemos:
\[
5\left(-\frac{3}{2}\right) + 4 = A(0) + B\left(-\frac{3}{2} - 2\right)
\]
Simplificando cada termo, obtemos:
\[
-\frac{7}{2} = -\frac{7}{2}\\, B
\]
e, portanto:
\[
B = 1
\]

Substituindo os valores de \(A\) e \(B\) na equação \((1)\), a função racional original admite a representação em frações parciais:

\[
\frac{5x + 4}{(x - 2)(2x + 3)} = \frac{2}{x - 2} + \frac{1}{2x + 3}
\]


## Aplicação ao cálculo de integrais

Como mencionado no início, a decomposição em frações parciais é útil em contextos práticos, especialmente ao integrar funções racionais. Retomando a função do Exemplo 1, considere a integral:

\[
\int \frac{5x + 4}{(x - 2)(2x + 3)} \\, dx
\]

Nessa forma, a expressão não é simples de calcular, mas, uma vez que o integrando é reescrito como uma soma de termos mais simples, obtemos:

\[
\int \frac{5x + 4}{(x - 2)(2x + 3)} \\, dx = \int \left( \frac{2}{x - 2} + \frac{1}{2x + 3} \right) \\, dx
\]

Pela propriedade da linearidade, a integral de uma soma é igual à soma das integrais. Assim:

\[
\int \frac{5x + 4}{(x - 2)(2x + 3)} \\, dx = 2 \int \frac{1}{x - 2} \\, dx + \int \frac{1}{2x + 3} \\, dx
\]

Cada termo do lado direito pode agora ser calculado usando fórmulas logarítmicas padrão:

\[
\int \frac{1}{x - 2} \\, dx = \ln|x - 2| + c_{1}
\]

\[
\int \frac{1}{2x + 3} \\, dx = \frac{1}{2} \ln|2x + 3| + c_{2}
\]

Combinando os resultados, obtemos a primitiva da função racional original:

\[
\int \frac{5x + 4}{(x - 2)(2x + 3)} \\, dx = 2 \ln|x - 2| + \frac{1}{2} \ln|2x + 3| + c
\]


## Estrutura geral da decomposição em frações parciais

A decomposição de uma função racional em frações parciais é regida por uma regra sistemática que depende exclusivamente da fatoração do denominador. Uma vez que o denominador é expresso como um produto de fatores lineares e quadráticos irredutíveis, possivelmente com multiplicidade maior que um, a função racional admite uma representação como uma soma de termos elementares, cada um determinado por um desses fatores.

A cada fator linear da forma \(x + a\) corresponde um termo:

\[
\frac{A}{x + a}
\]

Se o fator ocorre com multiplicidade \(k\), a decomposição inclui \(k\) termos, um para cada potência até \(k\):

\[
\frac{A_{1}}{x + a}
+ \frac{A_{2}}{(x + a)^{2}}
+ \cdots
+ \frac{A_{k}}{(x + a)^{k}}
\]

A cada fator quadrático irredutível \(x^{2} + ax + b\) corresponde um termo:

\[
\frac{Bx + C}{x^{2} + ax + b}
\]

O numerador é um polinômio linear porque o denominador tem grau dois, e uma fração própria com tal denominador admite um numerador de grau no máximo um. Se o fator quadrático se repete \(k\) vezes, a decomposição contém a sequência completa:

\[
\frac{B_{1}x + C_{1}}{x^{2} + ax + b}
+ \frac{B_{2}x + C_{2}}{(x^{2} + ax + b)^{2}}
+ \cdots
+ \frac{B_{k}x + C_{k}}{(x^{2} + ax + b)^{k}}
\]

> Toda função racional cujo denominador se fatora sobre os números reais admite uma representação única em frações parciais, determinada a menos dos valores dos coeficientes.


## Exemplo 2

Consideremos agora um exemplo mais complicado. Queremos encontrar a decomposição em frações parciais da função racional:

\[
\frac{1}{x^{3} - 6x^{2} + 11x - 6}
\]

Embora o numerador já seja o mais simples possível, o denominador é um polinômio cúbico, e sua fatoração guiará todo o processo de decomposição. Nosso primeiro passo é fatorar o denominador em seus componentes irredutíveis. Testando possíveis raízes racionais, verificamos que \(x = 1\) satisfaz:

\[
1 - 6 + 11 - 6 = 0
\]

logo \((x - 1)\) é um fator. Dividindo o polinômio por \((x - 1)\) usando o método de Briot-Ruffini, temos:

\[
\begin{array}{r|rrrr}
1 & 1 & -6 & 11 & -6 \\\\[6pt]
  &   & 1 & -5 & 6 \\\\[6pt]
\hline
  & 1 & -5 & 6 & 0
\end{array}
\]

Dessa forma, obtemos o quociente \(x^{2} - 5x + 6\), que se fatora ainda mais como:

\[
x^{2} - 5x + 6 = (x - 2)(x - 3)
\]

A fatoração completa do denominador é, portanto:

\[
x^{3} - 6x^{2} + 11x - 6 = (x - 1)(x - 2)(x - 3)
\]

Como todos os fatores são lineares e distintos, a função racional admite a decomposição:

\[
\frac{1}{(x - 1)(x - 2)(x - 3)} = \frac{A}{x - 1} + \frac{B}{x - 2} + \frac{C}{x - 3}
\]

Para determinar as constantes \(A\), \(B\) e \(C\), multiplicamos ambos os lados pelo denominador comum \((x - 1)(x - 2)(x - 3)\), obtendo a identidade polinomial:

\[
1 = A(x - 2)(x - 3) + B(x - 1)(x - 3) + C(x - 1)(x - 2)
\]

Essa relação deve valer para todo \(x\) real. Substituindo valores que anulam cada fator linear por vez, eliminamos dois dos três termos de cada vez e resolvemos diretamente para o coeficiente restante. Fazendo \(x = 1\), eliminamos as contribuições de \(B\) e \(C\), restando:

\[
1 = A(1 - 2)(1 - 3) = 2A
\]

de modo que \(A = \tfrac{1}{2}\). Fazendo \(x = 2\), obtemos:

\[
1 = B(2 - 1)(2 - 3) = -B
\]

de onde \(B = -1\). Por fim, fazendo \(x = 3\), obtemos:

\[
1 = C(3 - 1)(3 - 2) = 2C
\]

e, portanto, \(C = \tfrac{1}{2}\).

Substituindo os três valores na decomposição, a função racional original pode ser escrita como:

\[
\frac{1}{x^{3} - 6x^{2} + 11x - 6} = \frac{1}{2(x - 1)} - \frac{1}{x - 2} + \frac{1}{2(x - 3)}
\]

> Isso expressa a função racional original como uma soma de frações elementares, cada uma associada a um dos fatores lineares do denominador, e mostra como o método das frações parciais se estende naturalmente a denominadores de grau mais alto, uma vez que tenham sido devidamente fatorados.


## Exemplo 3

Consideremos agora um caso em que um dos fatores lineares do denominador aparece com multiplicidade maior que um. Queremos encontrar a decomposição em frações parciais da função racional:

\[
\frac{2x + 3}{(x - 1)^{2}(x + 2)}
\]

O denominador já está fatorado, mas o fator \((x - 1)\) aparece elevado ao quadrado. De acordo com a regra geral, a decomposição deve, portanto, incluir dois termos distintos associados a esse fator repetido, um para cada potência até a multiplicidade. Podemos escrever:

\[
\frac{2x + 3}{(x - 1)^{2}(x + 2)} = \frac{A}{x - 1} + \frac{B}{(x - 1)^{2}} + \frac{C}{x + 2}
\]

Multiplicando ambos os lados pelo denominador comum \((x - 1)^{2}(x + 2)\), obtemos a identidade polinomial:

\[
2x + 3 = A(x - 1)(x + 2) + B(x + 2) + C(x - 1)^{2} \tag{3}
\]

Essa relação deve valer para todo \(x\) real. Para determinar as três constantes, combinamos agora duas técnicas complementares. A regra da cobertura nos permite calcular \(B\) e \(C\) diretamente. Fazendo \(x = 1\), anulamos tanto \((x - 1)\) quanto \((x - 1)^{2}\), eliminando as contribuições de \(A\) e \(C\):

\[
2(1) + 3 = B(1 + 2)
\]

o que dá \(B = \tfrac{5}{3}\). Fazendo \(x = -2\), anulamos \((x + 2)\) e eliminamos as contribuições de \(A\) e \(B\):

\[
2(-2) + 3 = C(-2 - 1)^{2}
\]

o que dá \(C = -\tfrac{1}{9}\). A constante \(A\), no entanto, não pode ser obtida da mesma forma: nenhum valor real de \(x\) anula apenas os fatores associados a \(B\) e \(C\) deixando \(A\) isolado. Para determiná-la, aplicamos o método de comparação de coeficientes, que consiste em expandir o lado direito da identidade \((3)\) e igualar os coeficientes de potências iguais de \(x\) com os do lado esquerdo. Expandindo o lado direito, obtemos:

\[
\begin{align}
A(x - 1)(x + 2) &= A x^{2} + A x - 2A \\\\[6pt]
B(x + 2) &= B x + 2B \\\\[6pt]
C(x - 1)^{2} &= C x^{2} - 2C x + C
\end{align}
\]

Agrupando os termos por grau, o lado direito da identidade \((3)\) se torna:

\[
(A + C)\, x^{2} + (A + B - 2C)\, x + (-2A + 2B + C)
\]

Como o lado esquerdo é \(2x + 3\), o coeficiente de \(x^{2}\) no lado direito deve se anular, e obtemos a relação:

\[
A + C = 0
\]

Substituindo o valor \(C = -\tfrac{1}{9}\) encontrado acima, obtemos \(A = \tfrac{1}{9}\).

Substituindo as três constantes na decomposição, a função racional original admite a representação em frações parciais:

\[
\frac{2x + 3}{(x - 1)^{2}(x + 2)} = \frac{1}{9(x - 1)} + \frac{5}{3(x - 1)^{2}} - \frac{1}{9(x + 2)}
\]

> Este exemplo mostra que, quando o denominador contém um fator linear repetido, a regra da cobertura ainda determina os coeficientes associados à maior potência de cada fator, enquanto os coeficientes restantes são recuperados pela comparação dos coeficientes da identidade polinomial.


## Exemplo 4

Consideremos agora um caso em que o denominador contém um fator quadrático irredutível. Queremos encontrar a decomposição em frações parciais da função racional:

\[
\frac{3x + 1}{(x - 1)(x^{2} + 1)}
\]

O fator \(x^{2} + 1\) tem discriminante \(\Delta = -4 < 0\), portanto não tem raízes reais e não pode ser fatorado mais sobre os números reais. De acordo com a regra geral, o termo da decomposição associado a esse fator deve, portanto, ter numerador de grau no máximo um. Podemos escrever:

\[
\frac{3x + 1}{(x - 1)(x^{2} + 1)} = \frac{A}{x - 1} + \frac{Bx + C}{x^{2} + 1}
\]

Multiplicando ambos os lados pelo denominador comum \((x - 1)(x^{2} + 1)\), obtemos a identidade polinomial:

\[
3x + 1 = A(x^{2} + 1) + (Bx + C)(x - 1) \tag{4}
\]

Essa relação deve valer para todo \(x\) real. A regra da cobertura ainda nos permite determinar a constante \(A\), pois \(x = 1\) anula o fator \((x - 1)\) e elimina a contribuição de \(Bx + C\). Substituindo na identidade \((4)\), obtemos:

\[
3(1) + 1 = A(1^{2} + 1)
\]

o que se simplifica para \(4 = 2A\) e, portanto, \(A = 2\).

Para determinar \(B\) e \(C\), aplicamos o método de comparação de coeficientes, pois nenhum valor real de \(x\) anula o fator \(x^{2} + 1\). Expandindo o lado direito da identidade \((4)\), obtemos:

\[
\begin{align}
A(x^{2} + 1) &= A x^{2} + A \\\\[6pt]
(Bx + C)(x - 1) &= B x^{2} - B x + C x - C
\end{align}
\]

Agrupando os termos por grau, o lado direito se torna:

\[
(A + B)\, x^{2} + (-B + C)\, x + (A - C)
\]

Como o lado esquerdo da identidade \((4)\) é \(3x + 1\), os coeficientes de potências iguais de \(x\) em ambos os lados devem coincidir. Isso produz o sistema:

\[
\begin{align}
A + B &= 0 \\\\[6pt]
-B + C &= 3 \\\\[6pt]
A - C &= 1
\end{align}
\]

Substituindo \(A = 2\) na primeira equação, obtemos \(B = -2\). Substituindo \(A = 2\) na terceira equação, obtemos \(C = 1\). A segunda equação \(-(-2) + 1 = 3\) é automaticamente satisfeita, confirmando a consistência dos valores encontrados.

Substituindo as três constantes na decomposição, a função racional original admite a representação em frações parciais:

\[
\frac{3x + 1}{(x - 1)(x^{2} + 1)} = \frac{2}{x - 1} + \frac{-2x + 1}{x^{2} + 1}
\]

> Este exemplo mostra como o método das frações parciais lida com um fator quadrático irredutível: o numerador correspondente é tomado como um polinômio genérico de grau um, e seus coeficientes são recuperados pela comparação dos


## O caso das funções racionais impróprias

Na forma apresentada acima, o método das frações parciais exige que a função racional seja própria, isto é, \(\deg P(x) < \deg Q(x)\). Quando essa condição não é satisfeita, a função é imprópria, e um passo preliminar precede a decomposição. O numerador é dividido pelo denominador por meio da divisão de polinômios, produzindo um quociente \(S(x)\) e um resto \(R(x)\). A função racional se reescreve então como:

\[
\frac{P(x)}{Q(x)} = S(x) + \frac{R(x)}{Q(x)}
\]

com \(\deg R(x) < \deg Q(x)\). O primeiro termo é um polinômio e não requer tratamento adicional; o segundo é uma função racional própria, à qual as regras das frações parciais se aplicam diretamente. Considere, por exemplo:

\[
\frac{x^{3} + 2x}{x^{2} - 1}
\]

O numerador tem grau três e o denominador grau dois, portanto a função é imprópria. A divisão de polinômios de \(x^{3} + 2x\) por \(x^{2} - 1\) produz o quociente \(x\) e o resto \(3x\), dando:

\[
\frac{x^{3} + 2x}{x^{2} - 1} = x + \frac{3x}{x^{2} - 1}
\]

A parte polinomial está agora separada da parte racional própria, e o método das frações parciais se aplica a esta última após fatorar \(x^{2} - 1 = (x - 1)(x + 1)\).

> Quando a condição de grau não é satisfeita, a divisão preliminar é realizada primeiro; a decomposição em frações parciais é então aplicada ao resto próprio, nunca à expressão imprópria original.
