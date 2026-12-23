# Operações com Números Complexos


## Introdução

Um número complexo \( z \) é uma expressão da forma \( z = a + bi \), em que \( a \) e \( b \) são números reais e \( i \) é a unidade imaginária, caracterizada pela relação definidora \( i^2 = -1 \).

O número real \( a \) é chamado de parte real de \( z \) e é denotado por \( \operatorname{Re}(z) \). O número real \( b \) é chamado de parte imaginária e é denotado por \( \operatorname{Im}(z) \). O conjunto de todos os números complexos é definido da seguinte forma:

\[
\mathbb{C} := \\{\\, z = a + bi \mid a,\\, b \in \mathbb{R} \\,\\}
\]

Todo número real \( a \in \mathbb{R} \) pode ser identificado com o número complexo \( a + 0i \), de modo que \( \mathbb{R} \) se imerge naturalmente em \( \mathbb{C} \) como um subcorpo.


O conjunto \( \mathbb{C} \), munido da adição e da multiplicação definidas nas seções abaixo, forma um corpo. Antes de examinar cada operação individualmente, é útil recordar os axiomas de corpo que regem a aritmética dos números complexos.

+ Fechamento: para quaisquer \( z_1, z_2 \in \mathbb{C} \), a soma \( z_1 + z_2 \) e o produto \( z_1 \cdot z_2 \) pertencem ambos a \( \mathbb{C} \).

+ Comutatividade e associatividade: a adição e a multiplicação são comutativas e associativas, em estrita analogia com \( \mathbb{R} \).

+ Elementos neutros: o número \( 0 = 0 + 0i \) é o elemento neutro da adição, e \( 1 = 1 + 0i \) é o elemento neutro da multiplicação.

+ Inverso aditivo: para todo \( z = a + bi \), o inverso aditivo é \( -z = -a - bi \), e tem-se \( z + (-z) = 0 \).

+ Inverso multiplicativo: para todo \( z \neq 0 \), existe um único \( z^{-1} \in \mathbb{C} \) tal que \( z \cdot z^{-1} = 1 \). Sua forma explícita é deduzida na seção sobre divisão abaixo.

+ Distributividade: para todos \( z_1, z_2, z_3 \in \mathbb{C} \), vale a seguinte identidade:
\[
z_1 \cdot (z_2 + z_3) = z_1 \cdot z_2 + z_1 \cdot z_3
\]

Duas propriedades estruturais distinguem \( \mathbb{C} \) de \( \mathbb{R} \). Diferentemente de \( \mathbb{R} \), o corpo \( \mathbb{C} \) não é um corpo ordenado. Não existe uma ordem total em \( \mathbb{C} \) compatível com suas operações de corpo, e expressões como \( z_1 < z_2 \) são, portanto, indefinidas para números complexos em geral.

De modo ainda mais notável, \( \mathbb{C} \) é algebricamente fechado. Todo polinômio não constante com coeficientes em \( \mathbb{C} \) tem pelo menos uma raiz em \( \mathbb{C} \). Esse resultado, conhecido como teorema fundamental da álgebra, não tem análogo em \( \mathbb{R} \), onde polinômios como \( x^2 + 1 \) não admitem raízes reais.

## Soma e diferença de números complexos

A soma e a diferença de dois números complexos são definidas componente a componente, operando-se separadamente sobre as partes real e imaginária. Dados \( z_1 = a + bi \) e \( z_2 = c + di \), as definições são as seguintes.

\[
z_1 + z_2 = (a + c) + (b + d)i
\]
\[
z_1 - z_2 = (a - c) + (b - d)i
\]


Sejam \( z_1 = 2 - 3i \) e \( z_2 = 3 + 5i \). Para calcular \( z_1 - z_2 \), subtraímos as partes reais e as partes imaginárias separadamente. Subtrair \( z_2 \) é equivalente a somar o inverso aditivo \( -z_2 = -3 - 5i \), de modo que a operação se reduz a uma subtração componente a componente.

\[
\begin{align}
z_1 - z_2 &= (2 - 3i) - (3 + 5i) \\\\[6pt]
&= (2 - 3) + (-3 - 5)i \\\\[6pt]
&= -1 - 8i
\end{align}
\]

Sejam \( z_1 = -4 + 2i \) e \( z_2 = 6 - 7i \). Para calcular \( z_1 + z_2 \), somamos as partes reais e as partes imaginárias separadamente, pois a adição em \( \mathbb{C} \) atua componente a componente por definição.

\[
\begin{align}
z_1 + z_2 &= (-4 + 2i) + (6 - 7i) \\\\[6pt]
&= (-4 + 6) + (2 - 7)i \\\\[6pt]
&= 2 - 5i
\end{align}
\]

> A soma e a diferença de números complexos herdam da estrutura de corpo de \( \mathbb{C} \) todas as propriedades algébricas que valem em \( \mathbb{R} \): comutatividade, associatividade e distributividade em relação à multiplicação.

- ---

Do ponto de vista geométrico, os números complexos podem ser interpretados como vetores no plano complexo, em que o eixo horizontal representa a parte real e o eixo vertical representa a parte imaginária. Dados dois números complexos \( z_1 \) e \( z_2 \), representados como vetores a partir da origem, sua soma \( z_1 + z_2 \) corresponde à adição vetorial pela regra do paralelogramo.

+ O vetor correspondente a \( z_2 \) é transladado de modo que sua origem coincida com a extremidade do vetor correspondente a \( z_1 \).

+ O vetor traçado da origem até a nova extremidade representa o número complexo resultante \( z_1 + z_2 \).

As duas construções, em conjunto, fornecem uma interpretação geométrica completa da adição e da subtração no plano complexo.

A diferença \( z_1 - z_2 \) é obtida somando \( z_1 \) ao inverso aditivo \( -z_2 \), cujo vetor é a reflexão de \( z_2 \) em relação à origem. Geometricamente, \( z_1 - z_2 \) corresponde ao vetor que vai da extremidade de \( z_2 \) até a extremidade de \( z_1 \), quando ambos os vetores têm origem na origem do sistema.

## Produto de números complexos

O produto de dois números complexos é definido aplicando-se a propriedade distributiva e a relação fundamental \( i^2 = -1 \). Dados \( z_1 = a + bi \) e \( z_2 = c + di \), expandindo o produto obtém-se o seguinte.

\[
(a + bi)(c + di) = (ac - bd) + (ad + bc)i
\]

Essa fórmula não precisa ser memorizada como uma regra: ela é simplesmente o resultado de distribuir a multiplicação e substituir \( i^2 = -1 \), como mostram os exemplos abaixo.

Uma propriedade importante da multiplicação em \( \mathbb{C} \) é a multiplicatividade do módulo. Recordando que o módulo de \( z = a + bi \) é definido como \( |z| = \sqrt{a^2 + b^2} \), pode-se verificar que, para quaisquer \( z_1, z_2 \in \mathbb{C} \), vale a seguinte identidade.

\[
|z_1 \cdot z_2| = |z_1| \cdot |z_2|
\]

Isso significa que a multiplicação escala os módulos dos dois fatores. A mesma identidade se estende à divisão: para quaisquer \( z_1, z_2 \in \mathbb{C} \) com \( z_2 \neq 0 \), tem-se o seguinte.

\[
\left|\frac{z_1}{z_2}\right| = \frac{|z_1|}{|z_2|}
\]

O significado geométrico de ambas as identidades torna-se plenamente transparente na representação trigonométrica, em que a multiplicação soma os argumentos e a divisão os subtrai.

## Propriedades do conjugado de um número complexo

O conjugado de um número complexo satisfaz várias identidades algébricas que decorrem diretamente de sua definição. Sejam \( z, z_1, z_2 \in \mathbb{C} \). A aplicação de conjugação é uma involução, ou seja, aplicá-la duas vezes retorna o número original:

\[
\overline{\overline{z}} = z
\]

A conjugação é compatível com a adição, a subtração e a multiplicação no seguinte sentido:

\[
\overline{z_1 + z_2} = \overline{z_1} + \overline{z_2}
\]
\[
\overline{z_1 - z_2} = \overline{z_1} - \overline{z_2}
\]
\[
\overline{z_1 \cdot z_2} = \overline{z_1} \cdot \overline{z_2}
\]

Essas identidades mostram que a conjugação é um automorfismo de corpo de \( \mathbb{C}. \) Ela preserva a estrutura algébrica do corpo e fixa cada elemento de \( \mathbb{R}.\) Por fim, o produto de um número complexo por seu próprio conjugado resulta no quadrado do módulo, um número real não negativo.

\[
z \cdot \overline{z} = a^2 + b^2 = |z|^2
\]

Essa última identidade é o passo-chave no cálculo tanto do inverso quanto do quociente de números complexos: multiplicar o denominador por seu conjugado produz o número real \( |z|^2, \) que pode então ser dividido sem deixar qualquer parte imaginária.

> automorfismo de corpo é uma aplicação bijetora de um corpo nele mesmo que preserva a adição e a multiplicação. A conjugação satisfaz essa condição e, como fixa todo número real, é um automorfismo de \( \mathbb{C} \) sobre \( \mathbb{R} \).

## Divisão de números complexos

Para dividir dois números complexos, multiplicamos tanto o numerador quanto o denominador pelo conjugado do denominador. Isso elimina a parte imaginária do denominador e reduz o quociente à forma padrão. Dados \( z_1 = a + bi \) e \( z_2 = c + di \) com \( z_2 \neq 0 \), o conjugado do denominador é \( \overline{z_2} = c - di \), e o procedimento começa da seguinte forma.

\[
\frac{a + bi}{c + di} = \frac{(a + bi)(c - di)}{(c + di)(c - di)}
\]

Como \( (c + di)(c - di) = c^2 + d^2 \), que é um número real estritamente positivo sempre que \( z_2 \neq 0 \), o quociente se reduz à seguinte forma explícita.

\[
\frac{a + bi}{c + di} = \frac{ac + bd}{c^2 + d^2} + \frac{bc - ad}{c^2 + d^2}\\,i
\]

Assim como na multiplicação, essa forma fechada não precisa ser memorizada: é mais instrutivo multiplicar pelo conjugado diretamente em cada caso.

Sejam \( z_1 = 5 + 3i \) e \( z_2 = 2 - i \). Para calcular o quociente \( z_1 / z_2 \), multiplicamos tanto o numerador quanto o denominador pelo conjugado do denominador, que é \( \overline{z_2} = 2 + i \). Como estamos multiplicando por \( \overline{z_2} / \overline{z_2} = 1 \), o valor da expressão não se altera, enquanto o denominador se torna um número real positivo.

\[
\begin{align}
\frac{5 + 3i}{2 - i} &= \frac{(5 + 3i)(2 + i)}{(2 - i)(2 + i)} \\\\[6pt]
&= \frac{10 + 5i + 6i + 3i^2}{4 + 1} \\\\[6pt]
&= \frac{10 + 11i + 3(-1)}{5} \\\\[6pt]
&= \frac{7 + 11i}{5} \\\\[6pt]
&= \frac{7}{5} + \frac{11}{5}\\,i
\end{align}
\]

## Inverso de um número complexo

O inverso de um número complexo não nulo \( z = a + bi \) é o inverso multiplicativo \( z^{-1} \), definido pela condição \( z \cdot z^{-1} = 1 \). É um caso particular da divisão com numerador igual a 1 e é calculado pela mesma técnica: multiplicando numerador e denominador pelo conjugado \( \overline{z} = a - bi \). A fórmula geral é a seguinte.

\[
z^{-1} = \frac{1}{a + bi} = \frac{a - bi}{a^2 + b^2} = \frac{a}{a^2 + b^2} - \frac{b}{a^2 + b^2}\\,i
\]

Seja \( z = 3 - 2i \). Para calcular \( z^{-1} \), multiplicamos numerador e denominador pelo conjugado \( \overline{z} = 3 + 2i \). O denominador se torna \( |z|^2 = 3^2 + 2^2 = 13 \), um número real positivo, de modo que a expressão se reduz a um número complexo na forma padrão.

\[
\begin{align}
\frac{1}{3 - 2i} &= \frac{3 + 2i}{(3 - 2i)(3 + 2i)} \\\\[6pt]
&= \frac{3 + 2i}{9 + 4} \\\\[6pt]
&= \frac{3 + 2i}{13} \\\\[6pt]
&= \frac{3}{13} + \frac{2}{13}\\,i
\end{align}
\]

## Multiplicação e divisão na forma trigonométrica

As operações de multiplicação e divisão adquirem uma interpretação geométrica particularmente transparente quando os números complexos são expressos na forma trigonométrica ou exponencial. Considere os seguintes números complexos:

\[ z_1 = r_1(\cos\theta_1 + i\sin\theta_1) \]
\[ z_2 = r_2(\cos\theta_2 + i\sin\theta_2) \]

Seu produto e seu quociente assumem a seguinte forma:

\[
z_1 \cdot z_2 = r_1 r_2 \bigl(\cos(\theta_1 + \theta_2) + i\sin(\theta_1 + \theta_2)\bigr)
\]
\[
\frac{z_1}{z_2} = \frac{r_1}{r_2} \bigl(\cos(\theta_1 - \theta_2) + i\sin(\theta_1 - \theta_2)\bigr)
\]

A multiplicação, portanto, escala os módulos e soma os argumentos, enquanto a divisão divide os módulos e subtrai os argumentos. Essa estrutura geométrica fica inteiramente oculta na forma algébrica \( a + bi \), e se torna visível apenas nas representações trigonométrica e exponencial dos números complexos.
