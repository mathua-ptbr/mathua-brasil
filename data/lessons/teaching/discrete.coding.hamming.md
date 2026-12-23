# Códigos de Hamming

## Paridade e Redundância

Um código de Hamming protege m bits de dados adicionando r bits de paridade. Os bits de paridade são colocados em posições que são potências de dois e cada um cobre um padrão diferente de posições.

O receptor recalcula as verificações de paridade. O padrão de falhas, chamado de síndrome, identifica a posição de um único bit invertido, que pode então ser corrigido.

A redundância é o preço da correção: a palavra transmitida é mais longa do que os dados que ela carrega.

## Escolha do Número de Bits de Paridade

Os r bits de paridade devem ser capazes de nomear cada uma das m + r posições mais o caso sem erro, então a condição é 2 elevado a r pelo menos m + r + 1.

Para tamanhos pequenos de dados, o menor r válido pode ser encontrado testando r igual a um, dois, três e assim por diante. O comprimento resultante do código é m + r.

Um código com distância mínima três corrige um erro, porque a palavra recebida está sempre mais próxima de uma única palavra-código.

## Palavras-código e Correção

Um código de Hamming sistemático mantém os bits de dados em sua ordem original e insere bits de paridade entre eles. Um código não sistemático os mistura, mas o número de palavras-código continua sendo 2 elevado a m.

A distância mínima do código determina quantos erros podem ser detectados e corrigidos. A distância d corrige o piso de (d - 1)/2 erros.

Essas contagens permitem comparar códigos por taxa e por proteção sem listar cada palavra-código.
