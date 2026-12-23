> Conteúdo adaptado de [Algebrica](https://algebrica.org/trinomial-equations/), CC BY-NC 4.0

## O que são equações trinômias

Equações trinômias são um tipo específico de [equação polinomial](<../polynomial-equations/>) que consiste em três termos envolvendo constantes e [potências](<../powers>) de uma variável.

\[ax^{2n} + bx^{n} + c = 0 \]

Essa forma é especialmente útil porque permite estratégias de substituição, como definir \(x^n = y\) para transformar a equação em uma equação do 2º grau padrão.

  * \( a \), \( b \) e \( c \) são coeficientes numéricos.
  * \( x \) é a incógnita.


Vale observar que, se \( n = 1 \), a equação se torna uma [equação do 2º grau](<../quadratic-equations>), frequentemente escrita na forma:

\[ax^2 + bx + c = 0 \]

## Como resolver equações trinômias

Um conjunto geral de passos pode ser seguido para resolver uma equação trinômia da forma \( ax^{2n} + bx^n + c = 0 \). O primeiro passo é fazer uma substituição que transforma a equação em uma equação do 2º grau em \( y \), que é mais fácil de resolver. Por exemplo, fazemos:

\[x^n = y \]

e obtemos:

\[ay^2 + by + c = 0 \]

Podemos usar técnicas como [fatoração](<../factoring-quadratic-equations>), [completar o quadrado](<../completing-the-square>) ou a [fórmula de Bhaskara](<../quadratic-formula>) para resolver a equação do 2º grau resultante em \( y \). Depois de encontrar as soluções para \( y \), substituímos de volta usando a substituição original \( y = x^n \) para determinar os valores correspondentes de \( x \). Em resumo:

  * Faça \( y = x^n \), de modo que a equação se torne \( ay^2 + by + c = 0 \).

  * Resolva a equação do 2º grau em \( y \).

  * Para cada solução \( y_i \), resolva \( x^n = y_i \) para encontrar os valores correspondentes de \( x \).

  * Verifique todas as soluções na equação original para garantir que sejam válidas.


##### É importante verificar cada solução substituindo-a na equação original para garantir sua validade. O processo pode parecer complexo, mas na prática é simples e direto de implementar.

Ao resolver equações por substituição, soluções extras, chamadas de soluções estranhas, podem às vezes aparecer. Elas podem satisfazer a equação transformada, mas não a original. Ao substituir cada solução de volta na equação original, garantimos que ela realmente funciona e não viola nenhuma condição implícita.

## Exemplo

Resolva a equação \(3x^4-7x^2 + 2 = 0\).

Vamos substituir \(y = x^2\) para transformar a equação em uma equação do 2º grau:

\[3y^2-7y + 2 = 0\]


Podemos usar a [fórmula de Bhaskara](<../quadratic-formula>) para encontrar o valor de \(y\). Obtemos:

\begin{align*} y &= \frac{{-(-7) \pm \sqrt{{(-7)^2-4 \cdot 3 \cdot 2}}}}{{2 \cdot 3}} \\\\[0.6em] &= \frac{{7 \pm \sqrt{{49-24}}}}{6} \\\\[0.6em] &= \frac{{7 \pm \sqrt{25}}}{6} \\\\[0.6em] &= \frac{{7 \pm 5}}{6} \end{align*}

Assim, encontramos:

\[y_1 = \frac{12}{6} = 2\] \[y_2 = \frac{2}{6} = \frac{1}{3}\]


Uma vez encontradas as soluções para \(y\), elas podem ser substituídas de volta na equação original com \(x^2 = y\) para encontrar os valores correspondentes de \(x\).

Para \(y = 2\) temos: \[x^2 = 2 \quad \rightarrow \quad x = \pm \sqrt{2} \]

Para \(y = \frac{1}{3}\) temos \[x^2 = \frac{1}{3} \quad \rightarrow \quad \pm \sqrt{\frac{1}{3}} \]


É essencial verificar que as soluções estão corretas substituindo-as de volta na equação original para garantir a precisão. Para verificar se os valores dados são soluções da equação \(3x^4-7x^2 + 2 = 0\), devemos substituí-los na equação e verificar se ela é satisfeita.

Para \( x = \sqrt{2} \):

\[3(\sqrt{2})^4-7(\sqrt{2})^2 + 2 = 3 \cdot 2^2-7 \cdot 2 + 2 \] \[= 12 - 14 + 2 = 0 \]


Para \( x = -\sqrt{2} \): \[3(-\sqrt{2})^4-7(-\sqrt{2})^2 + 2 = 3 \cdot 2^2-7 \cdot 2 + 2 \] \[= 12 - 14 + 2 = 0 \]


Para \( x = \sqrt{\dfrac{1}{3}} \): \[3\left(\sqrt{\frac{1}{3}}\right)^4-7\left(\sqrt{\frac{1}{3}}\right)^2 + 2 = 3 \cdot \left(\frac{1}{3}\right)^2 - 7 \cdot \frac{1}{3} + 2 \] \[= \frac{3}{9}-\frac{7}{3} + 2 = 0 \]


Para \( x = -\sqrt{\dfrac{1}{3}} \): \[3\left(-\sqrt{\frac{1}{3}}\right)^4-7\left(-\sqrt{\frac{1}{3}}\right)^2 + 2 = 3 \cdot \left(\frac{1}{3}\right)^2-7 \cdot \frac{1}{3} + 2 \] \[= \frac{3}{9}- \frac{7}{3} + 2 = 0 \]

Todas as soluções satisfazem a equação original.

A solução da equação é: \[x = \pm \sqrt{2} \quad \text{e} \quad \pm \sqrt{\frac{1}{3}}\]
