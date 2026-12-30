# Otimização: cercas

Um problema de cerca fixa a quantidade de cerca e pede a maior área cercada. A restrição reduz o problema a uma variável.

## Escrevendo a restrição

Um cercado junto a um rio precisa de cerca em três lados. Se os dois lados perpendiculares têm comprimento \(x\), o lado paralelo tem comprimento \(P-2x\).

A restrição é o comprimento total da cerca. Ela elimina uma variável da fórmula da área.

O lado do rio é livre, e é por isso que apenas três lados aparecem.

## A função da área

A área é \(A=x(P-2x)\). É uma parábola com concavidade para baixo em \(x\).

O máximo ocorre no vértice, onde a derivada é zero.

Os extremos do intervalo viável dão área zero, então o vértice é o máximo.

## As dimensões ótimas

Derivando, obtém-se \(P-4x=0\), logo \(x=P/4\). O lado paralelo é \(P/2\).

O cercado ótimo tem o dobro do comprimento da largura na direção perpendicular. A área máxima é \(P^2/8\).

Dobrar a cerca disponível quadruplica a área máxima, o que é uma verificação de coerência útil.
