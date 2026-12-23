# Arranjos circulares

## Por que rotações são iguais

Organizar \(n\) pessoas ao redor de uma mesa redonda conta menos ordens do que organizá-las em uma fila, porque uma rotação da mesa inteira não é uma nova disposição. A fila tem \(n!\) ordens, e cada disposição à mesa é escrita por exatamente \(n\) delas, uma para cada pessoa que poderia ser contada como primeira.

## A regra (n-1)!

Dividindo as \(n!\) ordens da fila pelas \(n\) rotações, obtemos

\[(n-1)!\]

disposições ao redor da mesa. Quatro pessoas sentam-se de \(3! = 6\) maneiras distintas, e não de \(4! = 24\).

A mesma contagem responde a uma pergunta diferente sobre um ciclo: o número de colares distintos com \(n\) contas, todas diferentes, é \((n-1)!\), porque um colar é um círculo de contas e girar o colar não é uma mudança.

## Inversões e reflexões

Se uma disposição e sua imagem no espelho também são a mesma, dividimos por 2 também, o que só é permitido quando \(n \ge 3\), porque com duas pessoas o espelho de uma disposição é uma rotação dela e dividir por 2 contaria a única disposição como meia.

Seis pessoas podem sentar-se ao redor de uma mesa de \(5! = 120\) maneiras, e de \(120/2 = 60\) maneiras quando as reflexões são contadas como a mesma disposição.
