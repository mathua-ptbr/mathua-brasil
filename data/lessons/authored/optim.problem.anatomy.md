# Anatomia de um problema de otimização

Um problema de otimização nomeia três coisas antes de pedir qualquer resultado: a quantidade que deve ser tornada pequena, as variáveis que podem variar e as regras que essas variáveis devem obedecer. Escrever as três separadamente é toda a habilidade, porque a maioria dos erros de modelagem é uma variável que nunca foi declarada ou uma restrição que foi silenciosamente omitida.

## Objetivo, variáveis e restrições

O objetivo é um único número calculado a partir das variáveis, e o solucionador o minimiza ou o maximiza. As variáveis carregam um domínio declarado, real, não negativo, inteiro ou binário, e esse domínio é uma restrição por si só. As restrições são igualdades ou inequações que todo ponto aceito deve satisfazer. Um modelo está completo quando cada símbolo do objetivo aparece na lista de variáveis e cada restrição da frase aparece como uma restrição.

## Classificando um modelo

A classificação segue a forma do objetivo e das restrições. Um objetivo linear com restrições lineares é um programa linear. Um objetivo quadrático com restrições lineares é um programa quadrático. Variáveis inteiras ou binárias tornam o modelo discreto. Um modelo com um produto de duas variáveis, ou uma variável em um denominador, é não linear. A classe decide qual algoritmo é legítimo, então o rótulo é uma afirmação sobre a estrutura, não sobre a dificuldade.

## Escrevendo um objetivo a partir de uma frase

Traduza a frase por etapas. Nomeie a decisão, atribua um símbolo e uma unidade. Escreva a quantidade que a frase quer reduzir ou aumentar como uma soma de contribuições por unidade. Em seguida, escreva cada restrição como uma inequação com um sentido que corresponda ao enunciado, no máximo, no mínimo ou exatamente. Verifique as unidades de cada termo no objetivo e em cada restrição, porque uma incompatibilidade ali geralmente significa um fator de conversão ausente, e não uma fórmula errada.

Um modelo que declara o objetivo, os domínios das variáveis e as restrições pode ser verificado por outra pessoa. Um modelo que declara apenas uma fórmula não pode, porque o leitor precisa adivinhar quais símbolos eram livres e quais regras eram pretendidas.
