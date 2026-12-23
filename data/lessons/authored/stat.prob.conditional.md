# Probabilidade condicional

## Restringindo a uma condição

A probabilidade condicional é a probabilidade de um evento dado que outro já ocorreu. A condição restringe a atenção à parte do espaço amostral em que ela se verifica, de modo que toda probabilidade é recalculada dentro desse espaço menor.

Escrever a condição como uma divisão por sua probabilidade é o que realiza a restrição: os resultados em que a condição não se verifica são divididos e saem de consideração.

## A razão entre duas probabilidades

A probabilidade condicional de A dado B é a probabilidade de ambos dividida pela probabilidade da condição:

\[
P(A \mid B) = \frac{P(A \text{ e } B)}{P(B)}.
\]

O numerador é a parte do espaço da condição em que A também se verifica, e o denominador reescala para que o espaço da condição se torne o espaço todo.

## Por que a ordem importa

Condicionar a um evento não é o mesmo que condicionar ao outro: a chance de chuva dado que o chão está molhado não é a chance de o chão estar molhado dado que chove. As duas estão relacionadas pelo teorema de Bayes, e confundi-las é o erro mais comum no raciocínio sobre evidências.

A probabilidade condicional, portanto, não é simétrica, e é por isso que ela é escrita com a condição depois da barra, e não como um par sem ordem.
