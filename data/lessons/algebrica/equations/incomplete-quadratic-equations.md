# Equações Quadráticas Incompletas


## Definição

Uma equação quadrática é considerada incompleta quando um ou ambos os termos \(bx\) e \(c\) estão ausentes da forma padrão \(ax^2 + bx + c = 0\), desde que o termo \(ax^2\) esteja presente. Essas equações admitem métodos de resolução diretos que não exigem a fórmula quadrática nem a fatoração.


Quando tanto \(b\) quanto \(c\) são iguais a zero, a equação se reduz a:

\[ax^2 = 0, \quad a \neq 0\]

Dividindo ambos os lados por \(a\), que é não nulo por hipótese, obtemos \(x^2 = 0\), e a única solução real é \(x = 0\) para todo valor admissível de \(a\).

![Img. 1](svg/incomplete-quadratic-equations.svg)


> Graficamente, a equação representa uma parábola com vértice na origem \((0, 0)\), simétrica em relação ao eixo y. O gráfico tem concavidade para cima se \(a > 0\) e para baixo se \(a < 0\); o módulo de \(a\) determina a largura da parábola. Embora a equação tenha uma única solução, a função tem uma raiz dupla em \(x = 0\): o eixo x é tangente à parábola na origem.

## O caso b = 0

Quando \(b = 0\), a equação assume a forma:

\[ax^2 + c = 0, \quad a \neq 0,\\, c \neq 0\]

Isolando \(x^2\), obtemos:

\[x^2 = -\frac{c}{a}\]

A equação representa uma parábola simétrica em relação ao eixo y. Quando \(a\) e \(c\) têm sinais opostos, a quantidade \(-c/a\) é positiva e a equação tem duas soluções reais distintas:

\[x_{1,2} = \pm\sqrt{-\frac{c}{a}}\]

A parábola intersecta o eixo x em dois pontos simétricos em relação à origem. Quando \(a\) e \(c\) têm o mesmo sinal, a quantidade \(-c/a\) é negativa e a equação não tem soluções reais:

\[-\frac{c}{a} < 0 \implies x \notin \mathbb{R}\]

A parábola fica inteiramente acima ou abaixo do eixo x e não o intersecta.

## O caso c = 0

Quando \(c = 0\), a equação assume a forma:

\[ax^2 + bx = 0, \quad a \neq 0,\\, b \neq 0\]

Colocando \(x\) em evidência, obtemos \(x(ax + b) = 0\). Aplicando a propriedade do produto nulo, ou \(x = 0\) ou \(ax + b = 0\), e a equação tem duas soluções reais distintas:

\[x_1 = 0 \qquad x_2 = -\frac{b}{a}\]

## Exemplos

Considere a equação \(3x^2 = 0\). Como tanto \(b\) quanto \(c\) são zero, a única solução é \(x = 0\).


Considere a equação \(2x^2 - 8 = 0\). Esta é da forma \(ax^2 + c = 0\) com \(a = 2\) e \(c = -8\). Como \(a\) e \(c\) têm sinais opostos, existem duas soluções reais. Isolando \(x^2\), obtemos:

\[x^2 = \frac{8}{2} = 4\]

Extraindo a raiz quadrada de ambos os lados, obtemos as duas soluções:

\[x_{1,2} = \pm\sqrt{4} = \pm 2\]


Considere a equação \(x^2 + 5 = 0\). Aqui \(a = 1\) e \(c = 5\) têm o mesmo sinal, logo \(-c/a = -5 < 0\). A equação não tem soluções reais.


Considere a equação \(3x^2 - 6x = 0\). Esta é da forma \(ax^2 + bx = 0\) com \(a = 3\) e \(b = -6\). Colocando \(x\) em evidência, obtemos \(x(3x - 6) = 0\), e as duas soluções são:

\[x_1 = 0 \qquad x_2 = \frac{6}{3} = 2\]

## Um erro comum a evitar

Para equações da forma \(ax^2 + bx = 0\), um erro frequente consiste em dividir ambos os lados por \(x\) quando a equação está escrita como:

\[ax^2 = bx\]

Dividir por \(x\) não é uma operação válida aqui, pois \(x = 0\) é ele próprio uma solução e a divisão por zero é indefinida. Essa manipulação elimina a raiz \(x = 0\) e reduz a equação a uma equação linear, produzindo apenas a solução \(x = -b/a\). A abordagem correta é colocar \(x\) em evidência como fator comum, como mostrado acima.
