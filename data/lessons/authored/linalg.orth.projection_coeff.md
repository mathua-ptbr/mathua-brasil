# Projeção sobre um vetor

## Projetando um vetor

A projeção de um vetor sobre uma direção é a parte dele que está ao longo dessa direção, e o restante é perpendicular a ela. Dividir um vetor nessas duas partes é uma das operações mais usadas no assunto.

A projeção é um múltiplo do vetor direção, e o multiplicador é o escalar pelo qual a projeção é descrita.

## A fórmula

Para um vetor \(v\) e uma direção \(u\), o escalar é

\[
c = \frac{v \cdot u}{u \cdot u},
\]

e a projeção é \(cu\). O numerador mede quanto de \(v\) aponta ao longo de \(u\) e o denominador corrige o comprimento de \(u\), e é por isso que a direção só precisa ser não nula, e não unitária.

## O que o coeficiente significa

O coeficiente é o comprimento da projeção medido em unidades do vetor direção, então ele não é o próprio comprimento, a menos que a direção seja um vetor unitário. Essa distinção é o erro usual em um cálculo: um coeficiente igual a três diz que a projeção é três cópias da direção.

Escolher uma direção unitária elimina o denominador, e é por isso que bases ortonormais tornam a aritmética da projeção trivial.
