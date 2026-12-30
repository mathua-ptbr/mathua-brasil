# A derivada de uma curva parametrizada

Uma curva parametrizada descreve um caminho dando cada coordenada como função de uma terceira variável, \(t\), e é por isso que ela pode apresentar laços e trechos verticais que um gráfico não consegue.

## Dividindo as derivadas

Para \(x = x(t)\) e \(y = y(t)\), a inclinação do caminho é

\[\frac{dy}{dx} = \frac{dy/dt}{dx/dt},\]

que é a regra da cadeia lida ao contrário. A derivada em \(t\) é uma velocidade, e a inclinação é a razão entre a velocidade vertical e a velocidade horizontal.

## A inclinação em um ponto

Para \(x = t^2\) e \(y = t^3\) temos \(dx/dt = 2t\) e \(dy/dt = 3t^2\), logo \(dy/dx = 3t/2\). Em \(t = 2\) a inclinação é 3, e em \(t = -2\) é \(-3\): os dois pontos têm as mesmas coordenadas, e o caminho passa por eles com inclinações opostas.

## Curvas que um gráfico não consegue representar

Uma circunferência parametrizada como \(x = \cos t\), \(y = \sin t\) tem \(dy/dx = -\cot t\), que não está definida onde \(\sin t = 0\), ainda que a circunferência seja lisa nesses pontos: neles a reta tangente é vertical, de modo que a inclinação não existe e a parametrização é a descrição honesta. Essa é a razão prática para parametrizar: o caminho conserva sua reta tangente onde \(dy/dx\) não existe.
