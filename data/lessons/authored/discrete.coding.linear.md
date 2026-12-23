# Códigos lineares

Um código linear é um subespaço vetorial de um espaço vetorial finito. O código de Hamming codifica quatro bits de mensagem em sete bits transmitidos e corrige um erro.

## O código de Hamming

O código de Hamming [7,4] tem quatro posições de mensagem e três posições de paridade. Cada bit de paridade verifica um subconjunto fixo dos bits de mensagem. As palavras-código resultantes são os vetores binários cujas verificações de paridade se anulam.

## Distância e correção de erros

A distância de Hamming entre duas palavras é o número de posições em que elas diferem. Um código com distância mínima três corrige um erro. A palavra-código mais próxima de uma palavra recebida é a única palavra-código a uma distância de no máximo um.

## Codificação de mensagens

Escreva os quatro bits de mensagem nas quatro primeiras posições. Calcule cada bit de paridade como a soma módulo dois das posições de mensagem a ele atribuídas. Os sete bits juntos formam a palavra-código.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
