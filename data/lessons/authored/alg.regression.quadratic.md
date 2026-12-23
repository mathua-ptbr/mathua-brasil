# Regressão quadrática

A regressão quadrática ajusta uma parábola \(y = ax^2 + bx + c\) a um conjunto de pontos. Os três coeficientes são escolhidos de modo que as distâncias verticais ao quadrado dos pontos até a curva sejam as menores possíveis.

## O coeficiente principal

O coeficiente \(a\) controla a curvatura e a direção da abertura. Um \(a\) positivo abre para cima, um \(a\) negativo abre para baixo, e uma magnitude maior torna a parábola mais estreita.

Em um ajuste por mínimos quadrados, o coeficiente é encontrado resolvendo as equações normais. As equações vêm de igualar a zero as derivadas parciais do erro quadrático, o que produz uma equação linear para cada coeficiente.

Quando os dados estão exatamente sobre uma parábola, o ajuste recupera os coeficientes sem erro. Substituir quaisquer três pontos não colineares determina uma única parábola, e os demais pontos devem concordar com ela.

## O termo constante

O termo constante é o valor ajustado em \(x = 0\). Se os dados incluírem o ponto \((0, y_0)\), o termo constante é \(y_0\) em um ajuste exato.

O termo constante não descreve o vértice nem a curvatura. Ele apenas fixa a altura em que a parábola cruza o eixo y, e deslocar todos os valores de y por uma constante desloca \(c\) na mesma quantidade.

Para os pontos \((-1, 0)\), \((0, -3)\) e \((1, -4)\), o ajuste exato tem \(c = -3\). Os outros coeficientes então decorrem das duas equações restantes.

## Um valor previsto

A previsão substitui uma nova entrada na equação ajustada. Para uma função quadrática, a aritmética é um quadrado, um produto e uma adição.

Com \(y = 2x^2 - 3x + 1\), a previsão em \(x = 4\) é \(2 \times 16 - 3 \times 4 + 1 = 21\). A mesma equação dá 1 em \(x = 0\) e 0 em \(x = 1\).

Uma previsão vale tanto quanto o modelo. Uma parábola pode ajustar bem um padrão curvo dentro do intervalo dos dados e ainda enganar fora dele, então a extrapolação precisa de uma razão além dos valores dos coeficientes.
