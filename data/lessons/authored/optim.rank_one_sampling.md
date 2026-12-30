# Amostragem de posto um

Alguns objetivos são somas de termos de posto um, como na fatoração de matrizes. Amostrar uma linha ou coluna atualiza um bloco de fatores e deixa o outro fixo, o que torna cada passo barato.

## A estrutura dos termos

Cada observação contribui com um produto externo de uma característica de linha e uma característica de coluna. Um termo amostrado toca uma linha e uma coluna, de modo que o gradiente do passo é esparso nas matrizes de fatores.

## O passo

O gradiente amostrado é aplicado aos dois blocos tocados. As linhas não amostradas mantêm seus valores, o que torna a atualização barata e também é o que introduz o ruído de amostragem.

## A variância

A variância depende de quão irregularmente as observações cobrem a matriz. A amostragem uniforme é não viesada, mas lenta em dados assimétricos, e a amostragem ponderada pelas normas das linhas ou colunas é o remédio usual.

Para verificar seu entendimento, forme um produto externo, aplique o gradiente amostrado e espere assimetria proveniente da cobertura.

A amostragem de posto um mostra como a estrutura no objetivo, e não apenas no amostrador, controla o custo e o ruído de um método estocástico.
