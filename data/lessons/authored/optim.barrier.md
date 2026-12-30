# Método da barreira logarítmica

Um método de barreira mantém os iterados estritamente dentro da região viável ao adicionar um termo logarítmico que cresce sem limite na fronteira. Diminuir o parâmetro de barreira traça um caminho de minimizadores interiores em direção ao ótimo com restrições. O método é naturalmente adequado a inequações e produz iterados estritamente viáveis ao longo de todo o processo.

## Avaliando uma barreira

Adicione ao objetivo menos o parâmetro de barreira vezes o logaritmo de cada folga. O termo é finito dentro da região e tende ao infinito na fronteira, de modo que um minimizador não pode se aproximar demais da fronteira. O parâmetro de barreira controla quão forte é essa repulsão.

## Dando um passo de barreira

Para um parâmetro fixo, minimize o objetivo de barreira a partir de um ponto estritamente interior. O resultado é o próximo ponto no caminho central. Reduzir o parâmetro e repetir move o caminho em direção à fronteira e ao ótimo com restrições.

## Testando o caminho central

O caminho central é o conjunto de minimizadores conforme o parâmetro varia. Um ponto está nele quando o gradiente do objetivo de barreira se anula. A lacuna de dualidade em um ponto de barreira é limitada pelo parâmetro vezes o número de inequações, o que fornece uma regra de parada computável.

As barreiras substituem uma fronteira rígida por uma repulsão suave. Elas são a ideia dos métodos de ponto interior, e o cronograma do parâmetro é o que conecta o interior à solução.
