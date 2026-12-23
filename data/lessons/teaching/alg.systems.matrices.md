# Resolvendo Sistemas com Matrizes

**Matriz aumentada:** um arranjo retangular que contém os coeficientes de um sistema linear com as constantes em uma coluna extra, reduzido por operações elementares sobre linhas para resolver o sistema.

## Construindo a matriz aumentada

Cada equação contribui com uma linha, com o coeficiente de cada variável em sua própria coluna e a constante na coluna aumentada mais à direita. Variáveis ausentes recebem um zero, o que mantém as colunas alinhadas, e a barra vertical separa os coeficientes das constantes. Uma vez que o sistema esteja nessa forma, as próprias variáveis ficam ausentes do trabalho, e apenas os números são manipulados.

## Operações elementares sobre linhas

Três operações preservam o conjunto solução: trocar duas linhas, multiplicar uma linha por uma constante não nula e somar um múltiplo de uma linha a outra. Elas correspondem a reordenar equações, multiplicar uma equação por uma constante e somar um múltiplo de uma equação a outra. Reduzir à forma escalonada com essas operações transforma o sistema em um que é resolvido por substituição regressiva, e reduzir ainda mais à forma escalonada reduzida permite ler a solução diretamente.

## Interpretando o resultado

A matriz reduzida indica claramente se o sistema tem uma solução, nenhuma ou infinitas. Um pivô em cada coluna de variável fornece uma única solução; uma linha de zeros na parte dos coeficientes com uma constante não nula indica uma impossibilidade e não fornece nenhuma solução; e um pivô ausente fornece uma variável livre e, portanto, infinitas soluções. A matriz revela a geometria do sistema em um único olhar.
