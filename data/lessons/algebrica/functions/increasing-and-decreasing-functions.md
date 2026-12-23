> Conteúdo adaptado de [Algebrica](https://algebrica.org/increasing-and-decreasing-functions/), CC BY-NC 4.0

# Funções crescentes e decrescentes

## Introdução

Compreender o comportamento das [funções](<../functions>) é fundamental em matemática. Dependendo de como seus valores de saída variam em relação à entrada, as funções podem ser classificadas como:

  * crescentes
  * decrescentes
  * monótonas


##### Essas características estão intimamente ligadas à geometria de seus gráficos no plano cartesiano, revelando se uma função sobe, desce ou mantém uma tendência direcional consistente.


Seja \( y = f(x)\) uma função definida em um [domínio](<../determining-the-domain-of-a-function/>) \( X \subseteq \mathbb{R} \). Dizemos que \( f \) é **estritamente crescente** em um intervalo \(I \subseteq X \) se, para quaisquer dois valores \( x_1, x_2 \in I \) tais que \( x_1 < x_2 \), vale a seguinte condição: \[f(x_1) < f(x_2) \]

![](/diagrams/algebrica/increasing-decreasing-functions-1-3.png)

Isso significa que, à medida que a entrada \( x \) aumenta dentro do intervalo \( I \), a saída \( f(x) \) também aumenta estritamente, sem trechos constantes ou decrescentes.


Seja \( y = f(x) \) uma função definida em um domínio \( X \subseteq \mathbb{R} \). Dizemos que \( f \) é **estritamente decrescente** em um intervalo \( I \subseteq X \) se, para quaisquer dois valores \( x_1, x_2 \in I \) tais que \( x_1 < x_2 \), vale a seguinte condição:

\[f(x_1) > f(x_2) \]

![](/diagrams/algebrica/increasing-decreasing-functions-2-1.png)

Isso significa que, à medida que a entrada \( x \) aumenta dentro do intervalo \( I \), a saída \( f(x) \) decresce estritamente, sem trechos constantes ou crescentes.


Uma função com domínio \( X \subseteq \mathbb{R} \) é dita **estritamente monótona** em um intervalo \( I \subseteq X \) se for estritamente crescente ou estritamente decrescente em todo o intervalo \( I \), sem mudança de direção ou trechos constantes. Em outras palavras, a função mantém uma tendência consistente, seja de crescimento ou de decrescimento, ao longo de \( I \).

Resumindo: seja \( X \subseteq \mathbb{R} \), e sejam \( x_1, x_2 \in X \) com \( x_1 < x_2 \). Então a função \( f : X \to \mathbb{R} \) é dita:

  * Crescente: se \( f(x_1) \leq f(x_2) \).
  * Estritamente crescente: se \( f(x_1) < f(x_2) \).
  * Decrescente: se \( f(x_1) \geq f(x_2) \).
  * Estritamente decrescente: se \( f(x_1) > f(x_2) \).
  * (Estritamente) monótona: se a função for (estritamente) crescente ou (estritamente) decrescente.


## Derivadas e comportamento monótono

Sabemos que as [derivadas](<../derivatives>) são usadas para descrever a forma e o gráfico das funções. Em particular, a primeira derivada de uma função, \( f'(x) \), pode indicar os intervalos em que a função original \( f(x) \) é crescente e onde é decrescente.

Em geral, dada uma função \( y = f(x) \) [contínua](<../continuous-functions/>) em um intervalo \( I \) e diferenciável nos pontos interiores de \( I \):

  * Se \( f'(x) > 0 \) para todo \( x \) no interior de \( I \), então \( f(x) \) é crescente em \( I \).
  * Se \( f'(x) < 0 \) para todo \( x \) no interior de \( I \), então \( f(x) \) é decrescente em \( I \).
  * Se \( f'(x) = 0 \) para todo \( x \) no interior de \( I \), então \( f(x) \) é constante em \( I \).


Para demonstrar essas propriedades, usamos o [Teorema de Lagrange](<../lagrange-theorem>). Imaginemos ter dois pontos \( a \) e \( b \) \(\in I \) com \( a < b \). A seguir, consideremos um ponto \( c \) pertencente ao intervalo \( ]a, b[ \).

![](/diagrams/algebrica/increasing-decreasing-function.png)

Pelo Teorema de Lagrange, temos:

\[f^{\prime}\left (c \right ) = \frac{f(b) - f(a)}{b - a} \]

Como temos \( b - a > 0 \) e \( f'\left (c \right) > 0 \), segue que \( f(b) - f(a) > 0 \), o que implica \( f(b) > f(a) \). Como \( a \) e \( b \) são pontos arbitrários em \( I \), a função é crescente em \( I \).

De modo semelhante, considerando o caso oposto, como temos \( b - a > 0 \) e \( f'\left( c \right) < 0 \), segue que \( f(b) - f(a) < 0 \), o que implica \( f(b) < f(a) \). Como \( a \) e \( b \) são pontos arbitrários em \( I \), a função é decrescente em \( I \).

## Exemplo 1

Consideremos a função: \[f(x) = \frac{x^4}{4} - \frac{x^2}{2}\]


Calculemos sua derivada: \[f'(x) = x(x^2 - 1)\]

Vamos encontrar os intervalos em que a derivada é maior que zero. Temos:

\[x > 0\] \[x^2 - 1 > 0 \implies x < -1 \text{ ou } x > 1\]

Multiplicando os sinais do primeiro e do segundo fatores, obtemos os intervalos em que a derivada é positiva.

| | \[-1 \]| \[0 \]| \[1 \]  
---|---|---|---|---  
\( x > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\( x^2 - 1 > 0 \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\[f'(x)\]| \( \boldsymbol{-}\)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \(\boldsymbol{+} \)  
  
Portanto, a derivada \( x(x^2 - 1) \) é positiva para:

\[x \in (-1,0) \cup (1,+\infty)\]

##### Para fins de completude, lembramos que a análise de sinais de uma função, como no exemplo dado, exige examinar os sinais de seus fatores individuais e determinar o sinal geral para cada intervalo calculando o produto desses sinais.


Graficamente, seu comportamento é o seguinte:

![](/diagrams/algebrica/increasing-decreasing-functions-2.png)

Portanto, a função é crescente no intervalo \((-1,0) \cup (1,+\infty)\) e decrescente no intervalo \((-\infty, -1) \cup (0,1)\).
