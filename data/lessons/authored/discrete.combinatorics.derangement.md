# Desarranjos

## Definição

Um **desarranjo** de \(n\) objetos é um rearranjo no qual nenhum objeto permanece onde começou. Escrito \(!n\), ele conta os arranjos sem nenhum ponto fixo.

Para três objetos, as seis permutações contêm dois desarranjos, logo \(!3 = 2\). Para quatro, \(!4 = 9\), e a sequência continua \(2, 9, 44, 265, 1854\).

## A recorrência

Os desarranjos satisfazem

\[!n = (n-1)\left(!(n-1) + !(n-2)\right)\]

com \(!0 = 1\) e \(!1 = 0\). O raciocínio é acompanhar um objeto, digamos o primeiro: ele se move para uma das outras \(n-1\) posições e, então, ou o objeto que ele deslocou ocupa a primeira posição, restando \(!(n-2)\) desarranjos dos demais, ou isso não ocorre, restando \(!(n-1)\).

A recorrência calcula \(!n\) apenas com números inteiros, e é por isso que ela é a forma segura de obter a contagem para um \(n\) grande.

## Inclusão e exclusão

O mesmo número vem da contagem do que excluir. De \(n!\) permutações, subtraia aquelas que fixam pelo menos um objeto, some de volta aquelas que fixam pelo menos dois, e continue: a soma alternada sobre os subconjuntos de objetos fixos dá

\[!n = n!\sum_{k=0}^{n} \frac{(-1)^k}{k!}.\]

As duas descrições coincidem, e a soma revela algo que a recorrência esconde: para \(n \ge 1\), o valor de \(!n\) é o número inteiro mais próximo de \(n!/e\). É por isso que a razão \(!n/n!\) tende a \(1/e \approx 0,3679\) conforme \(n\) cresce.
