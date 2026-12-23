# Resíduos em polos simples

O **resíduo** de uma função em um polo é o coeficiente de \((z - z_0)^{-1}\) em sua série de Laurent nesse ponto. Em um **polo simples**, aquele em que esse termo é o mais singular, o coeficiente tem uma fórmula de uma linha: \(\operatorname{Res}(f, z_0) = \lim_{z\to z_0} (z - z_0)f(z)\).

## A fórmula do limite

Se \(f(z) = \frac{g(z)}{z - z_0}\) com \(g\) analítica e não nula em \(z_0\), então multiplicar por \(z - z_0\) deixa \(g(z)\), e o limite é \(g(z_0)\). Esse é o resíduo.

A fórmula exige que o polo seja simples: se \(f\) tem \(1/(z-z_0)^2\), multiplicar por \(z-z_0\) ainda deixa um polo e o limite não existe.

## Por que polos simples são fáceis

O resíduo é o coeficiente que sobrevive à integral do teorema dos resíduos, então calculá-lo é o passo que transforma uma integral de contorno em aritmética. Para um polo simples não é necessária nenhuma expansão em série, apenas uma substituição.

Para uma função racional \(\frac{P(z)}{Q(z)}\) com um zero simples de \(Q\) em \(z_0\), o resíduo é \(\frac{P(z_0)}{Q'(z_0)}\), que é o mesmo limite na forma de quociente.

## Um resíduo resolvido

Tome \(f(z) = \frac{5z+i}{z - (1+i)}\), que tem um polo simples em \(z_0 = 1+i\). O resíduo é o numerador em \(z_0\): \(5(1+i) + i = 5 + 6i\).

A verificação é a definição: \((z - (1+i))f(z) = 5z + i\) em todos os pontos exceto no polo, e seu limite ali é \(5 + 6i\).
