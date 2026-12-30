# Curvas Elípticas e a BSD

**Curva elíptica:** Uma cúbica não singular \(E: y^2 = x^3+ax+b\) cujo discriminante é não nulo, isto é, \(4a^3+27b^2\) é diferente de 0. Seus pontos formam um grupo abeliano sob a adição corda-tangente, e sobre os racionais esse grupo é finitamente gerado (Mordell-Weil).

## Resolvido: duplicação em y ao quadrado igual a x ao cubo menos 2

Tome \(E: y^2 = x^3-2\) e \(P = (3,5)\); duplique-o pelo coeficiente angular da tangente \(m = 3x^2/2y\):
1. Coeficiente angular em \(P\): \(m = 27/10\).
2. Novo \(x\): \(m^2-2x = 729/100-6 = 129/100\).
3. Reflita para o novo \(y\): \(m(x-x_{new})-y = (27/10)(171/100)-5 = -383/1000\).

Assim \(2P = (129/100, -383/1000)\) pertence a \(E\): a duplicação fabrica novos racionais genuínos a partir dos antigos.

## Resolvido: contagem de Hasse módulo 5

Tome \(E: y^2 = x^3+1\) sobre o corpo de 5 elementos e conte os pontos:
1. \(x = 0\) dá \(y^2 = 1\), logo \(y = 1, 4\): dois pontos.
2. \(x = 1\) dá \(y^2 = 2\): nenhuma solução (os quadrados módulo 5 são 0, 1, 4); \(x = 2\) dá \(y^2 = 9 = 4\), logo \(y = 2, 3\): dois pontos.
3. \(x = 3\) dá \(y^2 = 28 = 3\): nenhum; \(x = 4\) dá \(y^2 = 65 = 0\), logo \(y = 0\): um ponto; mais o ponto no infinito: 6 no total.

Assim a contagem é 6 contra \(p+1 = 6\): erro 0, dentro do limite de Hasse \(2\sqrt{5}\).

## Resolvido: posto zero e a BSD

Tome \(E: y^2 = x^3-x\) sobre os racionais:
1. Pontos racionais: \((-1,0)\), \((0,0)\), \((1,0)\), mais o infinito, cada um dobrando para o infinito.
2. Logo todo ponto racional é de torção: o posto é 0, sem ponto de ordem infinita.
3. A BSD prevê que \(L(E,1)\) é diferente de 0 para posto 0, e de fato é aproximadamente 0,66.

Assim, apenas torção força posto 0 enquanto o valor-L permanece não nulo: a BSD valendo no caso mais simples.
