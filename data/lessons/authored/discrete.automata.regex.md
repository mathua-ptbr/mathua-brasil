# Expressões regulares e autômatos finitos

Expressões regulares e autômatos finitos descrevem as mesmas linguagens. Um AFD pode ser convertido em uma expressão regular pela eliminação de estados, e uma expressão regular pode ser convertida em um AFN.

## AFDs e linguagens regulares

Um autômato finito determinístico tem uma transição por estado e por letra. A linguagem que ele aceita é regular. Contar palavras aceitas de um comprimento fixo é um problema de contagem de caminhos no grafo de transições.

## Contagem de palavras por comprimento

Comece com um caminho no estado inicial e propague as contagens pelas transições. Após o número exigido de letras, some as contagens nos estados de aceitação. Somar ao longo dos comprimentos dá o número de palavras aceitas até um limite.

## Testes de pertinência

Execute o AFD a partir do estado inicial, seguindo uma transição por letra. A palavra é aceita exatamente quando o estado final é de aceitação. Esse teste é determinístico e leva tempo proporcional ao comprimento da palavra.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
