# Multiplicadores de Lagrange

## Gradientes alinhados

Em um extremo de \(f\) sujeito a uma restrição \(g = c\), os dois gradientes são paralelos:

\[\nabla f = \lambda \nabla g.\]

Se não fossem, um pequeno deslocamento ao longo da curva de restrição ainda alteraria \(f\), de modo que o ponto não seria um extremo. A constante \(\lambda\) é o multiplicador, e ela mede o quanto o ótimo melhoraria se a restrição fosse relaxada.

## O método

Escreva as duas equações das derivadas parciais junto com a restrição e resolva. Maximizar \(xy\) sujeito a \(x + y = 10\) dá \(y = \lambda\), \(x = \lambda\) e, portanto, \(x = y = 5\), com valor máximo de 25.

Três equações em três incógnitas é o formato usual, e a restrição é uma delas: ela não é resolvida e substituída, é carregada junto.

## Por que a condição de tangência

A curva de restrição é um conjunto de nível de \(g\), então sua tangente é perpendicular a \(\nabla g\). Os conjuntos de nível de \(f\) são perpendiculares a \(\nabla f\). Um extremo ao longo da curva é um ponto em que a curva toca um conjunto de nível de \(f\) em vez de cruzá-lo, então as duas normais apontam na mesma direção, o que é novamente a condição de paralelismo.

Essa imagem geométrica também explica os casos de falha: um canto da restrição, ou um ponto em que \(\nabla g\) se anula, precisa ser verificado separadamente porque a tangente não está definida ali.
