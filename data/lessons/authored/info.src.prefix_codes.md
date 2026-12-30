# Códigos unicamente decodificáveis e códigos livres de prefixo

Um código associa uma cadeia binária ou D-ária a cada símbolo da fonte. Códigos livres de prefixo proíbem que uma palavra-código seja prefixo de outra, de modo que a decodificação é instantânea, enquanto códigos unicamente decodificáveis exigem apenas que toda concatenação tenha uma única decomposição.

## Códigos livres de prefixo e unicamente decodificáveis

Seja $\mathcal C=\{c_1,\dots,c_M\}$ um conjunto de palavras-código sobre um alfabeto de tamanho $D$. O código é unicamente decodificável se toda concatenação finita de palavras-código tiver no máximo uma fatoração em palavras-código. Ele é livre de prefixo, também chamado de instantâneo, se nenhuma palavra-código $c_i$ for prefixo de uma palavra-código diferente $c_j$. Todo código livre de prefixo é unicamente decodificável, pois o decodificador lê bits até completar a primeira palavra-código e então reinicia. A recíproca é falsa: o código binário $\{0,01\}$ é unicamente decodificável, mas não é livre de prefixo.

## Representação em árvore e desigualdade de Kraft

Um código de prefixo binário corresponde às folhas de uma árvore binária enraizada em que os rótulos das arestas são 0 e 1. Uma palavra-código de comprimento $l$ ocupa uma fração $2^{-l}$ do intervalo unitário, de modo que os subintervalos de um código de prefixo são disjuntos e
$$\sum_i 2^{-l_i}\le 1.$$
A mesma desigualdade com $D^{-l_i}$ vale para um alfabeto $D$-ário. Reciprocamente, qualquer conjunto finito de inteiros positivos que satisfaça $\sum_i 2^{-l_i}\le 1$ pode ser realizado como um código de prefixo binário, atribuindo-se as folhas em ordem crescente de comprimento. A soma é igual a um exatamente para um código de prefixo completo.

## Decodificação e contagem de extensões

Um prefixo fixo de comprimento $l$ deixa $n-l$ bits livres em uma cadeia de comprimento $n$, de modo que exatamente $2^{n-l}$ cadeias de comprimento $n$ estendem esse prefixo. A condição de ser livre de prefixo significa que os conjuntos de extensões de palavras-código diferentes são disjuntos em todo comprimento $n$ suficientemente grande. Esse argumento de contagem demonstra a desigualdade de Kraft ao observar que o número total de extensões de comprimento $n$ de todas as $M$ palavras-código é $\sum_i 2^{n-l_i}\le 2^n$ para qualquer $n$ pelo menos igual ao comprimento máximo.

## Dedução

Uma palavra-código de comprimento $l_i$ fixa os primeiros $l_i$ bits, de modo que exclui $2^{n-l_i}$ extensões de comprimento $n$ para todo $n$ pelo menos igual ao comprimento máximo das palavras-código. A propriedade de ser livre de prefixo torna os conjuntos de extensões de palavras-código diferentes disjuntos. Como todas as extensões estão entre as $2^n$ cadeias binárias,
$$\sum_i 2^{n-l_i}\le 2^n\implies\sum_i 2^{-l_i}\le1.$$
Substituindo 2 por $D$, obtém-se a desigualdade de Kraft $D$-ária, e atribuir as folhas em ordem crescente de comprimento mostra que quaisquer inteiros positivos que satisfaçam a desigualdade podem ser realizados por um código de prefixo.

## Exemplo resolvido

Suponha que um código de prefixo binário tenha comprimentos de palavras-código 2, 2, 3. Sua soma de Kraft é
$$2^{-2}+2^{-2}+2^{-3}=\tfrac14+\tfrac14+\tfrac18=\tfrac58\le 1.$$
Multiplicando por $2^3=8$, obtém-se a soma inteira $2+2+1=5$, que é no máximo 8. Um código possível é $\{00,01,100\}$. A palavra-código de comprimento 2 se estende a $2^{5-2}=8$ cadeias binárias de comprimento 5, e as três palavras-código juntas se estendem a $8+8+4=20$ cadeias de comprimento 5 dentre 32, deixando folga porque o código não é completo. Para completá-lo, poderíamos acrescentar palavras-código de comprimentos 3, 3 ou um par de comprimentos 3 e 4.

## Contraexemplo

O conjunto $\{0,01\}$ é um contraexemplo à afirmação de que todo código unicamente decodificável é livre de prefixo. Ambas as palavras-código começam com 0, e o decodificador analisa um fluxo tomando 01 sempre que o próximo bit é 1 e tomando 0 apenas quando o próximo bit inicia outra palavra-código. Assim, a decomposição é única, mas 0 é prefixo de 01. Aplicar o critério da árvore diretamente a esse código deixaria de captar a distinção entre decodificação instantânea e mera decodificação única.

### Erro comum

Um erro comum é verificar apenas que nenhuma palavra-código é igual a um prefixo mais curto nos exemplos específicos de que se lembra, em vez de verificar todos os pares. Outro erro é supor que a igualdade de Kraft é necessária para um código de prefixo; a desigualdade já basta, e os códigos completos são o caso especial em que a soma é um.

## Conceitos relacionados

Esta aula se baseia em árvores e sequências típicas e leva à desigualdade de Kraft-McMillan, à codificação de Huffman e à codificação aritmética.
