# Parada Opcional

Esta lição desenvolve a definição, o cálculo principal e a interpretação da ideia.

## Tempos de parada

Um tempo de parada é um tempo aleatório cujo valor pode ser determinado a partir das informações disponíveis até aquele momento. O primeiro instante em que uma caminhada aleatória atinge um nível é um tempo de parada, porque a cada passo você sabe se o nível foi atingido. Um tempo escolhido olhando para o futuro não é.

A parada opcional pergunta quando a identidade $E[X_T]=E[X_0]$ vale para um martingal $X$ e um tempo de parada $T$. A resposta não é automática: o processo parado deve ter bom comportamento, e as condições suficientes usuais limitam as variáveis paradas ou o tempo de parada.

## O cálculo da ruína do jogador

Uma caminhada aleatória simétrica sobre os inteiros começa em $k$ e para quando atinge zero ou $N$. A probabilidade de atingir $N$ antes de zero é

$$P=\frac{k}{N}.$$

O número esperado de passos até a absorção é $k(N-k)$. Ambos os resultados decorrem de martingais: a posição é um martingal, e o quadrado da posição menos a contagem de passos também é um martingal.

Essas fórmulas são uma verificação útil de uma simulação. Elas também mostram por que um jogo justo não pode gerar lucro em expectativa quando a regra de parada é honesta.

## Quando a identidade falha

A parada opcional pode falhar quando o tempo de parada é ilimitado ou a variável parada não é integrável. Um martingal que dobra a aposta após cada perda pode ser parado na primeira vitória com lucro garantido, mas a aposta esperada no tempo de parada é infinita, então as hipóteses não se verificam.

A lição prática é verificar as condições em vez de aplicar a identidade mecanicamente. Tempos de parada limitados e incrementos limitados são os casos seguros mais simples.
