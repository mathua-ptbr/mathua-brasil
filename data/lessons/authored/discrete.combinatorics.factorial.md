# Fatoriais

## Definição

Para um número inteiro \(n \ge 1\), o **fatorial** \(n!\) é o produto de todos os números inteiros de 1 até \(n\):

\[n! = 1 \times 2 \times \cdots \times n\]

Assim, \(3! = 1 \times 2 \times 3 = 6\) e \(5! = 120\). O produto vazio é definido como \(0! = 1\), que é o valor que faz as fórmulas de contagem abaixo funcionarem para o caso vazio, e não uma convenção inventada por si só.

## Contagem de arranjos

Um fatorial conta *ordenações*. O número de maneiras de organizar \(n\) objetos distintos em uma fila é \(n!\): escolha qual objeto vem primeiro, \(n\) maneiras, depois qual vem em segundo, \(n-1\) maneiras, e assim por diante até 1, e o princípio multiplicativo multiplica todas elas.

Cinco livros distintos podem ser organizados em uma estante de \(5! = 120\) ordens. Acrescente um livro e a contagem é multiplicada por 6, porque o sexto livro pode ser inserido em qualquer uma das seis lacunas de cada ordem existente.

## Crescimento

Os fatoriais crescem mais rápido do que qualquer potência fixa ou exponencial de \(n\), e é por isso que eles aparecem como o fator divisor em toda fórmula de contagem que trata alguns objetos como idênticos. Comparar \(10! = 3.628.800\) com \(2^{10} = 1024\) mostra a diferença desde cedo; em \(20!\) o valor já ultrapassou \(2,4 \times 10^{18}\).

Como o crescimento é tão rápido, conte com a fórmula e simplifique antes de multiplicar, em vez de calcular um fatorial e dividir depois.
