# O método do extragradiente

Um passo de gradiente simples em um problema de sela pode divergir porque os dois blocos empurram o iterado ao redor do equilíbrio. O método do extragradiente dá primeiro um passo de teste, calcula o gradiente nesse ponto e dá o passo a partir do ponto original com o gradiente do teste.

## As duas avaliações

O método calcula um gradiente no iterado atual e se move para um ponto de teste. Em seguida, recalcula o gradiente no ponto de teste e aplica essa direção ao iterado original. O ponto de teste nunca é mantido.

## O argumento de estabilidade

Para um operador monótono, a avaliação extra remove o excesso rotacional que faz um único passo divergir. A convergência vale para qualquer passo abaixo do inverso da constante de Lipschitz, sem a necessidade de um passo menor para o caso de sela.

## O custo

Cada iteração paga duas avaliações de gradiente e um ponto extra na memória. Em um contexto distribuído ou caro, essa duplicação importa, e variantes otimistas recuperam boa parte da estabilidade com uma única avaliação.

Para verificar seu entendimento, calcule o gradiente atual, suponha um operador monótono e pague duas avaliações.

O extragradiente compra estabilidade ao custo de um gradiente extra por passo, e é o método de referência com o qual solucionadores de sela mais baratos são comparados.
