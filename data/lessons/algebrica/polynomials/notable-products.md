# Produtos notáveis


## Introdução

Os produtos notáveis são identidades que descrevem a expansão ou a fatoração de polinômios como binômios ou trinômios. Eles permitem reescrever tais expressões em uma forma mais simples, e é frequentemente isso que torna a fatoração de polinômios viável na prática ou que nos permite de fato resolver uma equação.

Considere, por exemplo, a identidade \((a+b)^2 = a^2 + 2ab + b^2\). Uma propriedade útil é que, lida da esquerda para a direita, ela nos dá a expansão do quadrado, enquanto lida da direita para a esquerda, nos dá sua fatoração.

A maioria das identidades reunidas aqui são casos particulares do binômio de Newton, que fornece a expansão de \((a+b)^n\) para um inteiro não negativo arbitrário \(n\). O quadrado e o cubo de um binômio são apenas os casos \(n=2\) e \(n=3\) dessa expansão geral. Outras identidades desta página, como a diferença de dois quadrados ou a fatoração de \(a^3 \pm b^3\), não podem ser obtidas a partir do binômio de Newton, embora o mecanismo subjacente seja essencialmente o mesmo.


## Quadrado de um binômio

O quadrado de um binômio é o que obtemos quando um binômio é multiplicado por si mesmo. Há dois casos, dependendo de os dois termos serem somados ou subtraídos:

\[
\begin{align}
(a+b)^2 &= a^2 + 2ab + b^2 \\\\[6pt]
(a-b)^2 &= a^2 - 2ab + b^2
\end{align}
\]

Desenvolvendo a expansão de \((a+b)^2\), obtemos três termos:

\[
\begin{align}
(a+b)^2 &= (a+b)(a+b) \\\\[6pt]
&= a^2 + ab + ab + b^2 \\\\[6pt]
&= a^2 + 2ab + b^2
\end{align}
\]

Dois deles são os quadrados de \(a\) e \(b\), e o terceiro é o dobro do produto entre eles. O caso \((a-b)^2\) é análogo, com a única diferença de que o termo central resulta negativo, já que multiplicar \(a\) por \(-b\) introduz um sinal de menos.


## Diferença de dois quadrados

Quando multiplicamos uma soma e uma diferença dos mesmos dois termos, o resultado é a diferença de seus quadrados:

\[
a^2 - b^2 = (a+b)(a-b)
\]

O produto do lado direito se expande da seguinte forma:

\[
\begin{align}
(a+b)(a-b) &= a(a-b) + b(a-b) \\\\[6pt]
&= a^2 - ab + ab - b^2 \\\\[6pt]
&= a^2 - b^2
\end{align}
\]

Os termos \(-ab\) e \(+ab\) se cancelam, de modo que o que resta é apenas \(a^2 - b^2\).


## Cubo de um binômio

Quando multiplicamos um binômio por si mesmo três vezes, o resultado é uma das duas identidades a seguir, dependendo do sinal entre os dois termos:

\[
\begin{align}
(a+b)^3 &= a^3 + 3a^2b + 3ab^2 + b^3 \\\\[6pt]
(a-b)^3 &= a^3 - 3a^2b + 3ab^2 - b^3
\end{align}
\]

Ambas são casos particulares do binômio de Newton com \(n=3\).


Intimamente relacionadas ao cubo de um binômio estão a soma e a diferença de dois cubos, que funcionam no sentido inverso: elas tomam uma expressão da forma \(a^3 \pm b^3\) e a reescrevem como um produto.

\[
\begin{align}
a^3 + b^3 &= (a+b)(a^2 - ab + b^2) \\\\[6pt]
a^3 - b^3 &= (a-b)(a^2 + ab + b^2)
\end{align}
\]

A primeira identidade pode ser verificada expandindo o lado direito:

\[
\begin{align}
(a+b)(a^2-ab+b^2) &= a^3 - a^2b + ab^2 + a^2b - ab^2 + b^3 \\\\[6pt]
&= a^3 + b^3
\end{align}
\]

O mesmo procedimento funciona para \(a^3 - b^3\):

\[
\begin{align}
(a-b)(a^2+ab+b^2) &= a^3 + a^2b + ab^2 - a^2b - ab^2 - b^3 \\\\[6pt]
&= a^3 - b^3
\end{align}
\]

Em ambos os casos os termos mistos se cancelam aos pares, e apenas os cubos \(a^3\) e \(\pm b^3\) sobrevivem.

> Na expansão de \((a+b+c)^3\), o coeficiente 6 no termo \(6abc\) surge do número de permutações dos três fatores distintos \(a\), \(b\), \(c\), ou seja, \(3!=6\). Este é um exemplo do teorema multinomial, que generaliza o binômio de Newton para somas com mais de dois termos.


## Produtos notáveis e o binômio de Newton

O quadrado e o cubo de um binômio vêm ambos de uma fórmula mais geral, o binômio de Newton, que expande \((a+b)^n\) para qualquer inteiro não negativo \(n\):

\[
(a+b)^n = \sum_{k=0}^{n} \binom{n}{k} a^{n-k} b^{k}
\]

Os coeficientes \(\binom{n}{k}\) são os coeficientes binomiais:

\[
\binom{n}{k} = \frac{n!}{k!(n-k)!}
\]

Se agora quisermos usar essa fórmula geral para recuperar o cubo de um binômio, basta fazer \(n=3\) e calcular os quatro coeficientes, que resultam ser \(\binom{3}{0}=\binom{3}{3}=1\) e \(\binom{3}{1}=\binom{3}{2}=3\). Substituindo esses números de volta na fórmula, a expansão resulta em:

\[
(a+b)^3 = a^3 + 3a^2b + 3ab^2 + b^3
\]


## Exemplo 1

Considere a seguinte equação:

\[x^3 - 27 = 0\]

Como \(27 = 3^3\), o lado esquerdo é uma diferença de dois cubos. Aplicando a identidade \(a^3 - b^3 = (a-b)(a^2+ab+b^2)\) com \(a = x\) e \(b = 3\), fatoramos:

\[(x - 3)(x^2 + 3x + 9) = 0\]

A equação é satisfeita quando qualquer um dos fatores é igual a zero:

\[
\begin{cases}
x - 3 = 0 \\\\[0.5em]
x^2 + 3x + 9 = 0
\end{cases}
\]

O primeiro caso fornece \(x = 3\) diretamente. Para o segundo caso, aplica-se a fórmula de Bhaskara:

\[
\begin{align}
x &= \frac{-3 \pm \sqrt{3^2 - 4(1)(9)}}{2(1)} \\\\
  &= \frac{-3 \pm \sqrt{9 - 36}}{2} \\\\
  &= \frac{-3 \pm \sqrt{-27}}{2}
\end{align}
\]

Como o discriminante \(\Delta = -27 < 0\), as duas soluções restantes são complexas. Substituindo \(\sqrt{-27} = 3i\sqrt{3}\), obtemos:

\[x = \frac{-3 + 3i\sqrt{3}}{2} \qquad x = \frac{-3 - 3i\sqrt{3}}{2}\]

Portanto, aplicando a expansão da diferença de dois cubos, conseguimos determinar facilmente as soluções da equação do terceiro grau, que são:

\[
x = 3, \quad x = \frac{-3 + 3i\sqrt{3}}{2}, \quad x = \frac{-3 - 3i\sqrt{3}}{2}
\]


## Soma e diferença de enésimas potências

As identidades vistas até agora cobrem apenas os casos \(n=2\) e \(n=3\). Para um \(n\) genérico, a paridade do expoente decide se \(a^n+b^n\) e \(a^n-b^n\) admitem uma fatoração.

A diferença \(a^n-b^n\) se fatora para qualquer inteiro positivo \(n\), sem restrições de paridade, como:

\[
a^n-b^n = (a-b)(a^{n-1}+a^{n-2}b+a^{n-3}b^2+\cdots+ab^{n-2}+b^{n-1})
\]

Para a soma \(a^n+b^n\) quando \(n\) é ímpar, existe uma fatoração análoga, com sinais alternados no segundo fator:

\[
a^n+b^n = (a+b)(a^{n-1}-a^{n-2}b+a^{n-3}b^2-\cdots-ab^{n-2}+b^{n-1})
\]

Quando \(n\) é par, por outro lado, não há tal fatoração disponível sobre \(\mathbb{R}\) em geral. As expressões \(a^2+b^2\) e \(a^4+b^4\), por exemplo, são irredutíveis sobre os reais, a menos que se introduza alguma estrutura adicional.

> A fatoração de \(a^n-b^n\) está intimamente relacionada à estrutura das raízes \(n\)-ésimas da unidade no plano complexo. As raízes de \(a^n-b^n=0\) são precisamente \(a/b=e^{2\pi i k/n}\) para \(k=0,1,\dots,n-1\).


O caso de \(n\) par admite uma exceção, conhecida como identidade de Sophie Germain, que tem algumas consequências ao mostrar que certos inteiros da forma \(n^4+4m^4\) admitem uma fatoração não trivial e, portanto, não são primos. A identidade é:

\[
a^4+4b^4 = (a^2+2b^2+2ab)(a^2+2b^2-2ab)
\]

À primeira vista, isso pode parecer uma contradição, já que acabamos de dizer que somas de potências pares não se fatoram em geral sobre \(\mathbb{R}\). Neste caso, o coeficiente 4 torna possível completar o quadrado e obter:

\[
a^4+4b^4 = (a^2+2b^2)^2-(2ab)^2
\]

Dessa forma, a expressão é uma diferença de dois quadrados, e a fatoração decorre da identidade padrão.

> As identidades para \(a^n \pm b^n\) estão relacionadas às identidades de Newton, que expressam as somas de potências \(p_k=a^k+b^k\) em termos dos polinômios simétricos elementares \(e_1=a+b\) e \(e_2=ab\).

-
## Exemplo 2

Vamos considerar a seguinte expressão:

\[a^4 + b^4\]

Como \(n = 4\) é par, \(a^4 + b^4\) não se fatora sobre \(\mathbb{R}\) usando a fórmula da soma de enésimas potências, que se aplica apenas para \(n\) ímpar.

No entanto, ela admite a seguinte fatoração:

\[a^4 + b^4 = (a^2 + \sqrt{2}\\,ab + b^2)(a^2 - \sqrt{2}\\,ab + b^2)\]

A fatoração pode ser verificada expandindo o lado direito:

\[
\begin{align}
(a^2 + \sqrt{2}\\,ab + b^2)(a^2 - \sqrt{2}\\,ab + b^2) &= (a^2 + b^2)^2 - (\sqrt{2}\\,ab)^2 \\\\
&= a^4 + 2a^2b^2 + b^4 - 2a^2b^2 \\\\
&= a^4 + b^4
\end{align}
\]


## Lista dos principais produtos notáveis

| | |
|---|---|
| \[(a + b)^2\] | \[a^2 + 2ab + b^2\] |
| \[(a - b)^2\] | \[a^2 - 2ab + b^2\] |
| \[a^2 - b^2\] | \[(a + b)(a - b)\] |
| \[(a + b)^3\] | \[a^3 + 3a^2b + 3ab^2 + b^3\] |
| \[(a - b)^3\] | \[a^3 - 3a^2b + 3ab^2 - b^3\] |
| \[a^3 + b^3\] | \[(a + b)(a^2 - ab + b^2)\] |
| \[a^3 - b^3\] | \[(a - b)(a^2 + ab + b^2)\] |
| \[a^n + b^n \quad (n \text{ ímpar})\] | \[(a + b)(a^{n-1} - a^{n-2}b + \cdots + b^{n-1})\] |
| \[a^n - b^n\] | \[(a - b)(a^{n-1} + a^{n-2}b + \cdots + b^{n-1})\] |
| \[a^{2n} - b^{2n}\] | \[(a^n - b^n)(a^n + b^n)\] |
| \[a^4 - b^4\] | \[(a - b)(a + b)(a^2 + b^2)\] |
| \[a^4 + b^4\] | \[(a^2 + \sqrt{2}\\,ab + b^2)(a^2 - \sqrt{2}\\,ab + b^2)\] |
| \[(a + b + c)^2\] | \[a^2 + b^2 + c^2 + 2(ab + ac + bc)\] |
| \[(a + b + c)^3\] | \[a^3 + b^3 + c^3 + 3(a^2b + a^2c + b^2a + b^2c + c^2a + c^2b) + 6abc\] |
