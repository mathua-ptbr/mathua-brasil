# Valor absoluto

![Valor absoluto como distância até zero](svg/number-line-absolute-value.svg)

## Definição

O valor absoluto de um número representa sua distância até zero na reta numérica, sem considerar seu sinal. Ele nos diz quão longe um número está de zero, seja ele positivo ou negativo, e é sempre uma quantidade não negativa. O valor absoluto é escrito usando barras verticais assim, \(|x|\), e é definido da seguinte forma:

\[
|x| =
\begin{cases}
+x & \text{se } x \geq 0 \\\\[0.5em]
-x & \text{se } x < 0
\end{cases}
 \quad
\forall \\; x \in \mathbb{R}
\]

Por exemplo, \(|5| = 5\), e \(|-6| = -(-6) = 6\). Isso significa que a expressão \(f(x) := |x|\), com \(x \in \mathbb{R}\), define uma função \(f: \mathbb{R} \rightarrow \mathbb{R}\), cuja imagem é \(f(\mathbb{R}) = [0, +\infty)\).


A função valor absoluto associa a cada número real sua distância até zero na reta real. Isso significa que números negativos são levados aos seus correspondentes positivos, enquanto números positivos permanecem inalterados, já que a distância é sempre não negativa.

De modo mais geral, a expressão com valor absoluto \(|x - a|\) pode ser interpretada como a distância entre o ponto \(x\) e o ponto \(a\) na reta numérica. Temos:

\[|x-a| = |a-x| \]

Por exemplo, a distância entre \(x = 3\) e \(a = 7\) é \(|3 - 7| = |-4| = 4\), que é igual a \(|7 - 3| = |4| = 4\), confirmando que a distância é simétrica.


O valor absoluto de um número \( |x| \) também pode ser representado usando a função sinal \( \operatorname{sgn}(x) \), como:

\[
|x| = x \cdot \operatorname{sgn}(x)
\]

Com efeito, a função sinal é definida como:

\[
\operatorname{sgn}(x) =
\begin{cases}
-1 & \text{se } x < 0 \\\\[0.5em]
0 & \text{se } x = 0 \\\\[0.5em]
1 & \text{se } x > 0
\end{cases}
\]

Multiplicar \( x \) por \( \operatorname{sgn}(x) \) garante que o resultado seja sempre não negativo, como exige a definição de valor absoluto. Especificamente:

- Se \( x > 0 \), então \( \operatorname{sgn}(x) = 1 \) e \( x \cdot \operatorname{sgn}(x) = x \).
- Se \( x < 0 \), então \( \operatorname{sgn}(x) = -1 \) e \( x \cdot \operatorname{sgn}(x) = -x \).
- Se \( x = 0 \), então \( \operatorname{sgn}(x) = 0 \) e \( x \cdot \operatorname{sgn}(x) = 0 \).
## Propriedades

O valor absoluto de um número é igual ao valor absoluto de seu oposto. Isso decorre diretamente da definição: quer se parta de um valor positivo ou de um valor negativo, a distância até a origem é a mesma. Por exemplo, \(|3| = |-3| = 3\).
\[
|x| = |-x| \quad \\forall \\, x \in \mathbb{R}
\]
O valor absoluto de um produto é igual ao produto dos valores absolutos. Essa propriedade se estende naturalmente a qualquer número finito de fatores: \(|x_1 \cdot x_2 \cdots x_n| = |x_1| \cdot |x_2| \cdots |x_n|\). Como caso particular, tomando \(x = y\), obtemos \(|x^2| = |x|^2\), o que é consistente com o fato de que quadrados são sempre não negativos.
\[
|x \cdot y| = |x| \cdot |y| \quad \\forall \\, x, y \in \mathbb{R}
\]
Dois números reais têm valores absolutos iguais se e somente se são iguais ou opostos. Geometricamente, \(|x| = |y|\) significa que \(x\) e \(y\) estão à mesma distância da origem na reta real, o que ocorre precisamente quando \(x = y\) ou \(x = -y\).
\[
|x| = |y| \iff x = \pm y \quad \\forall \\, x, y \in \mathbb{R}
\]
A comparação de valores absolutos é equivalente à comparação dos quadrados. Isso vale porque tanto \(|x|\) quanto \(|y|\) são não negativos, e para números não negativos a função quadrática é estritamente crescente: \(a \leq b \iff a^2 \leq b^2\) sempre que \(a, b \geq 0\). A equivalência \(|x|^2 = x^2\) completa então o argumento.
\[
|x| \leq |y| \iff x^2 \leq y^2 \quad \\forall \\, x, y \in \mathbb{R}
\]
O valor absoluto de um quociente é igual ao quociente dos valores absolutos, desde que o denominador seja não nulo. Isso é consequência direta da propriedade multiplicativa: escrevendo \(x/y = x \cdot y^{-1}\) e aplicando \(|x \cdot y^{-1}| = |x| \cdot |y^{-1}| = |x|/|y|\).
\[
\left| \frac{x}{y} \right| = \frac{|x|}{|y|} \quad \\forall \\, x, y \in \mathbb{R},\\ y \ne 0
\]
A raiz quadrada principal de \(x^2\) é o valor absoluto de \(x\), e não o próprio \(x\). Como o símbolo de raiz quadrada denota a raiz não negativa, tem-se \(\sqrt{x^2} = x\) apenas quando \(x \geq 0\), e \(\sqrt{x^2} = -x\) quando \(x < 0\). Escrever \(\sqrt{x^2} = x\) sem ressalvas é um erro comum, válido somente para valores não negativos.
\[
\sqrt{x^2} = |x| \quad \\forall \\, x \in \mathbb{R}
\]

> As propriedades listadas aqui são a base para resolver equações com valor absoluto e inequações com valor absoluto.

## Desigualdade triangular

A desigualdade triangular representa uma propriedade fundamental do valor absoluto na reta real. Para quaisquer números \( a, b \in \mathbb{R}\), vale a seguinte desigualdade:

\[
|a + b| \le |a| + |b|
\]

A desigualdade afirma que a distância da soma \( a + b \) até zero não pode exceder a soma das distâncias individuais de \( a \) e \( b \). A igualdade vale quando ambos os números têm o mesmo sinal ou quando pelo menos um deles é zero. Quando seus sinais diferem e ambos são não nulos, ocorre cancelamento parcial, resultando em uma desigualdade estrita.


Para provar a desigualdade, consideramos todas as configurações possíveis de sinais de \( a \) e \( b \). Temos:

\[
\begin{align}
(1)\quad & a \ge 0 \quad b \ge 0 \\\\
(2)\quad & a \le 0 \quad b \le 0 \\\\
(3)\quad & a \ge 0 \quad b \le 0 \\\\
(4)\quad & a \le 0 \quad b \ge 0
\end{align}
\]

No caso \((1)\) temos \(a+b \geq 0\):
\[|a + b| = a + b = |a| + |b|\]

No caso \((2)\) temos \(a+b \leq 0\):
\[|a + b| = -(a + b) = (-a) + (-b) = |a| + |b|\]

No caso \((3)\), como \( a \ge 0 \) e \( b \le 0 \), temos \(|a| = a\) e \(|b| = -b\), e portanto \(|a| + |b| = a - b\). Devemos mostrar que \(|a + b| \le a - b
\)
+ Quando \( a + b \ge 0 \), temos \(|a + b| = a + b \le a - b\), já que \( b \le 0 \).
+ Quando \( a + b \le 0 \), obtemos \(|a + b| = -(a + b) = -a - b \le a - b\), o que é equivalente a \( -a \le a \), condição que vale porque \( a \ge 0 \).

No caso \((4)\), em que \( a \le 0 \) e \( b \ge 0 \), o argumento é simétrico ao caso \((3)\) e leva à mesma conclusão.


Uma consequência da desigualdade triangular é a desigualdade triangular reversa. Para quaisquer \( a, b \in \mathbb{R} \):

\[
\bigl||a| - |b|\bigr| \le |a - b|
\]

Isso nos diz que a diferença entre as distâncias de \( a \) e \( b \) até zero não pode exceder a distância entre \( a \) e \( b \) eles mesmos. Para ver por quê, aplique a desigualdade triangular ao par \( a = (a - b) + b \):

\[
|a| = |(a - b) + b| \le |a - b| + |b|
\]

o que dá \( |a| - |b| \le |a - b| \). Por simetria, trocando \( a \) e \( b \), obtemos \( |b| - |a| \le |a - b| \). Como tanto \( |a| - |b| \) quanto seu oposto são limitados por \( |a - b| \), concluímos:

\[
\bigl||a| - |b|\bigr| \le |a - b|
\]

## O gráfico de \(y= |x|\)

O gráfico da função valor absoluto \( |x| \) é simétrico em relação ao eixo y. Essa simetria implica que a função é par, ou seja, satisfaz a identidade:

\[|{-x}| = |x| \quad \text{para todo } x \in \mathbb{R} \]

## Interpretando inequações com valor absoluto

Uma inequação que envolve um valor absoluto expressa uma condição sobre distância na reta numérica. A notação \(|A|\) representa a distância da quantidade \(A\) até zero, que é sempre não negativa. Considere primeiro a inequação:

\[
|A| < k
\]

Ela nos diz que a distância entre \(A\) e zero é menor que \(k\). Como mencionado anteriormente, geometricamente, todos os números que satisfazem essa inequação estão localizados dentro de um intervalo aberto centrado na origem, estendendo-se \(k\) unidades para a esquerda e \(k\) unidades para a direita. Algebricamente, essa condição pode ser reescrita como:

\[
-k < A < k
\]


Se, em vez disso, a inequação for:

\[
|A| > k
\]

o significado muda completamente. Nesse caso, a distância de \(A\) até zero excede \(k\), então os valores admissíveis de \(A\) são aqueles que estão fora do intervalo \((−k, k)\). Em termos algébricos, a inequação se torna:

\[
A < -k \quad \text{ou} \quad A > k
\]

> Transformações desse tipo são particularmente úteis ao resolver inequações que contêm valores absolutos. Ao reescrever a condição sem o símbolo de valor absoluto, o problema é convertido em uma ou mais inequações padrão que podem ser resolvidas usando técnicas algébricas familiares, como análise de intervalos ou quadros de sinais.

## Valor absoluto como norma

O valor absoluto não é apenas uma notação conveniente para remover sinais. Ele é, mais precisamente, uma norma em \(\mathbb{R}\), uma função que associa a cada número real um comprimento não negativo, da mesma forma que uma norma em um espaço vetorial mede o tamanho de um vetor. Uma norma em um espaço vetorial real \( V \) é uma função \( \|\cdot\| : V \to [0, +\infty) \) que satisfaz três condições para todos \( x, y \in V \) e todo \( \lambda \in \mathbb{R} \):

\[
\|x\| = 0 \iff x = 0
\]
\[
\|\lambda x\| = |\lambda| \cdot \|x\|
\]
\[
\|x + y\| \le \|x\| + \|y\|
\]

O valor absoluto \( |\cdot| \) satisfaz todas as três. A primeira condição vale por definição, já que \( |x| = 0 \) se e somente se \( x = 0 \). A segunda decorre diretamente da propriedade multiplicativa \( |x \cdot y| = |x| \cdot |y| \), aplicada com \( y = \lambda \). A terceira é precisamente a desigualdade triangular provada acima.

> Essa observação situa o valor absoluto dentro de uma estrutura matemática mais ampla e esclarece por que suas propriedades, em particular a desigualdade triangular, não são fatos isolados, mas sim instâncias específicas de princípios gerais que reaparecem ao longo da análise e da álgebra linear.
