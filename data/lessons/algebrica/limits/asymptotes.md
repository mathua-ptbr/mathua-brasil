> Conteúdo adaptado de [Algebrica](https://algebrica.org/asymptotes/), CC BY-NC 4.0

## Assíntotas horizontais

As assíntotas são um conceito fundamental na análise matemática. São [retas](<../lines>) às quais uma [função](<../functions>) se aproxima indefinidamente sem nunca alcançá-las, o que ajuda a caracterizar o comportamento da função, particularmente próximo ao infinito ou em pontos de descontinuidade. As assíntotas desempenham um papel fundamental na [análise de funções](<../analyzing-the-graphs-of-functions/>), pois sua definição depende intrinsecamente do conceito de [limites](<../limits/>).

###### Em termos gerais, uma assíntota descreve o comportamento limite de uma função por meio de uma reta.


Considere uma função real \( y = f(x) \) definida em um intervalo \( [a, +\infty[ \), \( ]-\infty, b] \), ou em \( \mathbb{R} \). A reta de equação \( y = L \) é definida como uma **assíntota horizontal** de \( f \) se:

\[\lim_{x \to +\infty} f(x) = L \quad \text{ou} \quad \lim_{x \to -\infty} f(x) = L \]

Em outras palavras, a função se aproxima da reta horizontal \( y = L \) à medida que \( x \) tende ao infinito positivo ou negativo. Consideremos, por exemplo, a função:

\[y = \frac{x + 1}{x} \]

![](/diagrams/algebrica/asymptotes-1.png)

Calculando o limite quando \( x \to \pm\infty \), obtemos:

\[\lim_{x \to \pm\infty} \frac{x + 1}{x} = \lim_{x \to \pm\infty} \left(1 + \frac{1}{x}\right) = 1 \]

Portanto, a função tem uma assíntota horizontal ao longo da reta \( y = 1 \). Como podemos ver no gráfico da função, ambos os ramos se aproximam cada vez mais da reta \( y = 1 \) à medida que \( x \) tende ao infinito positivo ou negativo. Esse comportamento confirma que \( y = 1 \) é uma assíntota horizontal.

## Assíntotas verticais

Seja \( y = f(x) \) uma função real definida em um intervalo \( [a, b] \setminus {x_0} \), onde \( x_0 \in [a, b] \). Dizemos que a reta de equação \( x = x_0 \) é uma **assíntota vertical** de \( f \) se:

\[\lim_{x \to x_0^-} f(x) = \pm\infty \quad \text{ou} \quad \lim_{x \to x_0^+} f(x) = \pm\infty \]

Em outras palavras, a função diverge à medida que \( x \) se aproxima de \( x_0 \) pela esquerda ou pela direita, tornando-se arbitrariamente grande em [valor absoluto](<../absolute-value>). Consideremos, por exemplo, a função:

\[y = \frac{1}{x - 1}\]

![](/diagrams/algebrica/asymptotes-2.png)

Observamos que a [função racional](<../rational-functions>) não está definida em \( x = 1 \), pois o denominador se anula. Para analisar o comportamento de \( f(x) \) próximo de \( x = 1 \), calculamos os limites laterais:

\[\lim_{x \to 1^-} \frac{1}{x - 1} = -\infty \quad \lim_{x \to 1^+} \frac{1}{x - 1} = +\infty \]

Isso significa que a função diverge para \( -\infty \) ao se aproximar de 1 pela esquerda, e para \( +\infty \) ao se aproximar pela direita. Portanto, a reta \( x = 1 \) é uma assíntota vertical da função.

###### As [funções racionais](<../rational-functions>) frequentemente têm assíntotas verticais em pontos onde o denominador se anula e a função não está definida. Esses pontos correspondem a descontinuidades não removíveis, que são típicas desse tipo de função.

## Assíntotas oblíquas

Seja \( y = f(x) \) uma função real definida na semirreta \( ] -\infty, a] \) ou \( [a, +\infty[ \). Dizemos que a reta de equação \( y = px + q \) é uma **assíntota oblíqua** de \( f \) se a seguinte condição for satisfeita:

\[\begin{align} \lim_{x \to -\infty} \left[f(x) - (px + q)\right] &= 0 \\\\[0.5em] \lim_{x \to +\infty} \left[f(x) - (px + q)\right] &= 0 \end{align} \]

Em outras palavras, a diferença entre a função e a reta \( y = px + q \) tende a zero à medida que \( x \) tende ao infinito ou ao infinito negativo. Isso significa que a função se comporta cada vez mais como a reta \( y = px + q \) para valores grandes de \( x \).


A equação da assíntota oblíqua \( y = px + q \) para uma função \( f(x) \) pode ser determinada calculando dois limites específicos. O coeficiente angular \( p \) da assíntota é obtido avaliando o seguinte limite:

\[p = \lim_{x \to \pm\infty} \frac{f(x)}{x} \]

Uma vez conhecido o coeficiente angular, encontramos o deslocamento vertical \( q \) calculando:

\[q = \lim_{x \to \pm\infty} \left[f(x) - px\right] \]

Se ambos os limites existem e são finitos, a reta \( y = px + q \) é a assíntota oblíqua da função.


Consideremos a função:

\[f(x) = \frac{x^2 + 1}{x} \]

![](/diagrams/algebrica/asymptotes-3-1.png)

Para determinar se essa função tem uma assíntota oblíqua quando \( x \to \pm\infty \), começamos analisando seu comportamento para valores grandes de \( x \). Iniciamos calculando o limite:

\[\frac{f(x)}{x} = \frac{x^2 + 1}{x^2} = 1 + \frac{1}{x^2} \]

À medida que \( x \to \pm\infty \), o termo \( \dfrac{1}{x^2} \) tende a zero, então:

\[\lim_{x \to \pm\infty} \frac{f(x)}{x} = 1 \]

Isso nos diz que o coeficiente angular da assíntota é \( p = 1 \). Em seguida, calculamos o limite da diferença entre a função e o termo linear \( px \), para encontrar o deslocamento vertical:

\[f(x) - x = \frac{x^2 + 1}{x} - x = \frac{x^2 + 1 - x^2}{x} = \frac{1}{x} \]

E novamente, como \( \frac{1}{x} \to 0 \) quando \( x \to \pm\infty \), obtemos:

\[\lim_{x \to \pm\infty} [f(x) - x] = 0 \]

Portanto, a função tem uma assíntota oblíqua de equação:

\[y = x \]

###### Neste exemplo, a assíntota oblíqua passa pela origem, resultando em \( q = 0 \), o que representa um caso degenerado. Em geral, o deslocamento vertical \( q \) não precisa ser zero.

## Exemplo 1

Considere a seguinte função como exemplo adicional, que estende a discussão além do caso degenerado apresentado anteriormente:

\[f(x) = \frac{2x^2 - x + 3}{2x} \]

Para determinar a assíntota oblíqua, primeiro calcule o coeficiente angular \( p \):

\[\begin{align} p &= \lim_{x \to \pm\infty} \frac{f(x)}{x} \\\\[6pt] &= \lim_{x \to \pm\infty} \frac{2x^2 - x + 3}{2x^2} \\\\[6pt] &= 1 \end{align} \]

Em seguida, calcule o deslocamento vertical \( q \):

\[\begin{align} q &= \lim_{x \to \pm\infty} \bigl(f(x) - x\bigr) \\\\[6pt] &= \lim_{x \to \pm\infty} \frac{2x^2 - x + 3 - 2x^2}{2x} \\\\[6pt] &= \lim_{x \to \pm\infty} \frac{-x + 3}{2x} \\\\[6pt] &= -\frac{1}{2} \end{align} \]

Portanto, a equação da assíntota oblíqua é dada por:

\[y = x - \frac{1}{2} \]

## Resumo

|   
---|---  
Horizontal| \[\lim_{x \to \pm\infty} f(x) = L \]  
Vertical| \[\lim_{x \to x_0^\pm} f(x) = \pm\infty \]  
Oblíqua| \[\lim_{x \to \pm\infty} [f(x) - (px+q)] = 0 \]  
  
## Propriedades fundamentais das assíntotas

As assíntotas assumem diferentes formas e seguem regras específicas que vale a pena ter em mente. Algumas dessas propriedades são imediatamente intuitivas, enquanto outras se tornam claras apenas após trabalhar com alguns exemplos. Os pontos a seguir resumem os fatos mais importantes sobre as assíntotas e como elas se relacionam com o comportamento de uma função.

  * Nem todas as funções possuem assíntotas.
  * Com relação às assíntotas horizontais, várias configurações são possíveis: uma função pode não ter nenhuma, pode se aproximar da mesma reta horizontal quando \( x \to +\infty \) e \( x \to -\infty \), ou pode se aproximar de duas retas horizontais diferentes nas duas direções.
  * Diferentes tipos de assíntotas também podem ocorrer simultaneamente. Uma função pode exibir ao mesmo tempo assíntotas horizontais, verticais e oblíquas, dependendo de seu comportamento próximo às descontinuidades e quando a variável tende ao infinito.
  * As assíntotas verticais geralmente ocorrem em pontos onde a função não está definida em decorrência de uma divisão por zero. Essas assíntotas correspondem a descontinuidades não removíveis.
  * As assíntotas horizontais caracterizam o comportamento no infinito de uma função à medida que ela se aproxima de um valor constante quando \( x \) se torna muito grande ou muito pequeno.
  * As assíntotas oblíquas ocorrem quando o grau do numerador excede o do denominador em exatamente uma unidade, fazendo com que a função se aproxime de uma reta inclinada à medida que \( x \) tende ao infinito.
