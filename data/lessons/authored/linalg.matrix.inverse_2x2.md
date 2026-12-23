# A inversa de uma matriz dois por dois

## A fórmula para matrizes dois por dois

Para uma matriz com entradas \(a\), \(b\), \(c\) e \(d\), a inversa é

\[
A^{-1} = \frac{1}{ad - bc}\begin{pmatrix} d & -b \\ -c & a \end{pmatrix}.
\]

As entradas da diagonal trocam de posição, as outras duas mudam de sinal, e tudo é dividido pelo determinante.

## Por que o determinante divide

O determinante mede o quanto a matriz escala a área. Sua inversa precisa desfazer essa escala, então ela carrega o inverso (recíproco), e quando o determinante é zero não há escala a desfazer, porque a matriz colapsou o plano sobre uma reta.

É por isso que um determinante nulo significa que não existe inversa, e isso não é um caso especial, mas sim a aritmética da fórmula deixando de fazer sentido.

## Inversas de matrizes maiores

Para matrizes maiores não há uma fórmula comparável para memorizar: a inversa é encontrada por escalonamento, e o determinante é um dos números que o processo produz, em vez de algo pelo qual se divide logo no início.

Vale a pena conhecer o caso dois por dois de cor, porque ele aparece constantemente e porque o comportamento do método geral fica visível nele.
