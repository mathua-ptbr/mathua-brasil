> Conteúdo adaptado de [Algebrica](https://algebrica.org/inverse-function/), CC BY-NC 4.0

## O que é uma função inversa

Na introdução às [funções](<../functions>), vimos que uma função \( f: X \to Y \) é chamada de bijetora se for ao mesmo tempo injetora e sobrejetora, isto é, para todo \( y \in Y \), existe um único \( x \in X \) tal que \( f(x) = y \).

  * \( X \) é o domínio.
  * \( Y \) é o contradomínio.
  * Uma função é chamada de injetora se, para todos \( x_1, x_2 \in X \), com \( x_1 \ne x_2 \), temos \( f(x_1) \ne f(x_2) \). Em outras palavras, para todo \( y \in Y \), existe no máximo um \( x \in X \) tal que \( f(x) = y \).
  * Uma função é chamada de sobrejetora se, para todo \( y \in Y \), existe pelo menos um \( x \in X \) tal que \( f(x) = y \).


Uma função \( f : X \to Y \) é bijetora se, e somente se, existe uma função \( g : Y \to X \) tal que:

  * \( (g \circ f)(x) = g(f(x)) = x \) para todo \( x \in X \)
  * \( (f \circ g)(y) = f(g(y)) = y \) para todo \( y \in Y \)


Nesse caso, a função \( g \) é única e é chamada de **função inversa** de \( f \), denotada por: \[f^{-1} = g \]

##### \( (g \circ f)(x) = g(f(x)) \) é chamada de função composta, o que significa aplicar \( f \) a \( x \) primeiro e, em seguida, aplicar \( g \) ao resultado.

## Tornando uma função invertível restringindo seu domínio

Considere a função \( f(x) = x^2 \), definida em \( \mathbb{R} \). Trata-se de uma função quadrática, representada por uma [parábola](<../parabola>) com vértice na origem do plano cartesiano. Em seu [domínio](<../determining-the-domain-of-a-function/>) completo \( \mathbb{R} \), a função não é invertível, pois não é injetora: entradas distintas podem produzir a mesma saída, por exemplo \( f(-2) = f(2) \).

No entanto, se restringirmos o domínio a \( [0, +\infty) \), a função torna-se bijetora e, portanto, invertível. Nesse caso, a função inversa é:

\[f(x) = x^2 \rightarrow f^{-1}(x) = \sqrt{x} \quad \text{para} \; x \geq 0 \]

![](/diagrams/algebrica/inverse-function-1.png)

O gráfico de uma função e o de sua inversa são simétricos em relação à reta \(y = x\), que é a diagonal que bissecta o primeiro e o terceiro quadrantes do plano cartesiano.

Se uma função \( f \) é [composta](<../composite-functions/>) com sua inversa \( f^{-1} \), o resultado é a **função identidade**, que associa cada elemento de um conjunto a si mesmo:

\[f(f^{-1}(x)) = f^{-1}(f(x)) = x \]

## Como encontrar a inversa de uma função geral

  * Verifique se a função é bijetora ou determine uma restrição de seu domínio que a torne bijetora.

  * Substitua \( f(x) \) por \( y \), de modo que você trabalhe com a equação \( y = f(x) \).

  * Troque as variáveis \( x \) e \( y \): escreva \( x = f(y) \). Isso reflete a ideia de inverter entrada e saída.

  * Resolva a equação para \( y \), isolando-o explicitamente.

  * Reescreva o resultado como \( f^{-1}(x) = \ldots \), usando \( x \) como variável de entrada da inversa.


## Exemplo

Queremos encontrar a inversa da função \( f(x) = \dfrac{2x - 1}{x + 3} \).

##### A função \( f \) é bijetora em seu domínio \( \mathbb{R} \setminus {-3} \), pois é estritamente crescente: sua derivada é sempre positiva. Isso garante que \( f \) é injetora e, como a imagem de \( f \) cobre todos os números reais exceto um único ponto, ela também é sobrejetora em seu contradomínio.


Escreva a função como uma equação: \[y = \dfrac{2x - 1}{x + 3} \]

Troque \( x \) e \( y \)  
\[x = \dfrac{2y - 1}{y + 3} \]


Resolva para \( y \). Multiplique ambos os lados por \( y + 3 \):  
\[x(y + 3) = 2y - 1 \]

Aplique a propriedade distributiva no lado esquerdo:  
\[xy + 3x = 2y - 1 \]


Passe todos os termos para um lado e coloque \( y \) em evidência no lado esquerdo:  
\[\begin{align} &xy - 2y = -1 - 3x\\\\[0.5em] &y(x - 2) = -1 - 3x \end{align} \]

Resolva para \( y \):  
\[y = \dfrac{-1 - 3x}{x - 2} \]

A função inversa é: \[f^{-1}(x) = \dfrac{-1 - 3x}{x - 2} \]

## Teorema da função inversa

Um resultado útil da análise básica é a versão unidimensional do teorema da função inversa. A ideia é bastante intuitiva: se uma função se comporta de maneira regular em um intervalo, então ela pode ser invertida sem dificuldade. Mais precisamente, suponha que uma função \(f\) seja contínua e diferenciável em um intervalo \(I\), e que sua [derivada](<../derivatives>) nunca se anule:

\[f'(x) \neq 0 \quad \forall \, x \in I \]

Sob essas condições, a função é estritamente monótona em \(I\), o que garante que ela é invertível nesse intervalo. Como consequência, existe uma função inversa \(f^{-1}\) em \(f(I)\). Essa inversa não é apenas contínua, mas também diferenciável, e sua derivada é dada pela relação:

\[\bigl(f^{-1}\bigr)'(y) = \frac{1}{f'\\!\bigl(f^{-1}(y)\bigr)} \]

Esse resultado mostra como uma condição local (a derivada nunca se anular) garante uma propriedade global, como a invertibilidade.
