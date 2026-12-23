# Densidades Condicionais

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Condicionar a um valor contínuo

Para variáveis conjuntamente contínuas, a densidade condicional de $X$ dado $Y=y$ é

$$f_{X\mid Y}(x\mid y)=\frac{f_{X,Y}(x,y)}{f_Y(y)},$$

desde que a densidade marginal $f_Y(y)$ seja positiva. A definição espelha a probabilidade condicional, mas o denominador é uma densidade, e não uma probabilidade.

Como o evento condicionante tem probabilidade zero, a densidade condicional é definida como um limite. A fórmula é a forma prática: divida a densidade conjunta pela densidade marginal no valor fixado de $Y$.

## Uma média condicional

A esperança condicional dado $Y=y$ é

$$E[X\mid Y=y]=\int x\,f_{X\mid Y}(x\mid y)\,dx.$$

Para uma distribuição condicional uniforme em um intervalo, a média é o ponto médio. Por exemplo, se $X$ é uniforme no intervalo de zero a $y$, a média condicional é $y/2$. A resposta depende de $y$, então a média condicional é uma função do valor condicionante.

Uma probabilidade condicional é obtida da mesma forma, integrando a densidade condicional sobre o evento de interesse.

## Independência por meio das densidades

Duas variáveis contínuas são independentes exatamente quando sua densidade conjunta se fatora:

$$f_{X,Y}(x,y)=f_X(x)f_Y(y)$$

para quase todo par. De modo equivalente, a densidade condicional de $X$ dado $Y=y$ não depende de $y$.

Um suporte retangular com densidade conjunta constante é o caso independente mais simples. Um suporte triangular geralmente sinaliza dependência, porque o intervalo admissível de uma variável muda com a outra.
