# Interpolação de Hermite

## Igualando Valores e Inclinações

A interpolação de Hermite iguala tanto o valor quanto a derivada de uma função em cada nó. Dois nós fornecem, portanto, quatro condições, o suficiente para determinar um polinômio cúbico de forma única.

A informação extra da derivada faz com que o interpolante siga a direção local dos dados em vez de apenas passar pelos pontos. É por isso que as curvas de Hermite parecem suaves nas junções em computação gráfica e em planejamento de movimento.

Os dados são escritos como nós repetidos em uma tabela de diferenças divididas. Repetir um nó permite que a tabela codifique uma derivada no mesmo arcabouço usado para a interpolação comum.

## Diferenças Divididas com Repetição

A tabela de diferenças divididas é construída exatamente como antes, exceto que um nó repetido usa a derivada no lugar do quociente usual. Cada repetição eleva a ordem da derivada que pode ser igualada.

Para dois nós com uma derivada cada, a tabela tem quatro entradas ao longo da diagonal. O polinômio resultante tem grau no máximo três e reproduz todas as quatro condições.

O termo de erro contém um produto sobre os nós, com cada nó aparecendo tantas vezes quantas forem as condições impostas nele. Isso explica por que a informação da derivada melhora a precisão nas proximidades dos nós.

## Erro e Exemplos

O erro de interpolação é proporcional à derivada seguinte da função e ao produto das distâncias aos nós. Repetir um nó efetivamente eleva ao quadrado o seu fator de distância, o que geralmente reduz o erro nas proximidades.

Um exemplo comum iguala posição e velocidade no início e no fim de um intervalo. A cúbica resultante é a mesma curva usada para trajetórias suaves de câmera e animação por quadros-chave.

A interpolação de Hermite também é o bloco de construção das splines cúbicas. Uma spline acrescenta a continuidade das derivadas segundas nas junções, o que transforma uma coleção de peças locais de Hermite em uma curva globalmente suave.
