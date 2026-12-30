# A lacuna do ponto de sela

A lacuna do ponto de sela mede o quão longe um par está do equilíbrio. É a pior melhoria que qualquer um dos jogadores poderia obter movendo-se sozinho, de modo que uma lacuna pequena certifica que o par é quase ótimo.

## A definição

A lacuna é o máximo sobre o segundo bloco do valor menos o mínimo sobre o primeiro bloco, avaliados no par candidato. Ambos os termos são otimizações de um único bloco, de modo que a lacuna frequentemente pode ser limitada sem resolver o problema completo.

## Certificação

Uma lacuna abaixo de uma tolerância prova que o par candidato está dentro dessa tolerância do valor de equilíbrio, para qualquer função, convexa ou não. Isso faz da lacuna uma regra de parada que não pressupõe que o método converge.

## Calculando a lacuna

Para um problema bilinear, os dois máximos de um único bloco são programas lineares, de modo que a lacuna é computável exatamente. Para uma função convexa-côncava geral, os dois termos exigem uma pequena resolução interna, e esse custo é o preço de um certificado.

Para verificar seu entendimento, maximize sobre o segundo bloco, limite a distância ao equilíbrio e resolva dois problemas de um único bloco.

A lacuna do ponto de sela transforma uma afirmação de convergência em um número, e um número pode ser verificado.
