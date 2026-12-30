> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 4.6 Limites no infinito e assíntotas

### Objetivos de aprendizagem

- 4.6.1 Calcular o limite de uma função quando $x$ aumenta ou diminui sem limite.
- 4.6.2 Reconhecer uma assíntota horizontal no gráfico de uma função.
- 4.6.3 Estimar o comportamento no infinito de uma função quando $x$ aumenta ou diminui sem limite.
- 4.6.4 Reconhecer uma assíntota oblíqua no gráfico de uma função.
- 4.6.5 Analisar uma função e suas derivadas para traçar seu gráfico.

Mostramos como usar a primeira e a segunda derivadas de uma função para descrever a forma de um gráfico. Para traçar o gráfico de uma função $f$ definida em um domínio ilimitado, também precisamos conhecer o comportamento de $f$ quando $x\rightarrow\text{\pm}\infty.$ Nesta seção, definimos limites no infinito e mostramos como esses limites afetam o gráfico de uma função. Ao final desta seção, apresentamos uma estratégia para traçar o gráfico de uma função arbitrária $f.$

### Limites no infinito

Começamos examinando o que significa uma função ter um limite finito no infinito. Em seguida, estudamos a ideia de uma função com limite infinito no infinito. Na Introdução a Funções e Gráficos, vimos assíntotas verticais; nesta seção, tratamos de assíntotas horizontais e oblíquas.

#### Limites no infinito e assíntotas horizontais

Lembre-se de que $\underset{x\rightarrow a}{\text{lim}}f(x) = L$ significa que $f(x)$ se aproxima arbitrariamente de $L$ desde que $x$ esteja suficientemente próximo de $a.$ Podemos estender essa ideia para limites no infinito. Por exemplo, considere a função $f(x) = 2 + \frac{1}{x}.$ Como pode ser visto graficamente na Figura 4.40 e numericamente na Tabela 4.2, à medida que os valores de $x$ aumentam, os valores de $f(x)$ se aproximam de 2. Dizemos que o limite quando $x$ tende a $\infty$ de $f(x)$ é 2 e escrevemos $\underset{x\rightarrow\infty}{\text{lim}}f(x) = 2.$ De modo semelhante, para $x < 0,$ à medida que os valores de $|x|$ aumentam, os valores de $f(x)$ se aproximam de 2. Dizemos que o limite quando $x$ tende a $\text{-}\infty$ de $f(x)$ é 2 e escrevemos $\underset{x\rightarrow - \infty}{\text{lim}}f(x) = 2.$

![A função se aproxima da assíntota y = 2 quando x tende a ±∞.](/diagrams/calculus/horizontal-asymptote.svg)

*Figura 4.40 A função se aproxima da assíntota $y = 2$ quando $x$ tende a $\text{\pm}\infty.$*

|                         |         |          |           |             |
|-------------------------|---------|----------|-----------|-------------|
| **$x$**               | 10  | 100  | 1.000 | 10.000  |
| **$2 + \frac{1}{x}$** | 2,1 | 2,01 | 2,001 | 2,0001  |
| **$x$**               | $-10$ | $-100$ | $-1000$ | $-10.000$ |
| **$2 + \frac{1}{x}$** | 1,9 | 1,99 | 1,999 | 1,9999  |

Tabela 4.2 Valores de uma função $f$ quando $x\rightarrow\text{\pm}\infty$

De modo mais geral, para qualquer função $f,$ dizemos que o limite quando $x\rightarrow\infty$ de $f(x)$ é $L$ se $f(x)$ se aproxima arbitrariamente de $L$ desde que $x$ seja suficientemente grande. Nesse caso, escrevemos $\underset{x\rightarrow\infty}{\text{lim}}f(x) = L.$ De modo semelhante, dizemos que o limite quando $x\rightarrow\text{-}\infty$ de $f(x)$ é $L$ se $f(x)$ se aproxima arbitrariamente de $L$ desde que $x < 0$ e $|x|$ seja suficientemente grande. Nesse caso, escrevemos $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x) = L.$ Agora vejamos a definição de uma função que tem limite no infinito.

### Definição

(Informal) Se os valores de $f(x)$ se aproximam arbitrariamente de $L$ à medida que $x$ se torna suficientemente grande, dizemos que a função $f$ tem um limite no infinito e escrevemos

$$
\underset{x\rightarrow\infty}{\text{lim}}f(x) = L.
$$

Se os valores de $f(x)$ se aproximam arbitrariamente de $L$ para $x < 0$ à medida que $|x|$ se torna suficientemente grande, dizemos que a função $f$ tem um limite no infinito negativo e escrevemos

$$
\underset{x\rightarrow{–\infty}}{\text{lim}}f(x) = L.
$$

Se os valores $f(x)$ se aproximam arbitrariamente de algum valor finito $L$ quando $x\rightarrow\infty$ ou $x\rightarrow\text{-}\infty,$ o gráfico de $f$ se aproxima da reta $y = L.$ Nesse caso, a reta $y = L$ é uma assíntota horizontal de $f$ (Figura 4.41). Por exemplo, para a função $f(x) = \frac{1}{x},$ como $\underset{x\rightarrow\infty}{\text{lim}}f(x) = 0,$ a reta $y = 0$ é uma assíntota horizontal de $f(x) = \frac{1}{x}.$

### Definição

Se $\underset{x\rightarrow\infty}{\text{lim}}f(x) = L$ ou $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x) = L,$ dizemos que a reta $y = L$ é uma assíntota horizontal de $f.$

![(a) Quando x → ∞, os valores de f se aproximam arbitrariamente de L. A reta y = L é uma assíntota horizontal de f. (b) Quando x → -∞, os valores de f se aproximam arbitrariamente de M. A reta y = M é uma assíntota horizontal de f.](/diagrams/calculus/4.41.png)

*Figura 4.41 (a) Quando $x\rightarrow\infty,$ os valores de $f$ se aproximam arbitrariamente de $L.$ A reta $y = L$ é uma assíntota horizontal de $f.$ (b) Quando $x\rightarrow\text{-}\infty,$ os valores de $f$ se aproximam arbitrariamente de $M.$ A reta $y = M$ é uma assíntota horizontal de $f.$*

Uma função não pode cruzar uma assíntota vertical porque o gráfico deve tender ao infinito (ou a $\text{-}\infty)$ a partir de pelo menos uma direção quando $x$ se aproxima da assíntota vertical. No entanto, uma função pode cruzar uma assíntota horizontal. De fato, uma função pode cruzar uma assíntota horizontal um número ilimitado de vezes. Por exemplo, a função ${f(x) = \frac{\left( {\text{cos} x} \right)}{x}} + 1$ mostrada na Figura 4.42 intersecta a assíntota horizontal $y = 1$ um número infinito de vezes, pois oscila em torno da assíntota com amplitude cada vez menor.

![O gráfico de f(x) = (cos x)/x + 1 cruza sua assíntota horizontal y = 1 um número infinito de vezes.](/diagrams/calculus/crossing-asymptote.svg)

*Figura 4.42 O gráfico de $f(x) = \left( {\text{cos} x} \right)\text{/}x + 1$ cruza sua assíntota horizontal $y = 1$ um número infinito de vezes.*

As leis algébricas dos limites e o teorema do confronto que apresentamos na Introdução aos Limites também se aplicam a limites no infinito. Ilustramos como usar essas leis para calcular vários limites no infinito.

### Exemplo 4.21

#### Cálculo de limites no infinito

Para cada uma das funções $f$ a seguir, calcule $\underset{x\rightarrow\infty}{\text{lim}}f(x)$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x).$ Determine a(s) assíntota(s) horizontal(is) de $f.$

1.  $f(x) = 5 - \frac{2}{x^{2}}$
2.  $f(x) = \frac{\text{sin} x}{x}$
3.  $f(x) = \text{tan}^{-1}(x)$

#### Solução

1.  Usando as leis algébricas dos limites, temos $\underset{x\rightarrow\infty}{\text{lim}}\left( {5 - \frac{2}{x^{2}}} \right) = \underset{x\rightarrow\infty}{\text{lim}}5 - 2\left( {\underset{x\rightarrow\infty}{\text{lim}}\frac{1}{x}} \right).\left( {\underset{x\rightarrow\infty}{\text{lim}}\frac{1}{x}} \right) = 5 - 2 \cdot 0 = 5.$  
    De modo semelhante, $\underset{x\rightarrow - \infty}{\text{lim}}f(x) = 5.$ Portanto, $f(x) = 5 - \frac{2}{x^{2}}$ tem uma assíntota horizontal $y = 5$ e $f$ se aproxima dessa assíntota horizontal quando $x\rightarrow\text{\pm}\infty,$ como mostra o gráfico a seguir.  

    ![Esta função se aproxima de uma assíntota horizontal quando x → ±∞.](/diagrams/calculus/4.43.png)

    *Figura 4.43 Esta função se aproxima de uma assíntota horizontal quando $x\rightarrow\text{\pm}\infty.$*

2.  Como $-1 \leq \text{sin} x \leq 1$ para todo $x,$ temos  
    ``` math
    \frac{-1}{x} \leq \frac{\text{sin} x}{x} \leq \frac{1}{x}
    ```
      
    para todo $x \neq 0.$ Além disso, como  
    ``` math
    \underset{x\rightarrow\infty}{\text{lim}}\frac{-1}{x} = 0 = \underset{x\rightarrow\infty}{\text{lim}}\frac{1}{x},
    ```
      
    podemos aplicar o teorema do confronto para concluir que  
    ``` math
    \underset{x\rightarrow\infty}{\text{lim}}\frac{\text{sin} x}{x} = 0.
    ```
      
    De modo semelhante,  
    ``` math
    \underset{x\rightarrow\text{−}\infty}{\text{lim}}\frac{\text{sin} x}{x} = 0.
    ```
      
    Assim, $f(x) = \frac{\text{sin} x}{x}$ tem uma assíntota horizontal $y = 0$ e $f(x)$ se aproxima dessa assíntota horizontal quando $x\rightarrow\text{\pm}\infty,$ como mostra o gráfico a seguir.  

    ![Esta função cruza sua assíntota horizontal várias vezes.](/diagrams/calculus/4.44.png)

    *Figura 4.44 Esta função cruza sua assíntota horizontal várias vezes.*

3.  Para calcular $\underset{x\rightarrow\infty}{\text{lim}}\text{tan}^{-1}(x)$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}\text{tan}^{-1}(x),$ primeiro consideramos o gráfico de $y = \text{tan}(x)$ no intervalo $\left( {\text{-}\pi\text{/}2,\pi\text{/}2} \right),$ como mostra o gráfico a seguir.  

    ![O gráfico de tan x tem assíntotas verticais em x = ±π/2](/diagrams/calculus/tangent-asymptotes.svg)

    *Figura 4.45 O gráfico de $\text{tan} x$ tem assíntotas verticais em $x = \text{\pm}\frac{\pi}{2}$*

Como

$$
\underset{x\rightarrow{(\pi\text{/}2)}^{-}}{\text{lim}}\text{tan} x = \infty,
$$

segue que

$$
\underset{x\rightarrow\infty}{\text{lim}}\text{tan}^{-1}(x) = \frac{\pi}{2}.
$$

De modo semelhante, como

$$
\underset{x\rightarrow{({–\pi}\text{/}2)}^{+}}{\text{lim}}\text{tan} x = \text{−}\infty,
$$

segue que

$$
\underset{x\rightarrow\text{−}\infty}{\text{lim}}\text{tan}^{-1}(x) = - \frac{\pi}{2}.
$$

Como resultado, $y = \frac{\pi}{2}$ e $y = - \frac{\pi}{2}$ são assíntotas horizontais de $f(x) = \text{tan}^{-1}(x),$ como mostra o gráfico a seguir.

![Esta função tem duas assíntotas horizontais.](/diagrams/calculus/4.46.png)

*Figura 4.46 Esta função tem duas assíntotas horizontais.*

### Ponto de verificação 4.20

Calcule $\underset{x\rightarrow\text{-}\infty}{\text{lim}}\left( {3 + \frac{4}{x}} \right)$ e $\underset{x\rightarrow\infty}{\text{lim}}\left( {3 + \frac{4}{x}} \right).$ Determine as assíntotas horizontais de $f(x) = 3 + \frac{4}{x},$ se houver.

#### Limites infinitos no infinito

Às vezes, os valores de uma função $f$ se tornam arbitrariamente grandes quando $x\rightarrow\infty$ (ou quando $x\rightarrow\text{-}\infty).$ Nesse caso, escrevemos $\underset{x\rightarrow\infty}{\text{lim}}f(x) = \infty$ (ou $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x) = \infty).$ Por outro lado, se os valores de $f$ são negativos, mas se tornam arbitrariamente grandes em módulo quando $x\rightarrow\infty$ (ou quando $x\rightarrow\text{-}\infty),$ escrevemos $\underset{x\rightarrow\infty}{\text{lim}}f(x) = \text{-}\infty$ (ou $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x) = \text{-}\infty).$

Por exemplo, considere a função $f(x) = x^{3}.$ Como visto na Tabela 4.3 e na Figura 4.47, quando $x\rightarrow\infty$ os valores $f(x)$ se tornam arbitrariamente grandes. Portanto, $\underset{x\rightarrow\infty}{\text{lim}}x^{3} = \infty.$ Por outro lado, quando $x\rightarrow\text{-}\infty,$ os valores de $f(x) = x^{3}$ são negativos, mas se tornam arbitrariamente grandes em módulo. Consequentemente, $\underset{x\rightarrow\text{-}\infty}{\text{lim}}x^{3} = \text{-}\infty.$

|  |  |  |  |  |  |
|----|----|----|----|----|----|
| **$x$** | 10 | 20 | 50 | 100 | 1000 |
| **$x^{3}$** | 1000 | 8000 | 125.000 | 1.000.000 | 1.000.000.000 |
| **$x$** | $-10$ | $-20$ | $-50$ | $-100$ | $-1000$ |
| **$x^{3}$** | $-1000$ | $-8000$ | $-125.000$ | $-1.000.000$ | $-1.000.000.000$ |

Tabela 4.3 Valores de uma função potência quando $x\rightarrow\text{\pm}\infty$

![Para esta função, os valores funcionais tendem ao infinito quando x → ±∞.](/diagrams/calculus/4.47.png)

*Figura 4.47 Para esta função, os valores funcionais tendem ao infinito quando $x\rightarrow\text{\pm}\infty.$*

### Definição

(Informal) Dizemos que uma função $f$ tem um limite infinito no infinito e escrevemos

$$
\underset{x\rightarrow\infty}{\text{lim}}f(x) = \infty.
$$

se $f(x)$ se torna arbitrariamente grande para $x$ suficientemente grande. Dizemos que uma função tem um limite infinito negativo no infinito e escrevemos

$$
\underset{x\rightarrow\infty}{\text{lim}}f(x) = \text{−}\infty.
$$

se $f(x) < 0$ e $\left| {f(x)} \right|$ se torna arbitrariamente grande para $x$ suficientemente grande. De modo semelhante, podemos definir limites infinitos quando $x\rightarrow\text{-}\infty.$

#### Definições formais

Anteriormente, usamos os termos *arbitrariamente próximo*, *arbitrariamente grande* e *suficientemente grande* para definir limites no infinito de modo informal. Embora esses termos forneçam descrições precisas de limites no infinito, eles não são matematicamente precisos. Aqui estão definições mais formais de limites no infinito. Em seguida, veremos como usar essas definições para provar resultados envolvendo limites no infinito.

### Definição

(Formal) Dizemos que uma função $f$ tem um limite no infinito se existe um número real $L$ tal que, para todo $\varepsilon > 0,$ existe $N > 0$ tal que

$$
\left| {f(x) - L} \right| < \varepsilon
$$

para todo $x > N.$ Nesse caso, escrevemos

$$
\underset{x\rightarrow\infty}{\text{lim}}f(x) = L
$$

(veja a Figura 4.48).

Dizemos que uma função $f$ tem um limite no infinito negativo se existe um número real $L$ tal que, para todo $\varepsilon > 0,$ existe $N < 0$ tal que

$$
\left| {f(x) - L} \right| < \varepsilon
$$

para todo $x < N.$ Nesse caso, escrevemos

$$
\underset{x\rightarrow\text{−}\infty}{\text{lim}}f(x) = L.
$$

![Para uma função com limite no infinito, para todo x > N, | f(x) - L | < ε.](/diagrams/calculus/4.48.png)

*Figura 4.48 Para uma função com limite no infinito, para todo $x > N,$ $\left| {f(x) - L} \right| < \varepsilon.$*

Anteriormente nesta seção, usamos evidências gráficas na Figura 4.40 e evidências numéricas na Tabela 4.2 para concluir que $\underset{x\rightarrow\infty}{\text{lim}}\left( 2 + \frac{1}{x} \right) = 2.$ Aqui usamos a definição formal de limite no infinito para provar esse resultado rigorosamente.

### Exemplo 4.22

#### Um exemplo de limite finito no infinito

Use a definição formal de limite no infinito para provar que $\underset{x\rightarrow\infty}{\text{lim}}\left( 2 + \frac{1}{x} \right) = 2.$

#### Solução

Seja $\varepsilon > 0.$ Seja $N = \frac{1}{\varepsilon}.$ Portanto, para todo $x > N,$ temos

$$
{\left| {2 + \frac{1}{x} - 2} \right| = \left| \frac{1}{x} \right| = \frac{1}{x} < \frac{1}{N} = \varepsilon}\text{.}
$$

### Ponto de verificação 4.21

Use a definição formal de limite no infinito para provar que $\underset{x\rightarrow\infty}{\text{lim}}\left( 3 - \frac{1}{x^{2}} \right) = 3.$

Agora voltamos nossa atenção para uma definição mais precisa de limite infinito no infinito.

### Definição

(Formal) Dizemos que uma função $f$ tem um limite infinito no infinito e escrevemos

$$
\underset{x\rightarrow\infty}{\text{lim}}f(x) = \infty
$$

se, para todo $M > 0,$ existe um $N > 0$ tal que

$$
f(x) > M
$$

para todo $x > N$ (veja a Figura 4.49).

Dizemos que uma função tem um limite infinito negativo no infinito e escrevemos

$$
\underset{x\rightarrow\infty}{\text{lim}}f(x) = \text{−}\infty
$$

se, para todo $M < 0,$ existe um $N > 0$ tal que

$$
f(x) < M
$$

para todo $x > N.$

De modo semelhante, podemos definir limites quando $x\rightarrow\text{-}\infty.$

![Para uma função com limite infinito no infinito, para todo x > N, f(x) > M.](/diagrams/calculus/4.49.png)

*Figura 4.49 Para uma função com limite infinito no infinito, para todo $x > N,$ $f(x) > M.$*

Anteriormente, usamos evidências gráficas (Figura 4.47) e evidências numéricas (Tabela 4.3) para concluir que $\underset{x\rightarrow\infty}{\text{lim}}x^{3} = \infty.$ Aqui usamos a definição formal de limite infinito no infinito para provar esse resultado.

### Exemplo 4.23

#### Um limite infinito no infinito

Use a definição formal de limite infinito no infinito para provar que $\underset{x\rightarrow\infty}{\text{lim}}x^{3} = \infty.$

#### Solução

Seja $M > 0.$ Seja $N = \sqrt[3]{M}.$ Então, para todo $x > N,$ temos

$$
x^{3} > N^{3} = \left( \sqrt[3]{M} \right)^{3} = M.
$$

Portanto, $\underset{x\rightarrow\infty}{\text{lim}}x^{3} = \infty.$

### Ponto de verificação 4.22

Use a definição formal de limite infinito no infinito para provar que $\underset{x\rightarrow\infty}{\text{lim}}3x^{2} = \infty.$

### Comportamento no infinito

O comportamento de uma função quando $x\rightarrow\text{\pm}\infty$ é chamado de comportamento no infinito da função. Em cada uma das extremidades da função, ela pode exibir um dos seguintes tipos de comportamento:

1.  A função $f(x)$ se aproxima de uma assíntota horizontal $y = L.$
2.  A função $f(x)\rightarrow\infty$ ou $f(x)\rightarrow\text{-}\infty.$
3.  A função não se aproxima de um limite finito, nem se aproxima de $\infty$ ou $\text{-}\infty.$ Nesse caso, a função pode ter algum comportamento oscilatório.

Vamos considerar várias classes de funções aqui e observar os diferentes tipos de comportamento no infinito para essas funções.

#### Comportamento no infinito de funções polinomiais

Considere a função potência $f(x) = x^{n},$ em que $n$ é um inteiro positivo. Da Figura 4.50 e da Figura 4.51, vemos que

$$
\underset{x\rightarrow\infty}{\text{lim}}x^{n} = \infty;n = 1,2,3\text{,…}
$$

e

$$
\underset{x\rightarrow\text{−}\infty}{\text{lim}}x^{n} = \left\{ {\begin{array}{l}
{\infty;n = 2,4,6\text{,…}} \\
{\text{−}\infty;n = 1,3,5\text{,…}}
\end{array}.} \right.
$$

![Para funções potência com expoente par n, lim(x → ∞) x^n = ∞ = lim(x → -∞) x^n.](/diagrams/calculus/power-even.svg)

*Figura 4.50 Para funções potência com expoente par $n,$ $\underset{x\rightarrow\infty}{\text{lim}}x^{n} = \infty = \underset{x\rightarrow\text{-}\infty}{\text{lim}}x^{n}.$*

![Para funções potência com expoente ímpar n, lim(x → ∞) x^n = ∞ e lim(x → -∞) x^n = -∞.](/diagrams/calculus/power-odd.svg)

*Figura 4.51 Para funções potência com expoente ímpar $n,$ $\underset{x\rightarrow\infty}{\text{lim}}x^{n} = \infty$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}x^{n} = \text{-}\infty.$*

Usando esses fatos, não é difícil calcular $\underset{x\rightarrow\infty}{\text{lim}}cx^{n}$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}cx^{n},$ em que $c$ é uma constante qualquer e $n$ é um inteiro positivo. Se $c > 0,$ o gráfico de $y = cx^{n}$ é uma dilatação ou compressão vertical de $y = x^{n},$ e, portanto,

$$
\underset{x\rightarrow\infty}{\text{lim}}cx^{n} = \underset{x\rightarrow\infty}{\text{lim}}x^{n}\ \text{e}\ \underset{x\rightarrow\text{−}\infty}{\text{lim}}cx^{n} = \underset{x\rightarrow\text{−}\infty}{\text{lim}}x^{n}\ \text{se}\ c > 0.
$$

Se $c < 0,$ o gráfico de $y = cx^{n}$ é uma dilatação ou compressão vertical combinada com uma reflexão em relação ao eixo $x,$ e, portanto,

$$
\underset{x\rightarrow\infty}{\text{lim}}cx^{n} = \text{−}\underset{x\rightarrow\infty}{\text{lim}}x^{n}\ \text{e}\ \underset{x\rightarrow\text{−}\infty}{\text{lim}}cx^{n} = \text{−}\underset{x\rightarrow\text{−}\infty}{\text{lim}}x^{n}\ \text{se}\ c < 0.
$$

Se $c = 0,y = cx^{n} = 0,$ e nesse caso $\underset{x\rightarrow\infty}{\text{lim}}cx^{n} = 0 = \underset{x\rightarrow\text{-}\infty}{\text{lim}}cx^{n}.$

### Exemplo 4.24

#### Limites no infinito de funções potência

Para cada função $f,$ calcule $\underset{x\rightarrow\infty}{\text{lim}}f(x)$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x).$

1.  $f(x) = -5x^{3}$
2.  $f(x) = 2x^{4}$

#### Solução

1.  Como o coeficiente de $x^{3}$ é $-5,$ o gráfico de $f(x) = -5x^{3}$ envolve uma dilatação vertical e uma reflexão do gráfico de $y = x^{3}$ em relação ao eixo $x.$ Portanto, $\underset{x\rightarrow\infty}{\text{lim}}\left( {-5x^{3}} \right) = \text{-}\infty$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}\left( {-5x^{3}} \right) = \infty.$
2.  Como o coeficiente de $x^{4}$ é 2, o gráfico de $f(x) = 2x^{4}$ é uma dilatação vertical do gráfico de $y = x^{4}.$ Portanto, $\underset{x\rightarrow\infty}{\text{lim}}2x^{4} = \infty$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}2x^{4} = \infty.$

### Ponto de verificação 4.23

Seja $f(x) = -3x^{4}.$ Encontre $\underset{x\rightarrow\infty}{\text{lim}}f(x).$

Agora veremos como os limites no infinito de funções potência podem ser usados para determinar $\underset{x\rightarrow\text{\pm}\infty}{\text{lim}}f(x)$ para qualquer função polinomial $f.$ Considere uma função polinomial

$$
f(x) = a_{n}x^{n} + a_{n - 1}x^{n - 1} + \text{…} + a_{1}x + a_{0}
$$

de grau $n \geq 1,$ de modo que $a_{n} \neq 0.$ Colocando em evidência, vemos que

$$
f(x) = a_{n}x^{n}\left( {1 + \frac{a_{n - 1}}{a_{n}}\ \frac{1}{x} + \text{…} + \frac{a_{1}}{a_{n}}\ \frac{1}{x^{n - 1}} + \frac{a_{0}}{a_{n}}}\frac{1}{x^{n}} \right).
$$

Quando $x\rightarrow\text{\pm}\infty,$ todos os termos dentro dos parênteses tendem a zero, exceto o primeiro termo. Concluímos que

$$
\underset{x\rightarrow\text{±}\infty}{\text{lim}}f(x) = \underset{x\rightarrow\text{±}\infty}{\text{lim}}a_{n}x^{n}.
$$

Por exemplo, a função $f(x) = 5x^{3} - 3x^{2} + 4$ se comporta como $g(x) = 5x^{3}$ quando $x\rightarrow\text{\pm}\infty,$ como mostram a Figura 4.52 e a Tabela 4.4.

![O comportamento no infinito de um polinômio é determinado pelo comportamento do termo de maior expoente.](/diagrams/calculus/polynomial-leading-term.svg)

*Figura 4.52 O comportamento no infinito de um polinômio é determinado pelo comportamento do termo de maior expoente.*

|  |  |  |  |
|----|----|----|----|
| **$x$** | 10 | 100 | 1000 |
| **$f(x) = 5x^{3} - 3x^{2} + 4$** | 4704 | 4.970.004 | 4.997.000.004 |
| **$g(x) = 5x^{3}$** | 5000 | 5.000.000 | 5.000.000.000 |
| **$x$** | $-10$ | $-100$ | $-1000$ |
| **$f(x) = 5x^{3} - 3x^{2} + 4$** | $-5296$ | $-5.029.996$ | $-5.002.999.996$ |
| **$g(x) = 5x^{3}$** | $-5000$ | $-5.000.000$ | $-5.000.000.000$ |

Tabela 4.4 O comportamento no infinito de um polinômio é determinado pelo termo de maior expoente.

#### Comportamento no infinito de funções algébricas

O comportamento no infinito de funções racionais e de funções que envolvem radicais é um pouco mais complicado do que o de polinômios. No Exemplo 4.25, mostramos que os limites no infinito de uma função racional $f(x) = \frac{p(x)}{q(x)}$ dependem da relação entre o grau do numerador e o grau do denominador. Para calcular os limites no infinito de uma função racional, dividimos o numerador e o denominador pela maior potência de $x$ que aparece no denominador. Isso determina qual termo da expressão geral domina o comportamento da função para valores grandes de $x.$

### Exemplo 4.25

#### Determinação do comportamento no infinito de funções racionais

Para cada uma das funções a seguir, determine os limites quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty.$ Em seguida, use essas informações para descrever o comportamento no infinito da função.

1.  $f(x) = \frac{3x - 1}{2x + 5}$ (*Observação:* O grau do numerador e o grau do denominador são iguais.)
2.  $f(x) = \frac{3x^{2} + 2x}{4x^{3} - 5x + 7}$ (*Observação:* O grau do numerador é menor que o grau do denominador.)
3.  $f(x) = \frac{3x^{2} + 4x}{x + 2}$ (*Observação:* O grau do numerador é maior que o grau do denominador.)

#### Solução

1.  A maior potência de $x$ no denominador é $x.$ Portanto, dividindo o numerador e o denominador por $x$ e aplicando as leis algébricas dos limites, vemos que  
    ``` math
    \begin{array}{cl}
    {\underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{3x - 1}{2x + 5}} & {= \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{3 - 1\text{/}x}{2 + 5\text{/}x}} \\
     & {= \frac{\underset{x\rightarrow\text{±}\infty}{\text{lim}}\left( {3 - 1\text{/}x} \right)}{\underset{x\rightarrow\text{±}\infty}{\text{lim}}\left( {2 + 5\text{/}x} \right)}} \\
     & {= \frac{\underset{x\rightarrow\text{±}\infty}{\text{lim}}3 - \underset{x\rightarrow\text{±}\infty}{\text{lim}}1\text{/}x}{\underset{x\rightarrow\text{±}\infty}{\text{lim}}2 + \underset{x\rightarrow\text{±}\infty}{\text{lim}}5\text{/}x}} \\
     & {= \frac{3 - 0}{2 + 0} = \frac{3}{2}.}
    \end{array}
    ```
      
    Como $\underset{x\rightarrow\text{\pm}\infty}{\text{lim}}f(x) = \frac{3}{2},$ sabemos que $y = \frac{3}{2}$ é uma assíntota horizontal para essa função, como mostra o gráfico a seguir.  

    ![O gráfico desta função racional se aproxima de uma assíntota horizontal quando x → ±∞.](/diagrams/calculus/linear-over-linear.svg)

    *Figura 4.53 O gráfico desta função racional se aproxima de uma assíntota horizontal quando $x\rightarrow\text{\pm}\infty.$*

2.  Como a maior potência de $x$ que aparece no denominador é $x^{3},$ divida o numerador e o denominador por $x^{3}.$ Depois de fazer isso e aplicar as leis algébricas dos limites, obtemos  
    ``` math
    \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{3x^{2} + 2x}{4x^{3} - 5x + 7} = \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{3\text{/}x + 2\text{/}x^{2}}{4 - 5\text{/}x^{2} + 7\text{/}x^{3}} = \frac{3(0) + 2(0)}{4 - 5(0) + 7(0)} = 0.
    ```
      
    Portanto, $f$ tem uma assíntota horizontal $y = 0,$ como mostra o gráfico a seguir.  

    ![O gráfico desta função racional se aproxima da assíntota horizontal y = 0 quando x → ±∞.](/diagrams/calculus/quadratic-over-cubic.svg)

    *Figura 4.54 O gráfico desta função racional se aproxima da assíntota horizontal $y = 0$ quando $x\rightarrow\text{\pm}\infty.$*

3.  Dividindo o numerador e o denominador por $x,$ temos  
    ``` math
    \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{3x^{2} + 4x}{x + 2} = \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{3x + 4}{1 + 2\text{/}x}.
    ```
      
    Quando $x\rightarrow\text{\pm}\infty,$ o denominador tende a 1. Quando $x\rightarrow\infty,$ o numerador tende a $+ \infty.$ Quando $x\rightarrow\text{-}\infty,$ o numerador tende a $\text{-}\infty.$ Portanto, $\underset{x\rightarrow\infty}{\text{lim}}f(x) = \infty,$ enquanto $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x) = \text{-}\infty,$ como mostra a figura a seguir.  

    ![Quando x → ∞, os valores f(x) → ∞. Quando x → -∞, os valores f(x) → -∞.](/diagrams/calculus/4.55.png)

    *Figura 4.55 Quando $x\rightarrow\infty,$ os valores $f(x)\rightarrow\infty.$ Quando $x\rightarrow\text{-}\infty,$ os valores $f(x)\rightarrow\text{-}\infty.$*

### Ponto de verificação 4.24

Calcule $\underset{x\rightarrow\text{\pm}\infty}{\text{lim}}\frac{3x^{2} + 2x - 1}{5x^{2} - 4x + 7}$ e use esses limites para determinar o comportamento no infinito de $f(x) = \frac{3x^{2} + 2x - 1}{5x^{2} - 4x + 7}.$

Antes de prosseguir, considere o gráfico de $f(x) = \frac{\left( {3x^{2} + 4x} \right)}{\left( {x + 2} \right)}$ mostrado na Figura 4.56. Quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty,$ o gráfico de $f$ parece quase linear. Embora $f$ certamente não seja uma função linear, agora investigamos por que o gráfico de $f$ parece se aproximar de uma função linear. Primeiro, usando a divisão longa de polinômios, podemos escrever

$$
f(x) = \frac{3x^{2} + 4x}{x + 2} = 3x - 2 + \frac{4}{x + 2}.
$$

Como $\frac{4}{\left( {x + 2} \right)}\rightarrow 0$ quando $x\rightarrow\text{\pm}\infty,$ concluímos que

$$
\underset{x\rightarrow\text{±}\infty}{\text{lim}}\left( {f(x) - \left( {3x - 2} \right)} \right) = \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{4}{x + 2} = 0.
$$

Portanto, o gráfico de $f$ se aproxima da reta $y = 3x - 2$ quando $x\rightarrow\text{\pm}\infty.$ Essa reta é conhecida como uma assíntota oblíqua de $f$ (Figura 4.56).

![O gráfico da função racional f(x) = (3x^2 + 4x)/(x + 2) se aproxima da assíntota oblíqua y = 3x - 2 quando x → ±∞.](/diagrams/calculus/quadratic-over-linear.svg)

*Figura 4.56 O gráfico da função racional $f(x) = \left( {3x^{2} + 4x} \right)\text{/}\left( {x + 2} \right)$ se aproxima da assíntota oblíqua $y = 3x - 2\ \text{quando}\ x\rightarrow\text{\pm}\infty.$*

Podemos resumir os resultados do Exemplo 4.25 para chegar à seguinte conclusão sobre o comportamento no infinito de funções racionais. Considere uma função racional

$$
f(x) = \frac{p(x)}{q(x)} = \frac{a_{n}x^{n} + a_{n - 1}x^{n - 1} + \text{…} + a_{1}x + a_{0}}{b_{m}x^{m} + b_{m - 1}x^{m - 1} + \text{…} + b_{1}x + b_{0}},
$$

em que $a_{n} \neq 0\ \text{e}\ b_{m} \neq 0.$

1.  Se o grau do numerador for igual ao grau do denominador $\left( {n = m} \right),$ então $f$ tem uma assíntota horizontal $y = a_{n}\text{/}b_{m}$ quando $x\rightarrow\text{\pm}\infty.$
2.  Se o grau do numerador for menor que o grau do denominador $\left( {n < m} \right),$ então $f$ tem uma assíntota horizontal $y = 0$ quando $x\rightarrow\text{\pm}\infty.$
3.  Se o grau do numerador for maior que o grau do denominador $\left( {n > m} \right),$ então $f$ não tem assíntota horizontal. Os limites no infinito são mais infinito ou menos infinito, dependendo dos sinais dos termos dominantes. Além disso, usando a divisão longa, a função pode ser reescrita como  
    ``` math
    f(x) = \frac{p(x)}{q(x)} = g(x) + \frac{r(x)}{q(x)},
    ```
      
    em que o grau de $r(x)$ é menor que o grau de $q(x).$ Como resultado, $\underset{x\rightarrow\text{\pm}\infty}{\text{lim}}r(x)\text{/}q(x) = 0.$ Portanto, os valores de $\left\lbrack {f(x) - g(x)} \right\rbrack$ tendem a zero quando $x\rightarrow\text{\pm}\infty.$ Se o grau de $p(x)$ for exatamente um a mais que o grau de $q(x)$ $\left( {n = m + 1} \right),$ a função $g(x)$ é uma função linear. Nesse caso, chamamos $g(x)$ de assíntota oblíqua.  
    Agora vamos considerar o comportamento no infinito de funções que envolvem um radical.

### Exemplo 4.26

#### Determinação do comportamento no infinito de uma função que envolve um radical

Encontre os limites quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty$ para $f(x) = \frac{3x - 2}{\sqrt{4x^{2} + 5}}$ e descreva o comportamento no infinito de $f.$

#### Solução

Vamos usar a mesma estratégia que usamos para funções racionais: dividir o numerador e o denominador por uma potência de $x.$ Para determinar a potência adequada de $x,$ considere a expressão $\sqrt{4x^{2} + 5}$ no denominador. Como

$$
\sqrt{4x^{2} + 5} \approx \sqrt{4x^{2}} = 2|x|
$$

para valores grandes de $x,$ na prática $x$ aparece apenas elevado à primeira potência no denominador. Portanto, dividimos o numerador e o denominador por $|x|.$ Então, usando o fato de que $|x| = x$ para $x > 0,$ $|x| = \text{-}x$ para $x < 0,$ e $|x| = \sqrt{x^{2}}$ para todo $x,$ calculamos os limites da seguinte forma:

$$
\begin{array}{cll}
{\underset{x\rightarrow\infty}{\text{lim}}\frac{3x - 2}{\sqrt{4x^{2} + 5}}} & = & {\underset{x\rightarrow\infty}{\text{lim}}\frac{\left( {1\text{/}|x|} \right)\left( {3x - 2} \right)}{\left( {1\text{/}|x|} \right)\sqrt{4x^{2} + 5}}} \\
 & = & {\underset{x\rightarrow\infty}{\text{lim}}\frac{\left( {1\text{/}x} \right)\left( {3x - 2} \right)}{\sqrt{\left( {1\text{/}x^{2}} \right)\left( {4x^{2} + 5} \right)}}} \\
 & = & {\underset{x\rightarrow\infty}{\text{lim}}\frac{3 - 2\text{/}x}{\sqrt{4 + 5\text{/}x^{2}}} = \frac{3}{\sqrt{4}} = \frac{3}{2}} \\
{\underset{x\rightarrow\text{−}\infty}{\text{lim}}\frac{3x - 2}{\sqrt{4x^{2} + 5}}} & = & {\underset{x\rightarrow\text{−}\infty}{\text{lim}}\frac{\left( {1\text{/}|x|} \right)\left( {3x - 2} \right)}{\left( {1\text{/}|x|} \right)\sqrt{4x^{2} + 5}}} \\
 & = & {\underset{x\rightarrow\text{−}\infty}{\text{lim}}\frac{\left( {-1\text{/}x} \right)\left( {3x - 2} \right)}{\sqrt{\left( {1\text{/}x^{2}} \right)\left( {4x^{2} + 5} \right)}}} \\
 & = & {\underset{x\rightarrow\text{−}\infty}{\text{lim}}\frac{-3 + 2\text{/}x}{\sqrt{4 + 5\text{/}x^{2}}} = \frac{-3}{\sqrt{4}} = \frac{-3}{2}.}
\end{array}
$$

Portanto, $f(x)$ se aproxima da assíntota horizontal $y = \frac{3}{2}$ quando $x\rightarrow\infty$ e da assíntota horizontal $y = - \frac{3}{2}$ quando $x\rightarrow\text{-}\infty,$ como mostra o gráfico a seguir.

![Esta função tem duas assíntotas horizontais e cruza uma delas.](/diagrams/calculus/4.57.png)

*Figura 4.57 Esta função tem duas assíntotas horizontais e cruza uma delas.*

### Ponto de verificação 4.25

Calcule $\underset{x\rightarrow\infty}{\text{lim}}\frac{\sqrt{3x^{2} + 4}}{x + 6}.$

#### Determinação do comportamento no infinito de funções transcendentes

As seis funções trigonométricas básicas são periódicas e não se aproximam de um limite finito quando $x\rightarrow\text{\pm}\infty.$ Por exemplo, $\text{sin} x$ oscila entre $1\ \text{e}\ -1$ (Figura 4.58). A função tangente, $\text{tan}(x)$, tem um número infinito de assíntotas verticais quando $x\rightarrow\text{\pm}\infty;$ portanto, não se aproxima de um limite finito nem se aproxima de $\text{\pm}\infty$ quando $x\rightarrow\text{\pm}\infty,$ como mostra a Figura 4.59.

![A função f(x) = sin x oscila entre 1 e -1 quando x → ±∞](/diagrams/calculus/sine-wave.svg)

*Figura 4.58 A função $f(x) = \text{sin} x$ oscila entre $1\ \text{e}\ -1$ quando $x\rightarrow\text{\pm}\infty$*

![A função f(x) = tan x não se aproxima de um limite e não se aproxima de ±∞ quando x → ±∞](/diagrams/calculus/tangent-periodic.svg)

*Figura 4.59 A função $f(x) = \text{tan} x$ não se aproxima de um limite e não se aproxima de $\text{\pm}\infty$ quando $x\rightarrow\text{\pm}\infty$*

Lembre-se de que, para qualquer base $b > 0,b \neq 1,$ a função $y = b^{x}$ é uma função exponencial com domínio $\left( {\text{-}\infty,\infty} \right)$ e imagem $\left( {0,\infty} \right).$ Se $b > 1,y = b^{x}$ é crescente em $`\left( {\text{-}\infty,\infty} \right).$ Se $0 < b < 1,$ $y = b^{x}$ é decrescente em $\left( {\text{-}\infty,\infty} \right).$ Para a função exponencial natural $f(x) = e^{x},$ $e \approx 2,718 > 1.$ Portanto, $f(x) = e^{x}$ é crescente em $`\left( {\text{-}\infty,\infty} \right)$ e a imagem é $`\left( {0,\infty} \right).$ A função exponencial $f(x) = e^{x}$ tende a $\infty$ quando $x\rightarrow\infty$ e tende a 0 quando $x\rightarrow\text{-}\infty,$ como mostram a Tabela 4.5 e a Figura 4.60.

|               |             |           |       |           |             |
|---------------|-------------|-----------|-------|-----------|-------------|
| **$x$**     | $-5$      | $-2$    | 0 | 2     | 5       |
| **$e^{x}$** | 0,00674 | 0,135 | 1 | 7,389 | 148,413 |

Tabela 4.5 Comportamento no infinito da função exponencial natural

![A função exponencial tende a zero quando x → -∞ e tende a ∞ quando x → ∞.](/diagrams/calculus/4.60.png)

*Figura 4.60 A função exponencial tende a zero quando $x\rightarrow\text{-}\infty$ e tende a $\infty$ quando $x\rightarrow\infty.$*

Lembre-se de que a função logarítmica natural $f(x) = \text{ln}(x)$ é a inversa da função exponencial natural $y = e^{x}.$ Portanto, o domínio de $f(x) = \text{ln}(x)$ é $\left( {0,\infty} \right)$ e a imagem é $\left( {\text{-}\infty,\infty} \right).$ O gráfico de $f(x) = \text{ln}(x)$ é a reflexão do gráfico de $y = e^{x}$ em relação à reta $y = x.$ Portanto, $\text{ln}(x)\rightarrow\text{-}\infty$ quando $x\rightarrow 0^{+}$ e $\text{ln}(x)\rightarrow\infty$ quando $x\rightarrow\infty,$ como mostram a Figura 4.61 e a Tabela 4.6.

|                      |            |            |       |           |           |
|----------------------|------------|------------|-------|-----------|-----------|
| **$x$**            | 0,01   | 0,1    | 1 | 10    | 100   |
| **$\text{ln}(x)$** | $-4,605$ | $-2,303$ | 0 | 2,303 | 4,605 |

Tabela 4.6 Comportamento no infinito da função logarítmica natural

![A função logarítmica natural tende a ∞ quando x → ∞.](/diagrams/calculus/4.61.png)

*Figura 4.61 A função logarítmica natural tende a $\infty$ quando $x\rightarrow\infty.$*

### Exemplo 4.27

#### Determinação do comportamento no infinito de uma função transcendente

Encontre os limites quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty$ para $f(x) = \frac{\left( {2 + 3e^{x}} \right)}{\left( {7 - 5e^{x}} \right)}$ e descreva o comportamento no infinito de $f.$

#### Solução

Para encontrar o limite quando $x\rightarrow\infty,$ divida o numerador e o denominador por $e^{x}\text{:}$

$$
\begin{array}{cl}
{\underset{x\rightarrow\infty}{\text{lim}}f(x)} & {= \underset{x\rightarrow\infty}{\text{lim}}\frac{2 + 3e^{x}}{7 - 5e^{x}}} \\
 & {= \underset{x\rightarrow\infty}{\text{lim}}\frac{\left( {2\text{/}e^{x}} \right) + 3}{\left( {7\text{/}e^{x}} \right) - 5}.}
\end{array}
$$

Como mostra a Figura 4.60, $e^{x}\rightarrow\infty$ quando $x\rightarrow\infty.$ Portanto,

$$
\underset{x\rightarrow\infty}{\text{lim}}\frac{2}{e^{x}} = 0 = \underset{x\rightarrow\infty}{\text{lim}}\frac{7}{e^{x}}.
$$

Concluímos que $\underset{x\rightarrow\infty}{\text{lim}}f(x) = - \frac{3}{5},$ e o gráfico de $f$ se aproxima da assíntota horizontal $y = - \frac{3}{5}$ quando $x\rightarrow\infty.$ Para encontrar o limite quando $x\rightarrow\text{-}\infty,$ use o fato de que $e^{x}\rightarrow 0$ quando $x\rightarrow\text{-}\infty$ para concluir que $\underset{x\rightarrow\infty}{\text{lim}}f(x) = \frac{2}{7},$ e, portanto, o gráfico se aproxima da assíntota horizontal $y = \frac{2}{7}$ quando $x\rightarrow\text{-}\infty.$

### Ponto de verificação 4.26

Encontre os limites quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty$ para $f(x) = \frac{\left( {3e^{x} - 4} \right)}{\left( {5e^{x} + 2} \right)}.$

### Diretrizes para traçar o gráfico de uma função

Agora temos ferramentas analíticas suficientes para traçar gráficos de uma grande variedade de funções algébricas e transcendentes. Antes de mostrar como traçar gráficos de funções específicas, vejamos uma estratégia geral a ser usada ao traçar o gráfico de qualquer função.

### Estratégia de resolução de problemas

#### Traçando o gráfico de uma função

Dada uma função $f,$ use os passos a seguir para esboçar o gráfico de $f\text{:}$

1.  Determine o domínio da função.
2.  Localize as interseções com os eixos $x$ e $y.$
3.  Calcule $\underset{x\rightarrow\infty}{\text{lim}}f(x)$ e $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x)$ para determinar o comportamento no infinito. Se um desses limites for um número finito $L,$ então $y = L$ é uma assíntota horizontal. Se um desses limites for $\infty$ ou $\text{-}\infty,$ determine se $f$ tem uma assíntota oblíqua. Se $f$ for uma função racional tal que $f(x) = \frac{p(x)}{q(x)},$ em que o grau do numerador é maior que o grau do denominador, então $f$ pode ser escrita como  
    ``` math
    f(x) = \frac{p(x)}{q(x)} = g(x) + \frac{r(x)}{q(x)},
    ```
      
    em que o grau de $r(x)$ é menor que o grau de $q(x).$ Os valores de $f(x)$ se aproximam dos valores de $g(x)$ quando $x\rightarrow\text{\pm}\infty.$ Se $g(x)$ for uma função linear, ela é conhecida como *assíntota oblíqua*.
4.  Determine se $f$ tem alguma assíntota vertical.
5.  Calcule $f'.$ Encontre todos os pontos críticos e determine os intervalos em que $f$ é crescente e em que $f$ é decrescente. Determine se $f$ tem algum extremo local.
6.  Calcule $f^{''}.$ Determine os intervalos em que $f$ tem concavidade para cima e em que $f$ tem concavidade para baixo. Use essas informações para determinar se $f$ tem algum ponto de inflexão. A segunda derivada também pode ser usada como um meio alternativo para determinar ou verificar que $f$ tem um extremo local em um ponto crítico.

Agora vamos usar essa estratégia para traçar o gráfico de várias funções diferentes. Começamos traçando o gráfico de uma função polinomial.

### Exemplo 4.28

#### Esboçando o gráfico de um polinômio

Esboce o gráfico de $f(x) = \left( {x - 1} \right)^{2}\left( {x + 2} \right).$

#### Solução

Passo 1. Como $f$ é um polinômio, o domínio é o conjunto de todos os números reais.

Passo 2. Quando $x = 0,f(x) = 2.$ Portanto, a interseção com o eixo $y$ é $\left( {0,2} \right).$ Para encontrar as interseções com o eixo $x,$ precisamos resolver a equação $\left( {x - 1} \right)^{2}\left( {x + 2} \right) = 0,$ o que nos dá as interseções com o eixo $x$ $\left( {1,0} \right)$ e $\left( {-2,0} \right)$

Passo 3. Precisamos calcular o comportamento no infinito de $f.$ Quando $x\rightarrow\infty,$ $\left( {x - 1} \right)^{2}\rightarrow\infty$ e $\left( {x + 2} \right)\rightarrow\infty.$ Portanto, $\underset{x\rightarrow\infty}{\text{lim}}f(x) = \infty.$ Quando $x\rightarrow\text{-}\infty,$ $\left( {x - 1} \right)^{2}\rightarrow\infty$ e $\left( {x + 2} \right)\rightarrow\text{-}\infty.$ Portanto, $\underset{x\rightarrow\text{-}\infty}{\text{lim}}f(x) = \text{-}\infty.$ Para obter ainda mais informações sobre o comportamento no infinito de $f,$ podemos multiplicar os fatores de $f.$ Ao fazer isso, vemos que

$$
f(x) = \left( {x - 1} \right)^{2}\left( {x + 2} \right) = x^{3} - 3x + 2.
$$

Como o termo dominante de $f$ é $x^{3},$ concluímos que $f$ se comporta como $y = x^{3}$ quando $x\rightarrow\text{\pm}\infty.$

Passo 4. Como $f$ é uma função polinomial, ela não tem assíntotas verticais.

Passo 5. A primeira derivada de $f$ é

$$
f'(x) = 3x^{2} - 3.
$$

Portanto, $f$ tem dois pontos críticos: $x = 1,-1.$ Divida o intervalo $\left( {\text{-}\infty,\infty} \right)$ em três intervalos menores: $\left( {\text{-}\infty,-1} \right),$ $\left( {-1,1} \right),$ e $\left( {1,\infty} \right).$ Em seguida, escolha pontos de teste $x = -2,$ $x = 0,$ e $x = 2$ nesses intervalos e calcule o sinal de $f'(x)$ em cada um desses pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal da derivada $f'(x) = 3x^{2} - 3 = 3\left( {x - 1} \right)\left( {x + 1} \right)$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,-1} \right)$ | $x = -2$ | $\left( \text{+} \right)\left( \text{-} \right)\left( \text{-} \right) = +$ | $f$ é crescente. |
| $\left( {-1,1} \right)$ | $x = 0$ | $\left( \text{+} \right)\left( \text{-} \right)\left( \text{+} \right) = \text{-}$ | $f$ é decrescente. |
| $\left( {1,\infty} \right)$ | $x = 2$ | $\left( \text{+} \right)\left( \text{+} \right)\left( \text{+} \right) = +$ | $f$ é crescente. |

Da tabela, vemos que $f$ tem um máximo local em $x = -1$ e um mínimo local em $x = 1.$ Calculando $f(x)$ nesses dois pontos, descobrimos que o valor máximo local é $f(-1) = 4$ e o valor mínimo local é $f(1) = 0.$

Passo 6. A segunda derivada de $f$ é

$$
f^{''}(x) = 6x.
$$

A segunda derivada é zero em $x = 0.$ Portanto, para determinar a concavidade de $f,$ divida o intervalo $\left( {\text{-}\infty,\infty} \right)$ nos intervalos menores $\left( {\text{-}\infty,0} \right)$ e $\left( {0,\infty} \right),$ e escolha pontos de teste $x = -1$ e $x = 1$ para determinar a concavidade de $f$ em cada um desses intervalos menores, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f^{''}(x) = 6x$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,0} \right)$ | $x = -1$ | $-$ | $f$ tem concavidade para baixo. |
| $\left( {0,\infty} \right)$ | $x = 1$ | $+$ | $f$ tem concavidade para cima. |

Observamos que as informações da tabela anterior confirmam o fato, encontrado no passo 5, de que $f$ tem um máximo local em $x = -1$ e um mínimo local em $x = 1.$ Além disso, as informações encontradas no passo 5, ou seja, que $f$ tem um máximo local em $x = -1$ e um mínimo local em $x = 1,$ e que $f'(x) = 0$ nesses pontos, combinadas com o fato de que $f^{''}$ muda de sinal apenas em $x = 0,$ confirmam os resultados encontrados no passo 6 sobre a concavidade de $f.$

Combinando essas informações, chegamos ao gráfico de $f(x) = \left( {x - 1} \right)^{2}\left( {x + 2} \right)$ mostrado no gráfico a seguir.

### Ponto de verificação 4.27

Esboce o gráfico de $f(x) = \left( {x - 1} \right)^{3}\left( {x + 2} \right).$

### Exemplo 4.29

#### Esboçando o gráfico de uma função racional

Esboce o gráfico de ${f(x) = \frac{x^{2}}{\left( {1 - x^{2}} \right)}}\text{.}$

#### Solução

Passo 1. A função $f$ está definida desde que o denominador não seja zero. Portanto, o domínio é o conjunto de todos os números reais $x,$ exceto $x = \text{\pm}1.$

Passo 2. Encontre as interseções. Se $x = 0,$ então $f(x) = 0,$ logo 0 é uma interseção. Se $y = 0,$ então $\frac{x^{2}}{\left( {1 - x^{2}} \right)} = 0,$ o que implica $x = 0.$ Portanto, $\left( {0,0} \right)$ é a única interseção.

Passo 3. Calcule os limites no infinito. Como $f$ é uma função racional, divida o numerador e o denominador pela maior potência no denominador: $x^{2}.$ Obtemos

$$
\underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{x^{2}}{1 - x^{2}} = \underset{x\rightarrow\text{±}\infty}{\text{lim}}\frac{1}{\frac{1}{x^{2}} - 1} = -1.
$$

Portanto, $f$ tem uma assíntota horizontal $y = -1$ quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty.$

Passo 4. Para determinar se $f$ tem alguma assíntota vertical, primeiro verifique se o denominador tem algum zero. Descobrimos que o denominador é zero quando $x = \text{\pm}1.$ Para determinar se as retas $x = 1$ ou $x = -1$ são assíntotas verticais de $f,$ calcule $\underset{x\rightarrow 1}{\text{lim}}f(x)$ e $\underset{x\rightarrow\text{-}1}{\text{lim}}f(x).$ Observando cada limite lateral quando $x\rightarrow 1,$ vemos que

$$
\underset{x\rightarrow 1^{+}}{\text{lim}}\frac{x^{2}}{1 - x^{2}} = \text{−}\infty\ \text{e}\ \underset{x\rightarrow 1^{-}}{\text{lim}}\frac{x^{2}}{1 - x^{2}} = \infty.
$$

Além disso, observando cada limite lateral quando $x\rightarrow\text{-}1,$ descobrimos que

$$
\underset{x\rightarrow\text{−}1^{+}}{\text{lim}}\frac{x^{2}}{1 - x^{2}} = \infty\ \text{e}\ \underset{x\rightarrow\text{−}1^{-}}{\text{lim}}\frac{x^{2}}{1 - x^{2}} = \text{−}\infty.
$$

Passo 5. Calcule a primeira derivada:

$$
f'(x) = \frac{\left( {1 - x^{2}} \right)\left( {2x} \right) - x^{2}\left( {-2x} \right)}{\left( {1 - x^{2}} \right)^{2}} = \frac{2x}{\left( {1 - x^{2}} \right)^{2}}.
$$

Os pontos críticos ocorrem em pontos $x$ em que $f'(x) = 0$ ou $f'(x)$ é indefinida. Vemos que $f'(x) = 0$ quando $x = 0.$ A derivada $f'$ não é indefinida em nenhum ponto do domínio de $f.$ No entanto, $x = \text{\pm}1$ não estão no domínio de $f.$ Portanto, para determinar onde $f$ é crescente e onde $f$ é decrescente, divida o intervalo $\left( {\text{-}\infty,\infty} \right)$ em quatro intervalos menores: $\left( {\text{-}\infty,-1} \right),$ $\left( {-1,0} \right),$ $\left( {0,1} \right),$ e $\left( {1,\infty} \right),$ e escolha um ponto de teste em cada intervalo para determinar o sinal de $f'(x)$ em cada um desses intervalos. Os valores $x = -2,$ $x = - \frac{1}{2},$ $x = \frac{1}{2},$ e $x = 2$ são boas escolhas para pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f'(x) = \frac{2x}{\left( {1 - x^{2}} \right)^{2}}$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,-1} \right)$ | $x = -2$ | $\text{-}\text{/} + = \text{-}$ | $f$ é decrescente. |
| $\left( {-1,0} \right)$ | $x = -1\text{/}2$ | $\text{-}\text{/} + = \text{-}$ | $f$ é decrescente. |
| $\left( {0,1} \right)$ | $x = 1\text{/}2$ | $+ \text{/} + = +$ | $f$ é crescente. |
| $\left( {1,\infty} \right)$ | $x = 2$ | $+ \text{/} + = +$ | $f$ é crescente. |

A partir dessa análise, concluímos que $f$ tem um mínimo local em $x = 0,$ mas nenhum máximo local.

Passo 6. Calcule a segunda derivada:

$$
\begin{matrix}
{f^{''}(x)} & {= \frac{\left( {1 - x^{2}} \right)^{2}(2) - 2x\left( {2\left( {1 - x^{2}} \right)\left( {-2x} \right)} \right)}{\left( {1 - x^{2}} \right)^{4}}} \\
 & {= \frac{\left( {1 - x^{2}} \right)\left\lbrack {2\left( {1 - x^{2}} \right) + 8x^{2}} \right\rbrack}{\left( {1 - x^{2}} \right)^{4}}} \\
 & {= \frac{2\left( {1 - x^{2}} \right) + 8x^{2}}{\left( {1 - x^{2}} \right)^{3}}} \\
 & {= \frac{6x^{2} + 2}{\left( {1 - x^{2}} \right)^{3}}.}
\end{matrix}
$$

Para determinar os intervalos em que $f$ tem concavidade para cima e em que $f$ tem concavidade para baixo, primeiro precisamos encontrar todos os pontos $x$ em que $f^{''}(x) = 0$ ou $f^{''}(x)$ é indefinida. Como o numerador $6x^{2} + 2 \neq 0$ para qualquer $x,$ $f^{''}(x)$ nunca é zero. Além disso, $f^{''}$ não é indefinida para nenhum $x$ no domínio de $f.$ No entanto, como discutido anteriormente, $x = \text{\pm}1$ não estão no domínio de $f.$ Portanto, para determinar a concavidade de $f,$ dividimos o intervalo $\left( {\text{-}\infty,\infty} \right)$ nos três intervalos menores $\left( {\text{-}\infty,-1} \right),$ $\left( {-1,-1} \right),$ e $\left( {1,\infty} \right),$ e escolhemos um ponto de teste em cada um desses intervalos para calcular o sinal de $f^{''}(x)$ em cada um desses intervalos. Os valores $x = -2,$ $x = 0,$ e $x = 2$ são possíveis pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f^{''}(x) = \frac{6x^{2} + 2}{\left( {1 - x^{2}} \right)^{3}}$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,-1} \right)$ | $x = -2$ | $+ \text{/} - = \text{-}$ | $f$ tem concavidade para baixo. |
| $\left( {-1,-1} \right)$ | $x = 0$ | $+ \text{/} + = +$ | $f$ tem concavidade para cima. |
| $\left( {1,\infty} \right)$ | $x = 2$ | $+ \text{/} - = \text{-}$ | $f$ tem concavidade para baixo. |

Combinando todas essas informações, chegamos ao gráfico de $f$ mostrado a seguir. Observe que, embora $f$ mude de concavidade em $x = -1$ e $x = 1,$ não há pontos de inflexão em nenhum desses lugares, porque $f$ não é contínua em $x = -1$ ou $x = 1.$

### Ponto de verificação 4.28

Esboce o gráfico de $f(x) = \frac{\left( {3x + 5} \right)}{\left( {8 + 4x} \right)}.$

### Exemplo 4.30

#### Esboçando o gráfico de uma função racional com uma assíntota oblíqua

Esboce o gráfico de $f(x) = \frac{x^{2}}{\left( {x - 1} \right)}$

#### Solução

Passo 1. O domínio de $f$ é o conjunto de todos os números reais $x,$ exceto $x = 1.$

Passo 2. Encontre as interseções. Podemos ver que, quando $x = 0,$ $f(x) = 0,$ logo $\left( {0,0} \right)$ é a única interseção.

Passo 3. Calcule os limites no infinito. Como o grau do numerador é um a mais que o grau do denominador, $f$ deve ter uma assíntota oblíqua. Para encontrar a assíntota oblíqua, use a divisão longa de polinômios para escrever

$$
f(x) = \frac{x^{2}}{x - 1} = x + 1 + \frac{1}{x - 1}.
$$

Como $1\text{/}\left( {x - 1} \right)\rightarrow 0$ quando $x\rightarrow\text{\pm}\infty,$ $f(x)$ se aproxima da reta $y = x + 1$ quando $x\rightarrow\text{\pm}\infty.$ A reta $y = x + 1$ é uma assíntota oblíqua de $f.$

Passo 4. Para verificar assíntotas verticais, observe onde o denominador é zero. Aqui o denominador é zero em $x = 1.$ Observando ambos os limites laterais quando $x\rightarrow 1,$ encontramos

$$
\underset{x\rightarrow 1^{+}}{\text{lim}}\frac{x^{2}}{x - 1} = \infty\ \text{e}\ \underset{x\rightarrow 1^{-}}{\text{lim}}\frac{x^{2}}{x - 1} = \text{−}\infty.
$$

Portanto, $x = 1$ é uma assíntota vertical, e determinamos o comportamento de $f$ quando $x$ se aproxima de 1 pela direita e pela esquerda.

Passo 5. Calcule a primeira derivada:

$$
f'(x) = \frac{\left( {x - 1} \right)\left( {2x} \right) - x^{2}(1)}{\left( {x - 1} \right)^{2}} = \frac{x^{2} - 2x}{\left( {x - 1} \right)^{2}}.
$$

Temos $f'(x) = 0$ quando $x^{2} - 2x = x\left( {x - 2} \right) = 0.$ Portanto, $x = 0$ e $x = 2$ são pontos críticos. Como $f$ é indefinida em $x = 1,$ precisamos dividir o intervalo $\left( {\text{-}\infty,\infty} \right)$ nos intervalos menores $\left( {\text{-}\infty,0} \right),$ $\left( {0,1} \right),$ $\left( {1,2} \right),$ e $\left( {2,\infty} \right),$ e escolher um ponto de teste de cada intervalo para calcular o sinal de $f'(x)$ em cada um desses intervalos menores. Por exemplo, sejam $x = -1,$ $x = \frac{1}{2},$ $x = \frac{3}{2},$ e $x = 3$ os pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f'(x) = \frac{x^{2} - 2x}{\left( {x - 1} \right)^{2}} = \frac{x\left( {x - 2} \right)}{\left( {x - 1} \right)^{2}}$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,0} \right)$ | $x = -1$ | $\left( \text{-} \right)\left( \text{-} \right)\text{/} + = +$ | $f$ é crescente. |
| $\left( {0,1} \right)$ | $x = 1\text{/}2$ | $\left( \text{+} \right)\left( \text{-} \right)\text{/} + = \text{-}$ | $f$ é decrescente. |
| $\left( {1,2} \right)$ | $x = 3\text{/}2$ | $\left( \text{+} \right)\left( \text{-} \right)\text{/} + = \text{-}$ | $f$ é decrescente. |
| $\left( {2,\infty} \right)$ | $x = 3$ | $\left( \text{+} \right)\left( \text{+} \right)\text{/} + = +$ | $f$ é crescente. |

A partir dessa tabela, vemos que $f$ tem um máximo local em $x = 0$ e um mínimo local em $x = 2.$ O valor de $f$ no máximo local é $f(0) = 0$ e o valor de $f$ no mínimo local é $f(2) = 4.$ Portanto, $\left( {0,0} \right)$ e $\left( {2,4} \right)$ são pontos importantes no gráfico.

Passo 6. Calcule a segunda derivada:

$$
\begin{array}{cl}
{f^{''}(x)} & {= \frac{\left( {x - 1} \right)^{2}\left( {2x - 2} \right) - \left( {x^{2} - 2x} \right)\left( {2\left( {x - 1} \right)} \right)}{\left( {x - 1} \right)^{4}}} \\
 & {= \frac{\left( {x - 1} \right)\left\lbrack {\left( {x - 1} \right)\left( {2x - 2} \right) - 2\left( {x^{2} - 2x} \right)} \right\rbrack}{\left( {x - 1} \right)^{4}}} \\
 & {= \frac{\left( {x - 1} \right)\left( {2x - 2} \right) - 2\left( {x^{2} - 2x} \right)}{\left( {x - 1} \right)^{3}}} \\
 & {= \frac{2x^{2} - 4x + 2 - \left( {2x^{2} - 4x} \right)}{\left( {x - 1} \right)^{3}}} \\
 & {= \frac{2}{\left( {x - 1} \right)^{3}}.}
\end{array}
$$

Vemos que $f^{''}(x)$ nunca é zero nem indefinida para $x$ no domínio de $f.$ Como $f$ é indefinida em $x = 1,$ para verificar a concavidade basta dividir o intervalo $\left( {\text{-}\infty,\infty} \right)$ nos dois intervalos menores $\left( {\text{-}\infty,1} \right)$ e $\left( {1,\infty} \right),$ e escolher um ponto de teste de cada intervalo para calcular o sinal de $f^{''}(x)$ em cada um desses intervalos. Os valores $x = 0$ e $x = 2$ são possíveis pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f^{''}(x) = \frac{2}{\left( {x - 1} \right)^{3}}$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,1} \right)$ | $x = 0$ | $+ \text{/} - = \text{-}$ | $f$ tem concavidade para baixo. |
| $\left( {1,\infty} \right)$ | $x = 2$ | $+ \text{/} + = +$ | $f$ tem concavidade para cima. |

A partir das informações reunidas, chegamos ao seguinte gráfico para $f.$

### Ponto de verificação 4.29

Encontre a assíntota oblíqua de $f(x) = \frac{\left( {3x^{3} - 2x + 1} \right)}{\left( {2x^{2} - 4} \right)}.$

### Exemplo 4.31

#### Esboçando o gráfico de uma função com uma cúspide

Esboce o gráfico de $f(x) = \left( {x - 1} \right)^{2\text{/}3}.$

#### Solução

Passo 1. Como a função raiz cúbica está definida para todos os números reais $x$ e $\left( {x - 1} \right)^{2\text{/}3} = \left( \sqrt[3]{x - 1} \right)^{2},$ o domínio de $f$ é o conjunto de todos os números reais.

Passo 2: Para encontrar a interseção com o eixo $y,$ calcule $f(0).$ Como $f(0) = 1,$ a interseção com o eixo $y$ é $\left( {0,1} \right).$ Para encontrar a interseção com o eixo $x,$ resolva $\left( {x - 1} \right)^{2\text{/}3} = 0.$ A solução dessa equação é $x = 1,$ logo a interseção com o eixo $x$ é $\left( {1,0} \right).$

Passo 3: Como $\underset{x\rightarrow\text{\pm}\infty}{\text{lim}}\left( {x - 1} \right)^{2\text{/}3} = \infty,$ a função continua crescendo sem limite quando $x\rightarrow\infty$ e $x\rightarrow\text{-}\infty.$

Passo 4: A função não tem assíntotas verticais.

Passo 5: Para determinar onde $f$ é crescente ou decrescente, calcule $f'.$ Encontramos

$$
f'(x) = \frac{2}{3}\left( {x - 1} \right)^{-1\text{/}3} = \frac{2}{3\left( {x - 1} \right)^{1\text{/}3}}.
$$

Essa função não é zero em nenhum ponto, mas é indefinida quando $x = 1.$ Portanto, o único ponto crítico é $x = 1.$ Divida o intervalo $\left( {\text{-}\infty,\infty} \right)$ nos intervalos menores $\left( {\text{-}\infty,1} \right)$ e $\left( {1,\infty} \right),$ e escolha pontos de teste em cada um desses intervalos para determinar o sinal de $f'(x)$ em cada um desses intervalos menores. Sejam $x = 0$ e $x = 2$ os pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f'(x) = \frac{2}{3\left( {x - 1} \right)^{1\text{/}3}}$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,1} \right)$ | $x = 0$ | $+ \text{/} - = \text{-}$ | $f$ é decrescente. |
| $\left( {1,\infty} \right)$ | $x = 2$ | $+ \text{/} + = +$ | $f$ é crescente. |

Concluímos que $f$ tem um mínimo local em $x = 1.$ Calculando $f$ em $x = 1,$ descobrimos que o valor de $f$ no mínimo local é zero. Observe que $f'(1)$ é indefinida, então, para determinar o comportamento da função nesse ponto crítico, precisamos examinar $\underset{x\rightarrow 1}{\text{lim}}f'(x).$ Observando os limites laterais, temos

$$
\underset{x\rightarrow 1^{+}}{\text{lim}}\frac{2}{3\left( {x - 1} \right)^{1\text{/}3}} = \infty\ \text{e}\ \underset{x\rightarrow 1^{-}}{\text{lim}}\frac{2}{3\left( {x - 1} \right)^{1\text{/}3}} = \text{−}\infty.
$$

Portanto, $f$ tem uma cúspide em $x = 1.$

Passo 6: Para determinar a concavidade, calculamos a segunda derivada de $f\text{:}$

$$
f^{''}(x) = - \frac{2}{9}\left( {x - 1} \right)^{-4\text{/}3} = \frac{-2}{9\left( {x - 1} \right)^{4\text{/}3}}.
$$

Descobrimos que $f^{''}(x)$ está definida para todo $x,$ mas é indefinida quando $x = 1.$ Portanto, divida o intervalo $\left( {\text{-}\infty,\infty} \right)$ nos intervalos menores $\left( {\text{-}\infty,1} \right)$ e $\left( {1,\infty} \right),$ e escolha pontos de teste para calcular o sinal de $f^{''}(x)$ em cada um desses intervalos. Como fizemos anteriormente, sejam $x = 0$ e $x = 2$ os pontos de teste, como mostra a tabela a seguir.

| Intervalo | Ponto de teste | Sinal de $f^{''}(x) = \frac{-2}{9\left( {x - 1} \right)^{4\text{/}3}}$ | Conclusão |
|----|----|----|----|
| $\left( {\text{-}\infty,1} \right)$ | $x = 0$ | $\text{-}\text{/} + = \text{-}$ | $f$ tem concavidade para baixo. |
| $\left( {1,\infty} \right)$ | $x = 2$ | $\text{-}\text{/} + = \text{-}$ | $f$ tem concavidade para baixo. |

A partir dessa tabela, concluímos que $f$ tem concavidade para baixo em todos os pontos. Combinando todas essas informações, chegamos ao seguinte gráfico para $f.$

### Ponto de verificação 4.30

Considere a função $f(x) = 5 - x^{2\text{/}3}.$ Determine o ponto do gráfico em que se localiza uma cúspide. Determine o comportamento no infinito de $f.$
