# Estabilidade de um Algoritmo

**Estabilidade reversa:** um algoritmo é reversamente estável quando a resposta que ele retorna é a resposta exata de um problema próximo, cujos dados diferem dos dados fornecidos por uma pequena quantidade relativa.

## Empurrando o erro de volta para os dados

Em vez de perguntar quão distante a resposta calculada está da verdadeira, a estabilidade reversa pergunta qual problema próximo a resposta resolve exatamente. Se esse problema estiver dentro de uma pequena perturbação relativa do original, o algoritmo fez o melhor que um método de precisão finita pode fazer. A distância entre a resposta e a verdade é então governada pelo número de condição.

## Resolvido: uma acumulação de arredondamento

Somar números em uma ordem diferente dá respostas ligeiramente diferentes, mas cada soma parcial calculada é a soma exata de uma lista ligeiramente perturbada dos mesmos números. O algoritmo é reversamente estável; a variação entre as ordens reflete a condição da soma, que é amena quando os termos têm um único sinal e pior quando eles se cancelam.

## Por que é o padrão correto

A estabilidade reversa separa a parte do erro que um algoritmo controla da parte que o problema impõe. Um método reversamente estável aplicado a um problema bem condicionado tem erro relativo próximo do épsilon de máquina, que é o melhor possível. Em um problema mal condicionado, mesmo um método reversamente estável é impreciso, e a culpa recai sobre o problema.
