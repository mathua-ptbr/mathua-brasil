# O caminho central

O caminho central é a curva de pontos que minimizam um objetivo penalizado por barreira à medida que o parâmetro de barreira diminui. Ele transforma um problema com restrições de desigualdade em uma sequência de problemas suaves.

## A família de barreiras

Para um problema com m desigualdades, o objetivo de barreira é f(x) menos mu vezes a soma dos logaritmos das folgas. Cada mu positivo fornece um ponto sobre o caminho, e o ponto se desloca à medida que mu varia.

## Acompanhando o parâmetro

Reduzir mu empurra o ponto em direção à fronteira e em direção ao ótimo com restrições. A lacuna de dualidade ao longo do caminho é limitada por m mu, de modo que um parâmetro pequeno certifica uma lacuna pequena.

## Lendo um ponto

Em um ponto do caminho, o gradiente da barreira se anula. A estimativa do multiplicador é mu dividido pela folga correspondente, e é por isso que os multiplicadores crescem à medida que as folgas diminuem.

Para verificar seu entendimento, escreva o objetivo de barreira, preveja a direção do movimento e resolva a equação de estacionariedade.

Os métodos de caminho central trocam um problema difícil com restrições por uma sequência de problemas suaves sem restrições.
