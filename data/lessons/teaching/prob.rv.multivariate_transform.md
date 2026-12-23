# Transformações de Vetores Aleatórios

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## O Jacobiano

Uma transformação de um vetor de variáveis para outro altera a densidade pelo valor absoluto do determinante jacobiano. Se $u=T(x)$ é injetora e diferenciável, então

$$f_U(u)=f_X(T^{-1}(u))\left|\det \frac{\partial x}{\partial u}\right|.$$

O determinante mede o quanto um pequeno volume é esticado ou comprimido. Um fator maior que um dilui a densidade, e um fator menor que um a concentra.

Para uma aplicação linear $u=Ax$, o jacobiano é a matriz constante $A$, então a densidade é multiplicada por $1/|\det A|$.

## Mudanças lineares de variável

Um cisalhamento tem determinante um, então preserva a densidade. Uma escala diagonal por $a$ e $b$ tem determinante $ab$, então as áreas são multiplicadas por $ab$ e as densidades são divididas por $ab$.

Uma rotação tem determinante um e preserva a área, e é por isso que uma densidade normal rotacionada mantém a mesma constante de normalização. Uma reflexão tem determinante menos um, mas o valor absoluto elimina o sinal.

O suporte também deve ser transformado. Uma fórmula de densidade sem a nova região de suporte está incompleta.

## Somas e diferenças

A aplicação de $(X,Y)$ para $(S,D)=(X+Y,X-Y)$ tem determinante jacobiano dois em valor absoluto, então a densidade conjunta do par é metade da densidade original expressa nas novas variáveis.

Para variáveis independentes, a densidade marginal da soma é a convolução. O método de transformação recupera esse resultado e o estende a pares de funções que não são simplesmente uma soma.

Quando a aplicação não é injetora, divida o domínio em partes nas quais ela é, transforme cada parte e some as densidades resultantes.
