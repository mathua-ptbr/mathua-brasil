# Funções geradoras exponenciais

## Estruturas rotuladas

Uma função geradora ordinária codifica uma sequência colocando o coeficiente de x elevado a n na frente de x elevado a n. Isso é natural quando os objetos não são rotulados e a ordem importa apenas pelo tamanho.

Quando as n posições são rotuladas, a codificação natural divide o coeficiente por n fatorial. A série resultante é uma função geradora exponencial, e seus coeficientes contam estruturas rotuladas.

O denominador fatorial é uma contabilidade dos rótulos, não parte da contagem em si.

## Séries padrão

A série exponencial tem coeficiente um sobre n fatorial, então sua função geradora exponencial é e elevado a x. Multiplicar o expoente por k multiplica o n-ésimo coeficiente por k elevado a n.

A série geométrica um sobre um menos x tem coeficientes ordinários todos iguais a um, então, como função geradora exponencial, seu n-ésimo coeficiente é n fatorial.

Reconhecer essas séries padrão permite ler as contagens sem expandir cada termo.

## Produtos e seleções

Multiplicar funções geradoras exponenciais corresponde a rotular uma estrutura dividindo o conjunto de rótulos entre duas partes independentes. Esse é o análogo rotulado da regra do produto para funções geradoras ordinárias.

O coeficiente de x elevado a n sobre n fatorial em um produto é uma soma de escolhas binomiais, que é exatamente o número de maneiras de distribuir os rótulos.

Use funções geradoras exponenciais quando os objetos forem permutações, funções ou outros arranjos rotulados, e funções geradoras ordinárias quando apenas os tamanhos importarem.
