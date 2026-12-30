# Força hidrostática

**Força hidrostática:** A força sobre uma placa vertical é $F = \rho g \int y\, w(y)\, dy$, em que $y$ é a profundidade abaixo da superfície, $w(y)$ a largura da placa nessa profundidade e $\rho g$ o peso específico do fluido. A pressão cresce linearmente com a profundidade, de modo que a força é um momento de primeira ordem da largura.

## A pressão cresce com a profundidade

Na profundidade $y$ a pressão é $\rho g y$. Uma faixa horizontal fina de altura $dy$ e largura $w(y)$ tem área $w(y)\,dy$, então a força sobre ela é $\rho g\, y\, w(y)\, dy$. Somando as faixas, a força se torna a integral acima.

## Exemplo resolvido: uma placa retangular

1. Uma placa de 2 metros de largura tem o topo na profundidade 0 e a base na profundidade 3, com $\rho g = 10$.
2. A força é $10 \cdot 2 \int_0^3 y\,dy = 10 \cdot 2 \cdot 9/2 = 90$.
3. Se uma placa de 2 metros está entre as profundidades 1 e 3, a força é $10 \cdot 2\,(9 - 1)/2 = 80$.

## Por que a integral aparece

A pressão não é constante ao longo da placa, então multiplicar a área total por uma única pressão estaria errado. A integral pondera cada faixa pela sua profundidade, e é por isso que uma placa mais profunda sente mais força mesmo quando sua área não muda. A mesma fórmula com uma largura variável dá conta de triângulos, semicírculos e qualquer outra forma vertical.
