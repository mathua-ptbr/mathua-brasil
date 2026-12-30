# O Método do Gradiente Conjugado

## Formas Quadráticas

Um sistema simétrico positivo definido é equivalente a minimizar uma função quadrática. O gradiente dessa função é o resíduo do sistema linear.

As curvas de nível da quadrática são elipses cujos eixos são os autovetores da matriz. O número de condição mede o quanto essas elipses estão alongadas.

O gradiente conjugado escolhe direções de busca que são ortogonais em relação à matriz. Essa condição impede que o método desfaça o trabalho realizado nas direções anteriores.

## Direções Conjugadas

Duas direções são conjugadas quando seu produto interno através da matriz é zero. Um conjunto de direções conjugadas pode ser percorrido uma a uma sem revisitar componentes anteriores da solução.

O método constrói essas direções a partir dos resíduos. Cada nova direção é uma combinação do resíduo atual com a direção anterior, o que mantém o armazenamento em poucos vetores.

Em aritmética exata, o método atinge a solução em no máximo n passos para uma matriz n por n. Erros de arredondamento geralmente exigem algumas iterações extras.

## O Algoritmo

Cada iteração calcula um comprimento de passo, atualiza a solução e o resíduo e, em seguida, calcula uma nova direção. O custo é um produto matriz-vetor mais algumas operações vetoriais.

A norma do resíduo decresce monotonicamente, o que fornece um teste de parada prático. Um pré-condicionador pode ser aplicado para melhorar a distribuição dos autovalores e reduzir o número de iterações.

O gradiente conjugado é o método de escolha para sistemas simétricos positivos definidos grandes e esparsos. Ele nunca forma uma fatoração, de modo que o uso de memória permanece linear no número de entradas não nulas.
