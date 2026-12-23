# As regras do produto e da soma

A contagem começa com duas regras que transformam uma descrição de escolhas em um número.

## A regra do produto

Se uma tarefa é feita em duas etapas, e a primeira etapa tem \(m\) resultados enquanto a segunda tem \(n\) resultados qualquer que tenha sido o resultado da primeira, então a tarefa tem \(m \times n\) resultados. Uma lanchonete com 3 tipos de pão e 4 tipos de recheio faz \(3 \times 4 = 12\) sanduíches, porque cada pão se combina com cada recheio.

A regra se estende a qualquer número de etapas: multiplique os resultados em cada etapa. Quatro camisas, 5 pares de calças e 2 chapéus dão \(4 \times 5 \times 2 = 40\) combinações de roupa.

## A regra da soma

Se uma tarefa é feita de uma entre várias maneiras *disjuntas*, e as maneiras têm \(m\) e \(n\) resultados sem nenhum contado duas vezes, então a tarefa tem \(m + n\) resultados. Uma viagem pode ser feita em 5 trens ou em 3 ônibus, e nenhum ônibus é um trem, então há \(5 + 3 = 8\) maneiras de viajar.

A palavra *disjuntas* carrega o trabalho. Se os dois conjuntos de resultados se sobrepusessem, a soma contaria os resultados compartilhados duas vezes, e a contagem precisaria da subtração que o princípio da inclusão-exclusão fornece.

## Usando as duas regras

A maioria dos problemas precisa das duas, e a ordem é o que torna o desenvolvimento legível. Para contar os códigos de 4 caracteres que começam com uma letra e terminam com um dígito: 26 escolhas para cada um dos três primeiros caracteres e 10 para o último, então a regra do produto dá \(26^3 \times 10 = 175.760\).

Quando um problema se divide em casos que não podem acontecer ao mesmo tempo, conte cada caso com a regra do produto e some os resultados com a regra da soma.
