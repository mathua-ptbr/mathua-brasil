> Conteúdo adaptado de [Algebrica](https://algebrica.org/linear-inequalities/), CC BY-NC 4.0

## Introdução às inequações

Uma inequação é uma sentença matemática que envolve expressões algébricas para a qual buscamos os valores das variáveis que tornam a inequação verdadeira. Em geral, uma inequação entre duas expressões algébricas \( A(x) \) e \( B(x) \) é definida como a relação:

\[A(x) > B(x) \]

Resolver uma inequação envolve determinar o conjunto solução, isto é, todos os valores de \( x \) que satisfazem a inequação anterior. As soluções das inequações são subconjuntos de \( \mathbb{R} \) definidos como intervalos.


Dados dois números reais \( a \) e \( b \) com \( a < b \), um intervalo limitado é definido como o conjunto dos números reais entre \( a \) e \( b \), em que \( a \) e \( b \) são os extremos inferior e superior, respectivamente. Um intervalo ilimitado é o conjunto dos números que antecedem \( a \) ou que sucedem \( a \). Se os extremos de um intervalo limitado estiverem incluídos, o intervalo é chamado de fechado; caso contrário, é chamado de aberto.

![](/diagrams/algebrica/inequalities-1.png)

O sinal da inequação determina se o intervalo solução é aberto ou fechado em seu extremo. Uma inequação estrita, expressa com \( > \) ou \( < \), exclui o valor do extremo, resultando em um intervalo aberto. Uma inequação não estrita, expressa com \( \geq \) ou \( \leq \), o inclui, resultando em um intervalo fechado ou semiaberto.

Inequação| Intervalo  
---|---  
\( x > a \)| \( (a, +\infty) \)  
\( x \geq a \)| \( [a, +\infty) \)  
\( x < a \)| \( (-\infty, a) \)  
\( x \leq a \)| \( (-\infty, a] \)  
\( a < x < b \)| \( (a, b) \)  
\( a \leq x \leq b \)| \( [a, b] \)  
  
###### A tabela anterior resume a correspondência entre o sinal da inequação e a notação de intervalo resultante para uma inequação linear de uma variável.


O grau de uma inequação corresponde ao grau do [polinômio](<../polynomials>) \( P(x) \) obtido ao reescrever a inequação na forma \( P(x) > 0 \). Uma inequação linear ou do primeiro grau é definida na forma geral:

\[ax > b\]

Toda inequação do primeiro grau com \( a \neq 0 \) sempre tem um intervalo de valores como solução. A condição \( a \neq 0 \) é essencial. Quando \( a = 0 \), a variável desaparece completamente da inequação, e o problema se reduz a comparar duas constantes. Considere a forma geral com \( a = 0 \).

\[0 \cdot x > b \]

Isso se simplifica para \( 0 > b \). Se \( b < 0 \), a inequação é verdadeira independentemente do valor de \( x \), e o conjunto solução é todo o \( \mathbb{R} \). Se \( b \geq 0 \), a inequação nunca é satisfeita, e o conjunto solução é vazio. Em qualquer dos casos, não há um intervalo determinado por um ponto de fronteira: o resultado é uma verdade global ou uma contradição, e não uma inequação própria do primeiro grau.


Dada uma inequação, uma inequação equivalente pode ser obtida somando-se o mesmo número ou expressão a ambos os lados, desde que a expressão esteja bem definida no mesmo [domínio](<../determining-the-domain-of-a-function/>). A inequação \( 5x - 2 > x + 3 \) é equivalente à inequação \( 4x - 2 > 3 \), subtraindo-se \( x \) de ambos os lados.

Uma inequação equivalente também pode ser obtida dividindo-se ou multiplicando-se ambos os lados pelo mesmo valor não nulo. No entanto, se o valor for negativo, o sinal da inequação deve ser invertido. É sempre útil reescrever uma inequação do primeiro grau como \( -x + 5 < -3 \) na forma \( x - 5 > 3 \). Trocar os sinais exige inverter o sentido da inequação.

## Interpretação geométrica

O conjunto solução de uma inequação linear sempre corresponde a uma semirreta na reta numérica real, isto é, um intervalo ilimitado que se estende indefinidamente em uma direção a partir de um ponto de fronteira.

  * Quando a inequação é estrita, o ponto de fronteira é excluído e a semirreta é aberta nessa extremidade.

  * Quando a inequação é não estrita, o ponto de fronteira pertence ao conjunto solução e a semirreta é fechada.


Considere, por exemplo, a inequação simples \( x \geq 1 \). Seu conjunto solução é a semirreta fechada \( [1, +\infty) \), representada a seguir.

| \[1 \]|   
---|---|---  
| |   
| |   
  
Essa leitura geométrica esclarece por que a solução de uma inequação do primeiro grau nunca é um ponto isolado ou um intervalo limitado: a estrutura linear da expressão \( ax - b \) garante que seu sinal mude exatamente uma vez, em \( x = b/a \), dividindo a reta real em exatamente duas regiões, uma das quais constitui a solução.

## Exemplo 1

Considere a seguinte inequação:

\[-\frac{x}{2} + 5 > 2x - 5\]

O objetivo é reduzi-la à forma padrão \( ax > b \). Como o lado esquerdo contém uma fração com denominador 2, multiplicar ambos os lados por 2 elimina o denominador sem alterar o sentido da inequação, pois o multiplicador é positivo.

\[-x + 10 > 4x - 10\]

Reunindo todos os termos que envolvem \( x \) no lado esquerdo e passando os termos constantes para o lado direito, obtemos o seguinte.

\[-5x > -20\]

Dividindo ambos os lados por \( -5 \), isolamos a variável. Como o divisor é negativo, o sentido da inequação deve ser invertido.

\[x < 4\]

O conjunto solução é o intervalo aberto \( (-\infty, 4) \).

## Como resolver inequações literais do primeiro grau

No caso de inequações literais do primeiro grau, o coeficiente da variável não é uma constante fixa, mas depende de um ou mais parâmetros. Considere a seguinte inequação.

\[z(x - 1) < 2x + 1\]

O primeiro passo é expandir e reunir os termos de modo a reescrever a expressão em uma das formas padrão \( Ax > B \), \( Ax < B \), \( Ax \geq B \) ou \( Ax \leq B \). Expandindo o lado esquerdo e passando todos os termos que envolvem \( x \) para o lado esquerdo, obtemos o seguinte.

\[\begin{align} &zx - z < 2x + 1 \\\\[6pt] &zx - 2x < z + 1 \\\\[6pt] &(z - 2)x < z + 1 \end{align} \]

A inequação está agora na forma \( Ax < B \) com \( A = z - 2 \) e \( B = z + 1 \). Como dividir ambos os lados por \( A \) exige conhecer seu sinal, e o sinal de \( z - 2 \) depende do valor do parâmetro \( z \), é necessário distinguir três casos separados.


Quando \( z > 2 \), o coeficiente \( z - 2 \) é positivo. Dividir ambos os lados por uma quantidade positiva preserva o sentido da inequação, resultando no seguinte.

\[x < \frac{z + 1}{z - 2}\]


Quando \( z = 2 \), o coeficiente \( z - 2 \) se anula. Substituindo esse valor, a inequação se reduz a \( 0 \cdot x < 3 \), que é verdadeira para todo \( x \in \mathbb{R} \). O conjunto solução é todo o \( \mathbb{R} \).


Quando \( z < 2 \), o coeficiente \( z - 2 \) é negativo. Dividir ambos os lados por uma quantidade negativa inverte o sentido da inequação, resultando no seguinte.

\[x > \frac{z + 1}{z - 2}\]

## Inequações com valor absoluto

Inequações com valor absoluto são inequações que seguem as propriedades do [valor absoluto](<../absolute-value>) e têm a forma:

\[|x| < z \]

Em geral, inequações que envolvem valores absolutos não pertencem à classe das inequações lineares, pois a presença da função valor absoluto altera o comportamento da expressão ao introduzir uma descontinuidade que rompe sua estrutura linear. No entanto, por meio de um processo adequado de decomposição, elas podem ser transformadas em um ou mais sistemas equivalentes de inequações lineares, permitindo que sejam analisadas com os mesmos métodos aplicados às inequações do primeiro grau.


Para resolvê-las, precisamos considerar o sinal do valor absoluto, dividindo-o em dois casos:

  * \( |x| < z \) se e somente se \(-z < x < z\).
  * \( |x| > z \) se e somente se \( x < -z \quad \text{ou} \quad x > z \).


Devemos, portanto, resolver um sistema de inequações resultante dos possíveis casos considerados na análise. O processo é um pouco mais complicado do que o de equações lineares simples, e é preciso prestar bastante atenção aos sinais e ao sentido da inequação durante os cálculos.

## Exemplo 2

Vamos tentar resolver a seguinte inequação com valor absoluto:

\[|x - 1| < 2x + 4 \]


Primeiro, estudamos o sinal de \(|x - 1|\). Temos:

\[|x - 1| = \begin{cases} x - 1 & \quad x \ge 1 \\\\[0.8em] -x + 1 & \quad x < 1 \end{cases} \]


Substituindo o primeiro ramo na inequação e resolvendo, obtemos o seguinte sistema.

\[\begin{cases} x \geq 1 \\\\[6pt] x - 1 < 2x + 4 \end{cases} \]

| \[-5\]| \[1\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
A segunda inequação se reduz a \( x > -5 \). A solução do sistema é a interseção de \( x \geq 1 \) e \( x > -5 \), que é \( x \geq 1 \).


Substituindo o segundo ramo na inequação e resolvendo, obtemos o seguinte sistema:

\[\begin{cases} x < 1 \\\\[6pt] -x + 1 < 2x + 4 \end{cases} \]

| \( -1 \)| 1|   
---|---|---|---  
| | |   
| | |   
| | |   
  
A segunda inequação se reduz a \( x > -1 \). A solução do sistema é a interseção de \( x < 1 \) e \( x > -1 \), que é o intervalo aberto \( (-1, 1) \).

A solução completa é obtida tomando-se a união dos dois conjuntos solução parciais. Como \( x \geq 1 \) e \( (-1, 1) \) são intervalos adjacentes que, juntos, cobrem todos os valores maiores que \( -1 \), a solução da inequação é a seguinte.

\[x > -1\]

## Referências selecionadas

  * **Stony Brook University**. [Linear Inequalities](https://www.math.stonybrook.edu/Videos/MAP103Online/Handouts/Lecture-17-Handout.pdf)

  * **Stony Brook University**. [Absolute Value Inequalities](https://www.math.stonybrook.edu/Videos/MAP103Online/Handouts/Lecture-18-Handout.pdf)

  * **Harvard University**. [Appendix H: Interpreting and Working with Inequalities](https://abel.math.harvard.edu/archive/xb_spring_03/icearchive1/webAPPH.pdf)

  * **University of Houston**. [Interval Notation and Linear Inequalities](https://online.math.uh.edu/Math1300-unpaid/ch1/s17/1300_Ch1_Section7.pdf)
