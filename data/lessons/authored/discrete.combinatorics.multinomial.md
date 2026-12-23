# Arranjos de um multiconjunto

## Quando as letras se repetem

Arranjar as letras de \(ABC\) dá \(3! = 6\) ordens, mas arranjar as letras de \(AAB\) dá 3: os dois \(A\)s são intercambiáveis, então cada ordem aparece duas vezes na lista das \(3! = 6\) permutações e essa duplicação deve ser dividida.

A regra geral divide pelo fatorial de cada grupo de itens idênticos. Um multiconjunto com \(k\) letras distintas, aparecendo \(n_1, n_2, \ldots, n_k\) vezes, tem

\[\frac{n!}{n_1!\, n_2! \cdots n_k!}\]

arranjos distintos, em que \(n = n_1 + n_2 + \cdots + n_k\).

## A fórmula multinomial

Essa expressão é o **coeficiente multinomial**, escrito \(\binom{n}{n_1, n_2, \ldots, n_k}\). Ele é igual a 1 apenas quando algum grupo contém todos os itens, e é igual a \(n!\) quando cada grupo tem um item.

A palavra \(AABBC\) tem \(n = 5\) letras, com dois \(A\)s, dois \(B\)s e um \(C\), então ela tem

\[\frac{5!}{2!\,2!\,1!} = \frac{120}{4} = 30\]

arranjos distintos.

## Exemplo resolvido

Para contar os rearranjos da palavra \(LEVEL\), primeiro conte as letras: dois \(L\)s, dois \(E\)s e um \(V\), então \(n = 5\) e

\[\frac{5!}{2!\,2!\,1!} = 30.\]

Uma verificação útil é listar o multiconjunto em duas ordens diferentes dos grupos: o denominador não depende da ordem em que os grupos são escritos, então 30 é a única resposta razoável, e uma resposta que mudasse com a ordem mostraria um erro na contagem, e não na fórmula.
