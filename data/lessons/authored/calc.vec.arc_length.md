# Comprimento de arco de uma curva parametrizada

## A integral da velocidade

Ao percorrer uma curva parametrizada, a distância percorrida em um curto intervalo de tempo é a velocidade vezes o tempo, de modo que o comprimento do caminho é a integral da velocidade:

\[L = \int_a^b \sqrt{\left(\frac{dx}{dt}\right)^2 + \left(\frac{dy}{dt}\right)^2}\,dt.\]

O integrando é o comprimento do vetor velocidade, e é por isso que a fórmula vale para qualquer parametrização do mesmo caminho: reparametrizar altera a velocidade e o intervalo ao mesmo tempo, e os dois se cancelam.

## Parametrizações retilíneas

Para \(x = 3t\) e \(y = 4t\) com \(0 \le t \le 1\), a velocidade é constante e seu comprimento é \(\sqrt{9 + 16} = 5\). A integral de uma constante em um intervalo de comprimento 1 é essa constante, então o comprimento de arco é 5, o que concorda com a distância entre os pontos extremos.

Uma direção cujos dois catetos formam um triângulo retângulo com hipotenusa inteira, portanto, dá um comprimento inteiro, e esse é o lugar mais fácil para verificar a fórmula à mão.

## Por que a fórmula funciona

A curva é aproximada por pequenos segmentos de reta. Cada segmento tem comprimento aproximadamente \(\sqrt{(\Delta x)^2 + (\Delta y)^2}\); dividir por \(\Delta t\) e multiplicar por ele novamente transforma a soma em uma soma de Riemann para a velocidade, e a integral é o limite.

O mesmo raciocínio fornece o comprimento de arco de um gráfico, \(\int \sqrt{1 + (y')^2}\,dx\), escolhendo o próprio \(x\) como parâmetro.
