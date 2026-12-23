> Conteúdo adaptado de [Algebrica](https://algebrica.org/quadratic-equations-with-complex-solutions/), CC BY-NC 4.0

## Soluções reais e complexas

A natureza das soluções de uma [equação do 2º grau](<../quadratic-equations/>) é determinada inteiramente pelo sinal do discriminante \(\Delta = b^2 - 4ac\), que aparece sob o radical na [fórmula de Bhaskara](<../quadratic-formula/>):

\[x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}\]

Quando \(\Delta > 0\), a equação tem duas soluções reais distintas. Quando \(\Delta = 0\), as duas soluções coincidem e a equação tem uma única raiz real, contada com multiplicidade dois. Quando \(\Delta < 0\), está envolvida a raiz quadrada de um número negativo, e a equação não tem soluções reais. Ela admite, no entanto, exatamente duas soluções no corpo dos [números complexos](<../complex-numbers-introduction/>), e estas sempre aparecem como um par conjugado.


Pelo [Teorema Fundamental da Álgebra](<../roots-of-a-polynomial/>), uma equação [polinomial](<../polynomials/>) de grau \(n\) tem exatamente \(n\) raízes em \(\mathbb{C}\), contadas com multiplicidade. Aplicado ao caso quadrático, isso garante que toda equação da forma \(ax^2 + bx + c = 0\) tem exatamente duas raízes em \(\mathbb{C}\), independentemente do sinal do discriminante.


Lembre-se de que, dado um número complexo \(z = a + bi\), seu [conjugado](<../complex-numbers-introduction/>) é definido como a seguir.

\[\overline{z} = a - bi\]

O número \(\overline{z}\) é representado no plano de Gauss pelo ponto simétrico a \(z\) em relação ao eixo \(x\).

![](/diagrams/algebrica/quad-eq-complex-roots.png)

##### Essa interpretação geométrica destaca como as raízes conjugadas surgem naturalmente ao resolver equações do 2º grau com discriminante negativo, proporcionando uma ligação visual entre as expressões algébricas e sua representação no plano complexo.

Toda equação do 2º grau pode ser resolvida, independentemente de seu discriminante ser positivo, zero ou negativo. Quando o discriminante é negativo, a equação simplesmente não tem raízes reais. No entanto, ela ainda possui duas soluções legítimas dentro do sistema dos [números complexos](<../complex-numbers-introduction/>). Essas soluções sempre surgem como um par de conjugados complexos, refletindo a estrutura fundamental das equações do 2º grau no plano complexo.

## Raízes conjugadas complexas

Se os coeficientes \(a\), \(b\) e \(c\) são [reais](<../properties-of-real-numbers/>), as raízes complexas da equação do 2º grau \(ax^2 + bx + c = 0\) sempre ocorrem em pares conjugados. Especificamente, se \(z \in \mathbb{C}\) é uma solução, então \(\overline{z}\) também é uma solução. Esse resultado decorre diretamente das propriedades da conjugação complexa em relação às operações aritméticas.

Suponha que \(az^2 + bz + c = 0\). Tomando o conjugado de ambos os lados, obtém-se o seguinte:

\[\overline{az^2 + bz + c} = \overline{0}\]

Como a conjugação se distribui sobre somas e produtos, e como todo número real coincide com seu próprio conjugado, segue que \(\overline{a} = a\), \(\overline{b} = b\) e \(\overline{c} = c\). O lado esquerdo, portanto, reduz-se ao seguinte.

\[a\overline{z}^2 + b\overline{z} + c = 0\]

Esta é a equação original calculada em \(\overline{z}\), que é, portanto, uma raiz da mesma equação.

## Exemplo 1

Resolva a equação do 2º grau:

\[x^2 + 4x + 5 = 0\]

A equação já está na forma geral \(ax^2 + bx + c = 0\), com coeficientes \(a = 1\), \(b = 4\) e \(c = 5\). Substituindo na [fórmula de Bhaskara](<../quadratic-formula/>), obtém-se o seguinte.

\[x_{1,2} = \frac{-4 \pm \sqrt{4^2 - 4 \cdot 1 \cdot 5}}{2 \cdot 1}\]

O discriminante é negativo:

\[\Delta = 16 - 20 = -4\]

Como \(\Delta < 0\), a equação não admite soluções reais. Prosseguindo com a fórmula de Bhaskara e escrevendo \(\sqrt{-4} = 2i\):

\[x_{1,2} = \frac{-4 \pm 2i}{2}\]

Simplificando, as duas soluções conjugadas complexas são as seguintes.

\[x_1 = -2 + i \qquad x_2 = -2 - i\]

## Exemplo 2

O exemplo a seguir ilustra o caso em que o discriminante é negativo e os coeficientes não são todos inteiros, exigindo uma etapa adicional de simplificação antes que as soluções possam ser expressas na forma complexa padrão.

\[3x^2 - 2x + 4 = 0\]

A equação está na forma geral com coeficientes \(a = 3\), \(b = -2\) e \(c = 4\). Substituindo na [fórmula de Bhaskara](<../quadratic-formula/>), obtém-se o seguinte.

\[x_{1,2} = \frac{2 \pm \sqrt{(-2)^2 - 4 \cdot 3 \cdot 4}}{2 \cdot 3}\]

Calculando o discriminante:

\[\Delta = 4 - 48 = -44\]

Como \(\Delta < 0\), a equação não admite soluções reais. Escrevendo \(\sqrt{-44} = 2\sqrt{11}\, i\):

\[x_{1,2} = \frac{2 \pm 2\sqrt{11}\, i}{6} = \frac{1 \pm \sqrt{11}\, i}{3}\]

A solução é:

\[x_1 = \frac{1 + \sqrt{11}\, i}{3} \qquad x_2 = \frac{1 - \sqrt{11}\, i}{3}\]
