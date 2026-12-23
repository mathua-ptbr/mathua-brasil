> Conteúdo adaptado de [Algebrica](https://algebrica.org/quadratic-inequalities/), CC BY-NC 4.0

## O que são inequações do 2º grau?

Uma inequação do 2º grau ou [inequação](<../inequalities/>) de grau dois é uma inequação [polinomial](<../polynomials/>) de segundo grau em uma variável. A forma geral de uma inequação do 2º grau apresenta a mesma organização de termos que uma [equação do 2º grau](<../quadratic-equations/>), mas, em vez do sinal de igual, apresenta os sinais \( > \), \( < \), \( \geq \) ou \( \leq \).

Uma inequação do 2º grau tem a forma:

\[ax^2 + bx + c \gt 0 \quad \text{onde} \quad a \neq 0\]

  * Os coeficientes \(a\), \(b\) e \(c\) são constantes e \(x\) representa a variável.
  * \(a\) é o coeficiente do termo quadrático \(x^2\), \(b\) o coeficiente do termo linear \(x\) e \(c\) o termo constante.
  * Quando \(a\) é igual a zero, a equação degenera em uma equação linear \(bx + c = 0\), ou em uma equação constante, dependendo dos valores de \(b\) e \(c\).


Inequações do 2º grau que não estão na forma geral podem ser convertidas transferindo todos os termos para um lado, resultando em zero no lado direito. Por exemplo, a inequação:

\[x^2 + 3 < 2x + 1\]

é reescrita como \(x^2 - 2x + 2 < 0\) antes de aplicar os métodos descritos nesta seção.

## A natureza das soluções de uma inequação do 2º grau

A solução de uma inequação do 2º grau é tipicamente expressa como um intervalo de valores que satisfazem a inequação, e não como um único valor. Dependendo do sinal da expressão quadrática e da natureza de suas raízes, a solução pode consistir em:

  * um intervalo aberto ou fechado (um conjunto contínuo de valores),
  * dois intervalos separados,
  * um único valor, nos casos em que a inequação é satisfeita apenas em um ponto,
  * ou nenhuma solução, quando a inequação nunca é verdadeira para nenhum número real.


Esses resultados dependem do discriminante da equação do 2º grau associada e da direção do símbolo da inequação \(\gt, \lt \). Compreender essa estrutura é essencial para interpretar o comportamento gráfico da parábola e identificar quais regiões da reta numérica satisfazem a condição.

## Método de resolução

O primeiro passo para resolver uma inequação do 2º grau é encontrar as soluções da equação de segundo grau correspondente. Em seguida, com base no sinal da inequação, pode-se determinar o intervalo de valores que a satisfazem. Existem dois métodos amplamente utilizados para obter as soluções da equação do 2º grau: a [fórmula de Bhaskara](<../quadratic-formula/>) e o [método de fatoração](<../factoring-quadratic-equations/>).

##### A fórmula de Bhaskara fornece soluções para qualquer equação do 2º grau de maneira direta e sistemática, enquanto o método de fatoração consiste em fatorar a expressão quadrática para obter suas soluções. Ambos os métodos são práticos e amplamente utilizados para resolver equações do 2º grau.


Dada uma inequação na forma geral \(ax^2 +bx +c \gt 0\) ou \(ax^2 +bx +c \lt 0\), vamos transformá-la na equação associada igualando o polinômio a zero. Assim, obtemos uma equação de segundo grau na forma:  
\[ax^2 +bx +c = 0 \]

As [raízes](<../roots-of-a-polynomial/>) reais da equação associada dividem a reta real em subintervalos nos quais o polinômio quadrático mantém um sinal constante. Determinando o sinal da expressão em cada um desses intervalos, podemos identificar os valores que satisfazem a inequação.

###### Muitas vezes é útil entender como o comportamento de uma expressão quadrática muda quando os coeficientes dependem de um parâmetro. Nesses casos, o sinal da expressão quadrática é governado pelo discriminante em função do parâmetro, e os intervalos de positividade ou negatividade podem se deslocar de acordo. Uma discussão completa desse tópico pode ser encontrada na entrada dedicada sobre [equações do 2º grau com parâmetros](<../quadratic-equations-with-parameters/>).

## Soluções quando \(\Delta > 0\)

Como mencionado anteriormente, as inequações do 2º grau, diferentemente das equações, tipicamente produzem um conjunto solução que consiste em um intervalo de valores, determinado pelo sinal da inequação. Dado \(\Delta > 0\) (o discriminante da [fórmula de Bhaskara](<../quadratic-formula/>)), a equação associada tem duas raízes reais distintas \(x_1\) e \(x_2\). Supondo, por simplicidade, que \(x_1 < x_2\), temos os seguintes casos:

Quando a inequação é da forma \(ax^2+bx+c \geq 0\) ou \(ax^2+bx+c > 0\):

\[\begin{align} x \leq x_1 \lor x \geq x_2 &\quad \text{para} \quad ax^2+bx+c \geq 0 \\\\[0.5em] x < x_1 \lor x > x_2 &\quad \text{para} \quad ax^2+bx+c > 0 \end{align} \]

Quando a inequação é da forma \(ax^2+bx+c \leq 0\) ou \(ax^2+bx+c < 0\):

\[\begin{align} x_1 \leq x \leq x_2 &\quad \text{para} \quad ax^2+bx+c \leq 0 \\\\[0.5em] x_1 < x < x_2 &\quad \text{para} \quad ax^2+bx+c < 0 \end{align} \]

Do ponto de vista geométrico, lembrando que um polinômio de segundo grau representa uma [parábola](<../parabola/>), obtemos os seguintes intervalos:

![](/diagrams/algebrica/quadratic-inequalities-1-1.png)

###### Salvo indicação em contrário, a hipótese \(a > 0\) é mantida ao longo de toda esta página. Se \(a < 0\), a parábola tem concavidade voltada para baixo, e os conjuntos solução nas seções seguintes se invertem: expressões positivas para \(a > 0\) tornam-se negativas para \(a < 0\), e vice-versa.

## Soluções quando \(\Delta = 0\)

Quando \(\Delta = 0\), a equação associada tem uma única raiz real de multiplicidade dois, denotada \(x_1 = x_2\). Temos os seguintes casos:

Quando a inequação é da forma \(ax^2+bx+c \geq 0\) ou \(ax^2+bx+c > 0\):

\[\begin{align} \forall , x &\quad \text{para} \quad ax^2+bx+c \geq 0 \\\\[0.5em] \forall , x \neq x_1 &\quad \text{para} \quad ax^2+bx+c > 0 \end{align} \]

Quando a inequação é da forma \(ax^2+bx+c \leq 0\) ou \(ax^2+bx+c < 0\):

\[\begin{align} x = x_1 &\quad \text{para} \quad ax^2+bx+c \leq 0 \\\\[0.5em] \not\exists , x &\quad \text{para} \quad ax^2+bx+c < 0 \end{align} \]

Do ponto de vista geométrico, quando \(\Delta = 0\), a curva assume sempre valores positivos (supondo que o coeficiente \(a\) seja maior que zero). O único ponto em que a curva toca o eixo x é na raiz dupla, onde o valor da expressão é zero \(x_1 = x_2\).

![](/diagrams/algebrica/quadratic-inequalities-2.png)

## Soluções quando \(\Delta \lt 0\)

Dado \( \Delta < 0 \), a equação do 2º grau associada tem [raízes complexas](<../quadratic-equations-with-complex-solutions/>). Portanto, a parábola não intersecta o eixo x. Com base no sinal da inequação e no sinal do coeficiente principal ( a ), distinguimos os seguintes casos:

  * Quando a inequação é da forma \(ax^2+bx+c \geq 0 \) ou \(ax^2+bx+c \gt 0 \) temos, para ambos os casos: \(\forall \, x\)

  * Quando a inequação é da forma \(ax^2+bx+c \leq 0 \) ou \(ax^2+bx+c \lt 0 \) temos, para ambos os casos: \(\not\exists \; x\)


![](/diagrams/algebrica/quadratic-inequalities-3.png)

Quando o coeficiente \( a \) é positivo, a concavidade da parábola é voltada para cima, enquanto quando \( a \) é negativo, a concavidade é voltada para baixo. Nos exemplos, supusemos que as expressões foram reescritas na forma \( ax^2 + bx + c > 0 \) com \( a \) positivo, resultando em uma parábola com concavidade voltada para cima.

## Exemplo 1

Resolva a inequação do 2º grau: \[2x^2 +5x - 3 \gt 0 \]

Como ilustrado acima, o primeiro passo fundamental é passar para a equação do 2º grau associada, igualando o polinômio a zero:

\[2x^2+5x-3 = 0 \]

Agora usamos a [fórmula de Bhaskara](<../quadratic-formula/>) para encontrar as soluções da equação.

\[\begin{align} x_{1,2} &= \frac{-5 \pm \sqrt{5^2 -4\cdot(2)\cdot(-3)}}{2\cdot 2} \\\\[1em] &= \frac{-5 \pm \sqrt{25 +24}}{4} \\\\[1em] &= \frac{-5 \pm 7}{4} \\\\[1em] \end{align}\]


Obtemos: \[x_1 = \frac{2}{4} \to \frac{1}{2} \] \[x_2 = - \frac{12}{4} \to -3 \]


Agora determinamos o intervalo de soluções da inequação. Podemos usar o método gráfico para determiná-lo visualmente. A inequação é da forma \(ax^2 +bx +c \gt 0\). Temos:

| \[-3\]| \[\frac{1}{2}\]|   
---|---|---|---  
| | |   
| | |   
  
A solução da inequação é: \[x \lt -3 \;\lor\; x \gt \frac{1}{2} \quad\text{ou}\quad x \in \left(-\infty, -3\right) \cup \left(\frac{1}{2}, +\infty\right) \]

Se a inequação fosse da forma \(2x^2 +5x - 3 \lt 0\) teríamos:

| \[-3\]| \[\frac{1}{2}\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
Nesse caso, o intervalo de valores a considerar é \(-3 \lt x \lt \frac{1}{2}\) e a solução da equação é \(x \in \left(-3,\frac{1}{2}\right)\).

## Análise de sinais

Outro método útil para resolver inequações é a [análise de sinais](<../sign-analysis-in-inequalities/>). Esse método é usado para determinar os intervalos em que uma dada expressão é positiva, negativa ou zero. Por exemplo, considere a seguinte inequação:

\[x^2 - 2x - 3 > 0 \]

O polinômio pode ser [fatorado](<../factoring-ac-method/>) da seguinte forma:

\[(x - 3)(x + 1) > 0 \]

De acordo com a regra do produto dos sinais, esse polinômio fatorado no produto de dois fatores é positivo quando a seguinte condição é satisfeita:

\[\begin{align} &x - 3 > 0 \rightarrow x > 3 \\\\[0.5em] &x + 1 >0 \rightarrow x > -1 \end{align} \]

Agora, representamos os valores em uma reta numérica e marcamos os intervalos correspondentes de positividade e negatividade. Temos:

| | \[-1 \]| \[3 \]  
---|---|---|---  
\[x + 1 > 0 \]| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\[x -3 > 0 \]| \( \boldsymbol{-} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\[(x + 1)(x - 3) > 0 \]| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
  
###### Um produto de dois fatores é positivo quando ambos os fatores têm o mesmo sinal, e negativo quando têm sinais opostos; um tratamento completo desse método está disponível na entrada dedicada sobre [análise de sinais](<../sign-analysis-in-inequalities/>).

Na última linha, inserimos o resultado do produto dos sinais entre o sinal da linha 1 e o da linha 2, para cada intervalo. Os intervalos que satisfazem nossa inequação inicial são:

\[x < -1 \quad \text{e} \quad x > 3 \]

Em notação de intervalo, o conjunto solução é:

\[(-\infty, -1) \cup (3, +\infty)\]

Traçando a curva nos eixos, obtemos:

![](/diagrams/algebrica/quadratic-inequalities-4-1.png)

Dessa forma, resolvemos a inequação usando a tabela de sinais sem recorrer à resolução da equação do 2º grau associada pela [fórmula de Bhaskara](<../quadratic-formula>), o que teria levado ao mesmo resultado.

## Exemplo 2

Considere a seguinte inequação, em que o discriminante desempenhará um papel decisivo na determinação da solução: \[3x^2 - 2x + 5 > 0\]

O discriminante da equação associada \(3x^2 - 2x + 5 = 0\) é calculado da seguinte forma: \[\Delta = (-2)^2 - 4 \cdot 3 \cdot 5 = 4 - 60 = -56\]

Como \(\Delta < 0\) e o coeficiente principal \(a = 3 > 0\), a parábola tem concavidade voltada para cima e não intersecta o eixo x.

![Inequações do 2º grau.](/diagrams/algebrica/quadratic-inequalities-8.png)

Como resultado, a expressão quadrática permanece estritamente positiva para todos os valores reais de \(x\).

A solução é: \[\forall \, x \in \mathbb{R}\]

## Referências selecionadas

  * **Stony Brook University**. [Quadratic Inequalities](https://www.math.stonybrook.edu/Videos/MAP103Online/Handouts/Lecture-31-Handout.pdf)
  * **University of Illinois at Chicago, J. Baldwin**. [Solving Inequalities and Quadratics](http://homepages.math.uic.edu/~jbaldwin/alginit/solquadsh.pdf)
  * **University of Chicago M. Hidegkuti**. [Quadratic Inequalities](https://teaching.martahidegkuti.com/shared/lnotes/4_collegealgebra/inequalities/inequality2.pdf)
