# Eventos independentes

Dois eventos são independentes quando saber que um deles ocorreu não altera a probabilidade do outro. A independência é uma afirmação sobre um modelo de probabilidade, não sobre se os eventos parecem não relacionados em um enunciado. A definição é curta, mas tem várias formas equivalentes, e cada uma é útil em um tipo diferente de questão.

## A regra do produto

Os eventos \(A\) e \(B\) são independentes exatamente quando

\[
P(A \text{ e } B) = P(A)P(B).
\]

A regra do produto é a definição. Se a probabilidade conjunta é igual ao produto das probabilidades marginais, então a ocorrência de um evento não traz informação sobre o outro. Se a probabilidade conjunta é maior que o produto, os eventos tendem a ocorrer juntos. Se é menor, eles tendem a se excluir mutuamente.

Um erro comum é verificar a regra do produto com decimais arredondados. A comparação deve ser feita com frações exatas ou com inteiros multiplicados em cruz, porque duas probabilidades que diferem por um erro de arredondamento podem parecer iguais. O gerador imprime frações por esse motivo.

## Condicionar não altera a probabilidade

A probabilidade condicional de \(A\) dado \(B\) é

\[
P(A \mid B) = \frac{P(A \text{ e } B)}{P(B)}.
\]

Quando \(A\) e \(B\) são independentes, substituir a regra do produto dá \(P(A \mid B) = P(A)\). Essa é a interpretação que a maioria das pessoas carrega: o evento condicionante não desloca a probabilidade.

A equivalência vale nos dois sentidos. Se \(P(A \mid B) = P(A)\) e \(P(B) > 0\), então a probabilidade conjunta se fatora e os eventos são independentes. Comparar uma probabilidade condicional com uma probabilidade marginal é, portanto, um teste completo de independência, não um diagnóstico aproximado.

## Recuperando uma interseção

Às vezes a questão fornece \(P(A)\), \(P(B)\) e \(P(A \text{ ou } B)\) em vez da interseção. A regra da adição a recupera:

\[
P(A \text{ e } B) = P(A) + P(B) - P(A \text{ ou } B).
\]

Uma vez conhecida a interseção, a regra do produto decide a independência. Esse caminho é comum quando os dados chegam como uma união, por exemplo quando uma pesquisa informa a proporção de pessoas que possuem um carro, a proporção que possui uma bicicleta e a proporção que possui pelo menos um dos dois.

A subtração deve ser feita exatamente. Uma união maior que a soma das duas marginais tornaria a interseção negativa, o que é impossível. Uma união igual à soma significa que os eventos são mutuamente exclusivos, e eventos mutuamente exclusivos com probabilidades positivas nunca são independentes. Vale lembrar dessa conexão entre exclusão mútua e dependência, porque as duas palavras são frequentemente confundidas.
