# Convergência em medida

A convergência em medida diz que o conjunto onde uma sequência difere de seu limite por mais do que uma quantidade fixa encolhe até nada. É mais fraca que a convergência uniforme e não exige um limite quase em toda parte.

## A definição

Uma sequência converge em medida para \(f\) quando \(\mu(\{|f_n - f| > \varepsilon\}) \to 0\) para todo \(\varepsilon > 0\). Em \([0,1]\), as funções \(t^n\) tendem a 0 em medida, pois o conjunto onde \(t^n > 0,01\) é \((0,01^{1/n}, 1]\) e sua medida tende a 0.

## Quase em toda parte versus em medida

A convergência quase em toda parte implica convergência em medida em um espaço de medida finita. A recíproca falha. A "onda móvel" é a função indicadora de um intervalo de comprimento \(2^{-k}\) que desliza ao longo de \([0,1]\), e ela converge para 0 em medida. Todo ponto é coberto infinitas vezes, logo não há convergência pontual.

## Cauchy em medida

Uma sequência que é de Cauchy em medida tem uma subsequência que converge quase em toda parte. A onda móvel é de Cauchy em medida, e uma subsequência cujos intervalos encolhem em direção a um ponto fixo converge nesse ponto. A completude de \(L^1\) é provada por esse caminho.

A convergência em medida mede o tamanho da discordância, e não sua localização, e é esse tamanho que a integral consegue controlar.
