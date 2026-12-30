# Teorema de Cauchy para grupos

O teorema de Cauchy para grupos faz parte do currículo de álgebra abstrata. Esta aula desenvolve a ideia em três seções, desde a imagem que o define, passando pelo cálculo principal, até a interpretação.

## O Teorema

O teorema de Cauchy afirma que, se um grupo finito G tem ordem n e um primo p divide n, então G contém um elemento de ordem p. O elemento não precisa ser único, e o subgrupo que ele gera tem ordem p pelo teorema de Lagrange. O resultado é uma recíproca do fato elementar de que a ordem de um elemento divide a ordem do grupo.

O teorema é mais fraco do que os teoremas de Sylow completos, mas muito mais fácil de enunciar. Ele garante pelo menos um elemento de cada ordem prima, não um subgrupo da maior potência de primo possível. Para um grupo de ordem 12, por exemplo, ele garante elementos de ordens 2 e 3, enquanto a teoria de Sylow descreve os subgrupos de ordens 4 e 3.

A demonstração pode ser construída a partir da equação de classe ou a partir de uma ação de grupo sobre tuplas ordenadas. A abordagem por ação conta as tuplas cujas entradas se multiplicam até a identidade e mostra que o número de tuplas fixas é divisível por p. Uma tupla fixa com todas as entradas iguais fornece o elemento procurado.

## Divisores Primos

O número de divisores primos distintos da ordem do grupo é o número de ordens primas diferentes que Cauchy garante. Para n = 60 = 2^2 vezes 3 vezes 5, o teorema garante elementos de ordens 2, 3 e 5. Ele não garante elementos de ordens 4 ou 6, porque essas não são primas.

O maior divisor primo fornece a maior ordem prima que deve aparecer. Isso costuma ser útil em uma questão rápida de existência. Um grupo de ordem 100 = 2^2 vezes 5^2 deve conter um elemento de ordem 5, e a maior ordem prima garantida é 5, não 25.

Contar divisores primos é uma questão de fatorar n e descartar os fatores repetidos. O expoente de um primo não altera a contagem, porque o teorema pede um elemento de ordem p, e não p elevado a uma potência. Essa distinção é a fonte mais comum de erros nos exercícios.

## Grupos de Potência de Primo

Um grupo cuja ordem é p^k, para um primo p, é chamado de p-grupo. Em tal grupo, o único divisor primo é p, então Cauchy garante um elemento de ordem p. O centro de um p-grupo não trivial também é não trivial, o que decorre da equação de classe e é um resultado separado, mas relacionado.

Nem todo elemento de um p-grupo tem ordem p. Um elemento pode ter ordem p^2 ou superior, até p^k. O teorema apenas promete que pelo menos um elemento tem a menor ordem prima não trivial. Para um grupo cíclico de ordem p^k, existe exatamente um subgrupo de ordem p, e seus elementos não identidade têm todos ordem p.

Se a ordem é escrita como p^k, o expoente k conta os fatores primos repetidos. Encontrá-lo é o mesmo que encontrar o expoente na fatoração em primos. Para n = 81 = 3^4, o grupo é um 3-grupo e Cauchy garante um elemento de ordem 3, enquanto o expoente da ordem do grupo é 4.
