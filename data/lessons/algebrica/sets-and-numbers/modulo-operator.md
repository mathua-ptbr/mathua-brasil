# Operador Módulo


## Definição

O operador módulo é uma das operações mais utilizadas na aritmética de números inteiros. Dados dois números inteiros, ele retorna o resto que sobra após dividir o primeiro pelo segundo. Esse operador desempenha um papel central na teoria dos números, na ciência da computação e na construção de diversas estruturas algébricas. Em termos formais, dados dois números inteiros \(a\) e \(n\) com \(n > 0\), o operador módulo é definido da seguinte forma:

\[
a \bmod n = r
\]

\(r\) é o único número inteiro que satisfaz \(0 \le r < n\) e \(a = qn + r\) para algum número inteiro \(q\). O número inteiro \(q\) é o quociente da divisão de \(a\) por \(n\), e \(r\) é o resto. A existência e a unicidade dessa decomposição são garantidas pelo algoritmo da divisão para números inteiros. O número \(n\) é chamado de módulo. Quando \(a\) é positivo, o valor de \(a \bmod n\) coincide com a noção intuitiva de resto aprendida na aritmética elementar. Por exemplo, \(17 \bmod 5 = 2\), pois \(17 = 3 \cdot 5 + 2\). O quociente é 3 e o resto é 2.

> O operador módulo às vezes é escrito como \(a \\, \mathrm{mod} \\, n\) em livros-texto e como "a % n" em muitas linguagens de programação, embora o comportamento para operandos negativos possa diferir entre a definição matemática e implementações específicas de programação.

## Módulo de um número inteiro negativo

Um ponto sutil surge quando \(a\) é negativo. A definição matemática exige que o resto satisfaça \(0 \le r < n\), de modo que o resultado é sempre um número inteiro não negativo estritamente menor que o módulo. Considere \(-7 \bmod 5\). Escrevendo \(-7 = q \cdot 5 + r\) com \(0 \le r < 5\), obtém-se \(q = -2\) e \(r = 3\), pois \(-7 = (-2) \cdot 5 + 3\). Portanto, \(-7 \bmod 5 = 3\), e não \(-2\) como se poderia ingenuamente esperar.

Essa convenção não é universal. Em várias linguagens de programação, o operador `%` segue o sinal do dividendo, de modo que `-7 % 5` retorna \(-2\) em vez de 3. Em um contexto puramente matemático, no entanto, o resto é sempre tomado como não negativo.

## Congruência módulo n

Intimamente relacionada ao operador módulo está a noção de congruência. Dois números inteiros \(a\) e \(b\) são ditos congruentes módulo \(n\) se deixam o mesmo resto quando divididos por \(n\), ou equivalentemente se sua diferença é um múltiplo de \(n\). Essa relação é escrita da seguinte forma:

\[
a \equiv b \pmod{n}
\]

A caracterização equivalente em termos de divisibilidade afirma que \(a \equiv b \pmod{n}\) se e somente se \(n \mid (a - b)\). Por exemplo, \(17 \equiv 2 \pmod 5\) porque \(17 - 2 = 15\) é divisível por 5, e equivalentemente porque tanto 17 quanto 2 deixam resto 2 quando divididos por 5.

É importante distinguir o operador \(a \bmod n\), que produz um número inteiro específico, da congruência \(a \equiv b \pmod n\), que é uma relação entre dois números inteiros. O primeiro é uma função de \(a\) e \(n\); o segundo é uma afirmação que pode ser verdadeira ou falsa dependendo dos números inteiros envolvidos. A congruência módulo \(n\) é uma relação de equivalência sobre os números inteiros.

+ É reflexiva, pois \(a \equiv a \pmod n\) para todo número inteiro \(a\).
+ É simétrica, pois \(a \equiv b \pmod n\) implica \(b \equiv a \pmod n\).
+ É transitiva, pois \(a \equiv b \pmod n\) e \(b \equiv c \pmod n\) juntas implicam \(a \equiv c \pmod n\).
## Propriedades aritméticas

A congruência módulo \(n\) comporta-se bem sob as operações aritméticas usuais, o que é precisamente o que torna a aritmética modular uma ferramenta poderosa. Se \(a \equiv b \pmod n\) e \(c \equiv d \pmod n\), então as seguintes identidades valem:

\[
\begin{align}
a + c &\equiv b + d \pmod n \\\\[6pt]
a - c &\equiv b - d \pmod n \\\\[6pt]
a \cdot c &\equiv b \cdot d \pmod n
\end{align}
\]

Em outras palavras, pode-se substituir qualquer número inteiro por um congruente antes de realizar adição, subtração ou multiplicação, e o resultado ainda será congruente módulo \(n\). Essa propriedade é o que permite que cálculos com números muito grandes sejam reduzidos módulo \(n\) em qualquer etapa intermediária, um truque essencial em criptografia e em muitos contextos algorítmicos.

A elevação a uma potência inteira também é compatível com a congruência. Se \(a \equiv b \pmod n\), então \(a^k \equiv b^k \pmod n\) para todo número inteiro não negativo \(k\). A divisão, por outro lado, é mais delicada e nem sempre se comporta como esperado, pois nem todo número inteiro não nulo possui um inverso multiplicativo módulo \(n\).

> Um elemento não nulo \(a\) possui um inverso multiplicativo módulo \(n\) se e somente se \(\gcd(a, n) = 1\), isto é, se \(a\) e \(n\) são coprimos. Quando tal inverso existe, ele é único módulo \(n\).

## Tabelas de adição e multiplicação

Uma maneira útil de visualizar a aritmética dos resíduos módulo \(n\) é organizar todas as somas ou produtos possíveis em uma tabela quadrada. Cada linha e cada coluna é rotulada por um resíduo, e a entrada na interseção delas é o resultado da operação reduzido módulo \(n\). Para \(n = 4\), a tabela de adição é a seguinte:

| + | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| 0 | 0 | 1 | 2 | 3 |
| 1 | 1 | 2 | 3 | 0 |
| 2 | 2 | 3 | 0 | 1 |
| 3 | 3 | 0 | 1 | 2 |

Cada linha é um deslocamento cíclico da anterior, o que reflete o fato de que adicionar um resíduo fixo permuta os elementos de \(\mathbb{Z}/4\mathbb{Z}\) sem nunca sair do conjunto. Toda linha e toda coluna contém cada resíduo exatamente uma vez, uma característica que vale para a tabela de adição módulo qualquer número inteiro positivo.

A tabela de multiplicação módulo 4 é a seguinte:

| × | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| 0 | 0 | 0 | 0 | 0 |
| 1 | 0 | 1 | 2 | 3 |
| 2 | 0 | 2 | 0 | 2 |
| 3 | 0 | 3 | 2 | 1 |

O comportamento da multiplicação é visivelmente menos regular que o da adição. A linha correspondente a 2 nunca produz 1, o que significa que 2 não admite um inverso multiplicativo módulo 4. Isso é consistente com o fato de que \(\gcd(2, 4) = 2 \neq 1\). Por outro lado, as linhas correspondentes a 1 e 3 produzem 1 em algum momento, refletindo a existência de inversos multiplicativos para os resíduos coprimos com 4.

> Na teoria dos grupos, uma tabela dessa forma é chamada de tabela de Cayley. Ela descreve um grupo finito listando o resultado de sua operação para cada par ordenado de elementos. A tabela de adição módulo \(n\) é precisamente a tabela de Cayley do grupo \((\mathbb{Z}/n\mathbb{Z}, +)\).

## Classes de resíduos

Para um módulo fixo \(n\), a relação de equivalência de congruência particiona o conjunto dos números inteiros em \(n\) subconjuntos disjuntos, chamados de classes de resíduos ou classes de equivalência módulo \(n\). A classe de resíduos de um número inteiro \(a\) é o conjunto de todos os números inteiros congruentes a \(a\) módulo \(n\):

\[
[a]_n = \\{ a + kn : k \in \mathbb{Z} \\}
\]

Dois números inteiros pertencem à mesma classe de resíduos se e somente se são congruentes módulo \(n\). O conjunto de todas as classes de resíduos módulo \(n\) é geralmente denotado por \(\mathbb{Z}/n\mathbb{Z}\) e contém exatamente \(n\) elementos, representados pelos possíveis restos \(0, 1, 2, \ldots, n-1\).

Como caso concreto, tome \(n = 4\). Os números inteiros se dividem em quatro classes de resíduos:

\[
\begin{align}
[0]_4 &= \\{ \ldots, -8, -4, 0, 4, 8, \ldots \\} \\\\[6pt]
[1]_4 &= \\{ \ldots, -7, -3, 1, 5, 9, \ldots \\} \\\\[6pt]
[2]_4 &= \\{ \ldots, -6, -2, 2, 6, 10, \ldots \\} \\\\[6pt]
[3]_4 &= \\{ \ldots, -5, -1, 3, 7, 11, \ldots \\}
\end{align}
\]

Todo número inteiro pertence a exatamente uma dessas quatro classes, e a união das quatro classes é todo o \(\mathbb{Z}\).

## Exemplos

Considere o problema de determinar o dia da semana que será daqui a um determinado número de dias a partir de hoje. Se hoje é quarta-feira e se quer saber que dia será daqui a 100 dias, basta calcular \(100 \bmod 7\). Como \(100 = 14 \cdot 7 + 2\), o resto é 2, então a resposta é dois dias após quarta-feira, ou seja, sexta-feira. O operador módulo captura precisamente a estrutura cíclica da semana.

Um segundo exemplo clássico é a paridade de um número inteiro. Um número inteiro \(a\) é par se \(a \bmod 2 = 0\) e ímpar se \(a \bmod 2 = 1\). As duas classes de resíduos módulo 2 correspondem exatamente aos números inteiros pares e ímpares, e as regras familiares de paridade, como "par mais par é par" ou "ímpar vezes ímpar é ímpar", são casos particulares das propriedades aritméticas das congruências.

Como um exemplo um pouco menos trivial, pode-se usar a aritmética modular para calcular o último dígito de uma potência grande. O último dígito de \(7^{100}\) na base 10 é simplesmente \(7^{100} \bmod 10\). Calculando potências sucessivas de 7 módulo 10, obtém-se \(7, 9, 3, 1, 7, 9, 3, 1, \ldots\), um ciclo de comprimento 4. Como \(100 \bmod 4 = 0\), o expoente cai no final de um ciclo completo, então \(7^{100} \equiv 1 \pmod{10}\). O último dígito de \(7^{100}\) é, portanto, 1.

## Relação com estruturas algébricas

As classes de resíduos módulo \(n\) podem ser somadas e multiplicadas de uma maneira compatível com a aritmética dos números inteiros. Definindo:

\[
[a]_n + [b]_n = [a+b]_n \qquad [a]_n \cdot [b]_n = [a \cdot b]_n
\]

obtêm-se duas operações bem definidas sobre \(\mathbb{Z}/n\mathbb{Z}\), graças à compatibilidade da congruência com a adição e a multiplicação. Sob essas operações, \(\mathbb{Z}/n\mathbb{Z}\) torna-se um anel comutativo finito, e quando \(n\) é primo ele se torna um corpo. O operador módulo, portanto, não é apenas um dispositivo computacional, mas também a base aritmética sobre a qual toda uma família de estruturas algébricas finitas é construída.
