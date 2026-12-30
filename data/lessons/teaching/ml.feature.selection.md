# Seleção de atributos

## Por que selecionar atributos

A seleção de atributos remove entradas que adicionam ruído, custo ou redundância. Um conjunto menor de atributos pode melhorar a generalização, reduzir o custo de medição e tornar um modelo mais fácil de explicar.

Os métodos de filtro classificam os atributos por uma estatística calculada sem um modelo. Os métodos de invólucro (wrapper) treinam repetidamente um modelo em subconjuntos candidatos. Os métodos embutidos selecionam atributos como parte do ajuste, como o lasso faz por meio de sua penalização.

## Busca em subconjuntos

O número de subconjuntos de d atributos é 2 elevado a d, de modo que a busca exaustiva se torna impraticável rapidamente. A seleção para frente adiciona um atributo por vez, e a eliminação para trás remove um por vez.

O número de pares distintos entre d atributos é d vezes d menos um dividido por dois, que é o custo de construir um ranqueamento completo de correlação par a par.

## Colinearidade

O fator de inflação da variância mede o quanto a variância de um coeficiente estimado cresce porque um atributo está linearmente relacionado aos demais. Ele é igual a um dividido por um menos a correlação múltipla ao quadrado desse atributo em relação aos outros.

Valores próximos de um indicam pouca colinearidade, enquanto valores grandes sinalizam que o coeficiente é mal determinado e que o atributo pode ser redundante.
