> Conteúdo adaptado de [Algebrica](https://algebrica.org/discontinuities-of-real-functions/), CC BY-NC 4.0

# Descontinuidades de Funções Reais

## Introdução

A continuidade é uma propriedade de uma [função](<../functions/>) na qual pequenas variações na entrada resultam em variações correspondentemente pequenas na saída, dentro da vizinhança de um dado ponto. Se essa estabilidade local não se verifica, a função é considerada descontínua. As descontinuidades são tipicamente classificadas em três tipos distintos:

  * Uma descontinuidade removível ocorre quando o limite existe e é finito, mas a função ou não está definida no ponto ou seu valor não é igual ao limite.
  * Uma descontinuidade de salto está presente quando tanto o limite à esquerda quanto o limite à direita existem e são finitos, mas esses limites não são iguais.
  * Uma descontinuidade infinita ocorre quando pelo menos um dos limites laterais é infinito, fazendo com que a função divirja próximo ao ponto em vez de se aproximar de um valor finito.


Uma descontinuidade em \(x_0\) pode ocorrer exatamente de uma das três maneiras mutuamente exclusivas descritas acima. Um ponto não pode exibir simultaneamente mais de um tipo de descontinuidade.

###### Cada um desses tipos será examinado em detalhes nas seções seguintes. Nesta discussão, \( f \) denota uma função real, e \( x_0 \) representa um ponto em seu [domínio](<../determining-the-domain-of-a-function/>) ou um ponto no qual a função pode não estar definida.

## Recordação de continuidade

Uma função \( f \) é [contínua](<../continuous-functions/>) em \( x_0 \) se o limite quando \( x \) tende a \( x_0 \) existe, é finito e coincide com o valor da função nesse ponto. Essa condição é expressa pelo seguinte [limite](<../limits/>):

\[\lim_{x \to x_0} f(x) = f(x_0) \]

[Polinômios](<../polynomials/>) constituem uma classe fundamental de funções elementares contínuas. Essas funções representam curvas suaves no plano e não exibem pontos de descontinuidade. Abaixo está o gráfico da função quadrática \( x^2 + 2x + 1 \), que representa uma [parábola](<../parabola/>):

![O gráfico de um polinômio de segundo grau é uma parábola contínua, sem saltos ou interrupções.](/diagrams/algebrica/discontinuity.png)

Uma descontinuidade em \( x_0 \) surge sempre que essa igualdade não se verifica, e a maneira específica pela qual a condição falha determina o tipo de descontinuidade.

###### Intuitivamente, uma função é contínua se seu gráfico pode ser desenhado no plano sem qualquer interrupção, quebra ou salto súbito.

## Descontinuidade removível

Uma descontinuidade removível surge quando uma função possui um limite finito bem definido em \( x_0 \), mas o valor da função nesse ponto ou não está definido ou não coincide com o limite. Formalmente, uma função \( f \) tem uma descontinuidade removível em \( x_0 \) se o seguinte limite existe e é finito:

\[\lim_{x \to x_0} f(x) = \ell \in \mathbb{R}\]

Além disso, pelo menos uma das seguintes condições é satisfeita:

  * \( f(x_0) \) não está definida.
  * \( f(x_0) \neq \ell \).


Nesses casos, a descontinuidade pode ser removida redefinindo a função em um único ponto da seguinte forma: \[g(x) = \begin{cases} \ell & \text{if } x = x_0 \\\\[6pt] f(x) & \text{if } x \ne x_0 \end{cases} \]

Com essa definição, a função \( g \) torna-se contínua em \( x_0 \). O termo "removível" refere-se ao fato de que a descontinuidade pode ser resolvida dessa maneira.

###### Descontinuidades removíveis tipicamente ocorrem em funções racionais contendo fatores canceláveis, resultando em um buraco no gráfico. Elas também podem estar presentes em funções definidas por partes ou em funções nas quais o valor em um único ponto foi modificado, desde que o limite nesse ponto exista e seja finito.

## Exemplo 1

Considere a função definida pela seguinte expressão [racional](<../rational-functions/>), que não está definida em \( x = 1 \):

\[f(x) = \frac{x^2 - 1}{x - 1} \]

[Fatorar](<../factoring-ac-method/>) o numerador demonstra que a expressão se simplifica para todos os valores de \( x \) exceto 1, pois \(x=1\) anularia o denominador e tornaria a função indefinida.

\[x^2 - 1 = (x - 1)(x + 1) \]

Para todo \( x \neq 1 \), a função é equivalente a uma função linear: \[f(x) = x + 1 \]

Embora a função não esteja definida em \( x = 1 \), o limite quando \( x \) tende a 1 existe e é finito:

\[\lim_{x \to 1} \frac{x^2 - 1}{x - 1} = 2 \]

Isso demonstra que \( x = 1 \) é uma descontinuidade removível, pois o gráfico corresponde à reta \( y = x + 1 \) com um único ponto faltante em \( (1,2) .\)

Redefinir a função nesse ponto atribuindo-lhe o valor do limite elimina a descontinuidade: \[g(x) = \begin{cases} 2 & \text{if } x = 1 \\\\[6pt] f(x) & \text{if } x \ne 1 \end{cases} \]

###### Com essa modificação, a função é contínua em \( x = 1 \).

## Descontinuidade de salto

Uma descontinuidade de salto surge quando tanto o limite à esquerda quanto o limite à direita em \( x_0 \) existem e são finitos, mas esses limites não são iguais. Formalmente, \( f \) tem uma descontinuidade de salto em \( x_0 \) se:

\[\begin{align} \lim_{x \to x_0^-} f(x) &= \ell_1 \in \mathbb{R} \\\\[6pt] \lim_{x \to x_0^+} f(x) &= \ell_2 \in \mathbb{R} \\\\[6pt] \ell_1 &\neq \ell_2 \end{align} \]

Nesse caso, o limite \( \lim_{x \to x_0} f(x) \) não existe. A função se aproxima de dois valores finitos distintos dependendo da direção de aproximação. Diferentemente de uma descontinuidade removível, esse tipo não pode ser resolvido redefinindo a função em um único ponto, pois a discrepância é inerente ao comportamento local.

## Exemplo 2

Para analisar a descontinuidade de salto, considere a seguinte função simples, que exibe uma descontinuidade no ponto \(x = 1.\)

\[f(x) = \begin{cases} 0 & \text{if } x < 1 \\\\[6pt] 2 & \text{if } x \ge 1 \end{cases} \]

![](/diagrams/algebrica/discontinuity-2.png)

Para valores de \(x\) se aproximando de 1 pela esquerda, a função permanece constante em 0. Portanto:

\[\lim_{x \to 1^-} f(x) = 0 \]

Para valores de \( x \) se aproximando de 1 pela direita, a função permanece constantemente igual a 2, e portanto o limite é: \[\lim_{x \to 1^+} f(x) = 2 \]

Ambos os limites laterais existem e são finitos, mas não são iguais. Como \( 0 \neq 2 \), segue que os dois limites laterais não coincidem e, consequentemente, o limite \(\lim_{x \to 1} f(x)\) não existe. O gráfico da função mostra um salto vertical em \(x = 1\), passando de 0 para 2.

Essa descontinuidade não pode ser removida redefinindo a função em \(x = 1\), pois a diferença entre os dois valores limites indica uma quebra no comportamento local da função.

## Descontinuidade infinita

Uma descontinuidade infinita ocorre quando uma função diverge à medida que \( x \) se aproxima de \( x_0 \), com pelo menos um dos limites laterais sendo infinito. Formalmente, uma função \( f \) exibe uma descontinuidade infinita em \( x_0 \) se pelo menos uma das seguintes condições é satisfeita:

\[\begin{align} \lim_{x \to x_0^-} f(x) &= \pm \infty \\\\[6pt] \lim_{x \to x_0^+} f(x) &= \pm \infty \end{align} \]

Nesses casos, a função não se aproxima de nenhum valor finito à medida que \( x \) se aproxima de \( x_0 \). O gráfico tipicamente exibe uma [assíntota](<../asymptotes/>) vertical. Essa descontinuidade reflete um crescimento ilimitado em vez de uma descontinuidade finita.

## Exemplo 3

Por exemplo, considere a seguinte função:

\[f(x) = \frac{1}{x - 2} \]

![](/diagrams/algebrica/discontinuity-3.png)

O comportamento dessa função próximo a \( x_0 = 2 \) é analisado da seguinte forma. Quando \( x \to 2^- \), o denominador \( x - 2 \) torna-se negativo e se aproxima de zero, fazendo com que a função decresça sem limite. Portanto temos:

\[\lim_{x \to 2^-} f(x) = -\infty \]

Quando \( x \to 2^+ \), o denominador é positivo e se aproxima de zero, o que faz com que a função cresça sem limite. O limite é:

\[\lim_{x \to 2^+} f(x) = +\infty \]

Pelo menos um dos limites laterais é infinito, e eles divergem com sinais opostos. Consequentemente, a função exibe uma descontinuidade infinita em \( x = 2 \). O gráfico exibe uma [assíntota vertical](<../asymptotes/>) na reta \( x = 2 \), e essa divergência indica crescimento ilimitado em vez de um salto finito ou uma descontinuidade removível.

## Descontinuidade, continuidade e diferenciabilidade

É instrutivo estabelecer uma ligação precisa entre as noções de descontinuidade e [diferenciabilidade](<../derivatives/>). Sabemos que se uma função f é diferenciável em um ponto \(x_0\), ela também deve ser [contínua](<../continuous-functions/>) nesse ponto. A existência da derivada garante que a função satisfaz a condição de continuidade:

\[f'(x_0) = \lim_{x \to x_0} \frac{f(x) - f(x_0)}{x - x_0} \] \[\lim_{x \to x_0} f(x) = f(x_0) \]

Portanto, se uma função exibe uma descontinuidade do tipo descrito acima em \( x_0 \), ou seja, o limite não existe ou não é igual ao valor da função, a derivada nesse ponto não existe.

No entanto, a recíproca não é verdadeira. Uma função pode ser contínua em \(x_0\) mas não ser diferenciável nesse ponto. Essa situação surge quando as derivadas laterais existem mas diferem, quando pelo menos uma é infinita, ou quando um dos limites diverge.

\[\lim_{x \to x_0^-} \frac{f(x) - f(x_0)}{x - x_0} \neq \lim_{x \to x_0^+} \frac{f(x) - f(x_0)}{x - x_0} \]

Um exemplo comum é a [função valor absoluto](<../absolute-value-function/>), que é contínua em \(x = 0\) mas não é diferenciável nesse ponto, resultando em um bico em seu gráfico. Em resumo, toda descontinuidade implica não diferenciabilidade, enquanto nem todo ponto de não diferenciabilidade está associado a uma descontinuidade.

## Um caso particular: descontinuidade essencial

Uma categoria adicional, conhecida como descontinuidade essencial, é às vezes reconhecida, mas não é universalmente adotada como uma classificação formal. Esse tipo surge quando o limite não existe e não pode ser descrito como infinito. Diferentemente de uma descontinuidade de salto, na qual ambos os limites laterais existem mas são desiguais, ou de uma descontinuidade infinita, na qual a função diverge em uma direção particular, uma descontinuidade essencial reflete um comportamento fundamentalmente irregular que não pode ser reduzido a formas mais simples.

Um exemplo clássico é a seguinte função, que exibe uma descontinuidade essencial em \(x = 0\):

\[f(x) = \sin\left(\frac{1}{x}\right) \]

À medida que \(x\) se aproxima de 0, o argumento \(1/x\) cresce sem limite, fazendo com que a função oscile entre \(-1\) e 1 com frequência crescente. Nenhum dos limites laterais existe, e nenhum valor pode ser atribuído a \(f(0)\) que restabeleceria qualquer forma de continuidade.

## Referências selecionadas

  * **Harvard University N. Masson**. [Discontinuities and Monotonic Functions](https://people.math.harvard.edu/~nate/teaching/UPenn/2009/spring/math_360/lectures/week_8/lecture_14/lecture_14.pdf)

  * **Harvard University O. Knill**. [Introduction to Functions and Calculus – Continuity](https://people.math.harvard.edu/~knill/teaching/math1a_2012/handouts/14-continuity.pdf)

  * **UC Berkeley A. Vizeff**. [Lecture 5: Continuity and Discontinuities](https://math.berkeley.edu/~avizeff/calculus-I-F22/lecture-5.pdf)
