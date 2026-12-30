> Conteúdo adaptado de [Algebrica](https://algebrica.org/fermat-theorem/), CC BY-NC 4.0

# Teorema de Fermat

## Introdução

O Teorema de Fermat afirma que qualquer [máximo ou mínimo](<../maximum-minimum-and-inflection-points/>) relativo de uma função diferenciável dentro de seu [domínio](<../determining-the-domain-of-a-function/>) deve ocorrer em um ponto estacionário, ou seja, um ponto onde a primeira [derivada](<../derivatives/>) é igual a zero e a reta tangente é horizontal (paralela ao eixo \(x\)).

O Teorema de Fermat estabelece uma condição necessária, mas não suficiente, para identificar extremos locais. Especificamente, se uma função tem um máximo ou mínimo local em um ponto e é diferenciável nesse ponto, então sua derivada nesse ponto deve ser zero. No entanto, a recíproca não é válida: uma derivada nula não implica necessariamente a presença de um extremo.

###### O Teorema de Fermat desempenha um papel fundamental na demonstração do [Teorema de Rolle](<../rolles-theorem/>).

## Enunciado

Dada uma [função](<../functions/>) \( y = f(x) \) definida em um intervalo fechado e limitado \([a, b]\), e diferenciável no intervalo aberto \((a, b)\), se a função atinge um máximo ou mínimo local em um ponto \( x_0 \in (a, b) \), então a derivada nesse ponto deve ser zero:

\[f'(x_0) = 0 \]

O gráfico a seguir ilustra o teorema. Em um ponto de máximo local \( \mu \) dentro do intervalo \( I \), a derivada da função é igual a zero.

![](/diagrams/algebrica/fermat-1.png)

###### Em certos casos, a derivada de uma função se anula em um ponto que não é nem máximo nem mínimo. Tais pontos são chamados de pontos estacionários sem extremo, incluindo [pontos de inflexão](<../maximum-minimum-and-inflection-points/>) estacionários, onde a derivada é zero, mas a função mantém sua direção.

## Demonstração

Para demonstrar o teorema, vamos supor que \( x_0 \) é um ponto de máximo local. Então, em uma vizinhança \( I \) em torno de \( x_0 \), a seguinte desigualdade deve valer:

\[f(x) \leq f(x_0) \quad \forall \, x \in I \] A partir disso, segue que o [quociente diferencial](<../difference-quotient>) satisfaz o seguinte:

Para \( h > 0 \): \[\frac{f(x_0 + h) - f(x_0)}{h} \leq 0 \]

Para \( h < 0 \): \[\frac{f(x_0 + h) - f(x_0)}{h} \geq 0 \]

A partir dessas desigualdades, e pela definição da derivada como o limite do quociente diferencial, segue que os respectivos limites satisfazem:

\[\lim_{h \to 0^+} \frac{f(x_0 + h) - f(x_0)}{h} \leq 0 \] \[\lim_{h \to 0^-} \frac{f(x_0 + h) - f(x_0)}{h} \geq 0 \]

Se a função é diferenciável em \( x_0\), então tanto o limite à esquerda quanto o limite à direita existem e são iguais à derivada. A única maneira de essas duas desigualdades serem verdadeiras simultaneamente é se:

\[f'(x_0) = 0 \]

##### O teorema está, assim, demonstrado, pois mostramos que se uma função diferenciável atinge um extremo local em um ponto interior, a derivada nesse ponto deve necessariamente ser zero.

O Teorema de Fermat afirma que se uma função atinge um máximo ou mínimo local em um ponto e é diferenciável nesse ponto, então sua derivada deve ser zero. No entanto, a recíproca não é válida: uma derivada nula em um ponto não implica necessariamente que o ponto seja um máximo ou mínimo local.

## Exemplo 1

Vamos explorar um exemplo que aplica o Teorema de Fermat. Suponha que estudemos a função real:

\[f(x) = x^{3} - 3x^{2} + 2 \]

definida para todo número real. Sendo um [polinômio](<../polynomials/>), a função é [contínua](<../continuous-functions/>) e [diferenciável](<../derivatives/>) em toda a reta real. Isso garante que, se ela atinge um máximo ou mínimo local em algum ponto interior de seu domínio, o Teorema de Fermat garante que a derivada nesse ponto deve ser igual a zero. Para explorar onde a função pode ter extremos, calculamos sua derivada:

\[f'(x) = 3x^{2} - 6x = 3x(x - 2) \]

A derivada se anula precisamente quando \(3x(x - 2) = 0\), o que ocorre em:

\[x = 0 \quad \text{e} \quad x = 2 \]

Esses dois valores são, portanto, os únicos candidatos a extremos interiores, pois o Teorema de Fermat afirma que qualquer função diferenciável que atinge um extremo local deve ter uma reta tangente horizontal nesse ponto.


Para determinar a natureza desses pontos, examinamos como a derivada se comporta em torno deles. Para \( x < 0 \), a derivada é positiva e a função é crescente. Entre 0 e 2, a derivada se torna negativa, então a função é decrescente. Para \( x > 2 \), a derivada volta a ser positiva, o que significa que a função é novamente crescente. Essa mudança de [monotonicidade](<../increasing-and-decreasing-functions/>) revela que:

  * para \( x = 0 \), a função passa de crescente para decrescente, indicando um máximo local;
  * para \( x = 2 \), a função passa de decrescente para crescente, indicando um mínimo local.


| | \[0\]| \[2\]  
---|---|---|---  
\( f'(x) \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\( f(x) \)| \( \boldsymbol{\nearrow} \)| \( \boldsymbol{\searrow} \)| \( \boldsymbol{\nearrow} \)  
  
Calcular o valor da função confirma essa classificação: \(f(0) = 2 \) é um máximo local, e \(f(2)= -2 \) é um mínimo local.

###### Este exemplo destaca o papel essencial do Teorema de Fermat: ele não garante que todo ponto com derivada nula seja um extremo, mas garante que todo extremo interior de uma função diferenciável deve ocorrer em tal ponto. Ele fornece, portanto, uma condição necessária que orienta e restringe a busca por máximos e mínimos.

## Nem todos os pontos estacionários são extremos

A função \( f(x) = x^3 \) fornece um exemplo claro que mostra que uma derivada nula não implica necessariamente a presença de um extremo local.

![](/diagrams/algebrica/fermat-2.png)

A derivada é:

\[f'(x) = 3x^2 \]

Em \( x = 0 \), temos \(f'(0) = 0\). Assim, \( x = 0 \) é um ponto estacionário. Embora a derivada em \( x = 0 \) seja zero, o ponto não é nem um máximo local nem um mínimo local. Em vez disso, x = 0 representa um ponto de inflexão estacionário, onde a derivada é igual a zero. No entanto, a função é crescente em ambos os lados desse ponto sem mudar de direção.

## Pontos estacionários e comportamento na fronteira

A presença de um ponto estacionário, ou seja, um ponto no qual a derivada se anula, não determina por si só se a função atinge um máximo ou mínimo local ali. A classificação de tais pontos exige uma análise mais refinada da função em uma vizinhança do ponto candidato, bem como uma compreensão da estrutura do domínio. Considere, por exemplo, a [função valor absoluto](https://algebrica.org/absolute-value-function/)

\[y = f(x) = |x| = \begin{cases} +x & \text{se } x \ge 0\\\\[4pt] -x & \text{se } x < 0 \end{cases} \]

que atinge um mínimo global em \(x = 0\), embora a derivada não exista nesse ponto.

![A função | x | tem um mínimo absoluto na origem, mas não é diferenciável ali, então o teorema de Fermat não se aplica.](/diagrams/algebrica/fermath-theorem-4.png)

Este exemplo ilustra que extremos podem ocorrer não apenas onde a derivada é zero, mas também onde a diferenciabilidade falha ou em pontos de fronteira do domínio. Ao lidar com intervalos fechados, uma função pode atingir seus extremos nas extremidades, independentemente do comportamento da derivada no interior.

Por outro lado, em intervalos abertos ou [domínios](<../determining-the-domain-of-a-function/>) ilimitados, os extremos podem estar ausentes mesmo que existam pontos estacionários. Uma compreensão completa de máximos e mínimos exige, portanto, o uso combinado da condição de Fermat, o estudo da diferenciabilidade e a análise cuidadosa do domínio no qual a função está definida.

## Referências selecionadas

  * **Harvard University O. Knill**. [The Mean Value Theorem and Rolle’s Theorem](https://people.math.harvard.edu/~knill/teaching/math1a_2014/handouts/26-rolle.pdf)

  * **UC Davis J. Hunter**. [Differentiable Functions](https://www.math.ucdavis.edu/~hunter/m125a/intro_analysis_ch4.pdf)

  * **MIT J. Starr**. [Critical Points and Extrema](https://ocw.mit.edu/courses/18-01-single-variable-calculus-fall-2005/e623940ed32c0dc3f942b64b9db07485_lecture_9.pdf)
