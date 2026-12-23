# Reflexões de Householder

Uma reflexão de Householder espelha um vetor em relação ao hiperplano perpendicular a uma direção escolhida. Ela é ortogonal, simétrica e tem determinante menos 1.

## Fórmula da reflexão

A matriz de Householder é a identidade menos 2 v v transposta dividido por v transposta v. Aplicá-la a x reflete x em relação ao hiperplano perpendicular a v. A fórmula preserva comprimentos e ângulos.

## Determinante

Uma reflexão de Householder é uma reflexão ortogonal em um hiperplano. Ela inverte a orientação, então seu determinante é menos 1. O resultado é independente do vetor v escolhido.

## Simetria

A matriz é simétrica porque v v transposta é simétrica. Ela também é sua própria inversa, então aplicar a reflexão duas vezes retorna o vetor original. A simetria é a verificação mais rápida de uma possível matriz de Householder.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
