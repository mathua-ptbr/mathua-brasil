# Quadratura de Gauss-Kronrod

Um par de Gauss-Kronrod adiciona nós a uma regra de Gauss para que as mesmas avaliações também forneçam uma estimativa de erro.

## O par embutido

Uma regra de Gauss-Kronrod 7-15 usa 15 nós. Sete deles são os nós de Gauss originais.

A regra de Kronrod de 15 nós fornece uma estimativa de ordem superior, enquanto o subconjunto de 7 nós fornece uma estimativa de ordem inferior.

As duas estimativas delimitam a integral verdadeira de perto quando a função é suave.

## A estimativa de erro

A diferença entre as estimativas de Kronrod e de Gauss estima o erro de quadratura. Uma diferença grande sinaliza que o intervalo precisa de refinamento.

As duas regras compartilham valores da função, então a estimativa de erro custa apenas as oito novas avaliações de Kronrod.

A estimativa não é um limitante rigoroso, mas é um indicador prático confiável.

## Custo composto

Com \(n\) painéis, cada painel usa 15 avaliações, então o total é \(15n\). Os painéis não compartilham nós, a menos que se encontrem em um extremo.

A quadratura adaptativa usa a estimativa de erro para dividir apenas os painéis que precisam.

O custo por painel é maior do que para a regra de Simpson, mas a estimativa de erro vem de graça.
