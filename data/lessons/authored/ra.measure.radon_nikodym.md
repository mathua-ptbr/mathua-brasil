# O teorema de Radon-Nikodym

O teorema de Radon-Nikodym fornece uma densidade de uma medida em relação a outra. É a forma, na teoria da medida, de uma derivada.

## Continuidade absoluta

Uma medida \(\nu\) é absolutamente contínua em relação a \(\mu\) quando \(\mu(A) = 0\) implica \(\nu(A) = 0\), escrito \(\nu \ll \mu\). Se \(\nu\) é dada por uma densidade \(f\), então \(\nu(A) = \int_A f \, d\mu\), e a implicação é imediata.

## A densidade

Sob continuidade absoluta e sigma-finiteness, uma densidade existe. Tome \(\nu([a,b]) = \int_a^b 3t^2\,dt\) em \([0,1]\). A densidade é \(f(t) = 3t^2\), e \(\nu([0,1]) = 1\). A densidade é única a menos de igualdade em quase todo ponto, de modo que \(f\) e \(f + 1_{\{0\}}\) dão a mesma medida.

## Esperança condicional

A esperança condicional é uma derivada de Radon-Nikodym. Para uma variável uniforme em \([0,1]\) e a partição em \([0,1/2)\) e \([1/2,1]\), a esperança condicional é \(1/4\) no primeiro átomo e \(3/4\) no segundo. Cada valor é a média da variável sobre seu átomo.

O teorema nomeia a densidade que a continuidade absoluta promete, e a esperança condicional é sua instância mais usada.
