# Infinitude dos Primos

**Teorema (Euclides):** Existem infinitos primos.

A demonstração é o argumento mais antigo do assunto que ainda é usado sem alterações, e é essencialmente uma prova por construção, e não por contradição: dada qualquer lista finita de primos, ela produz um número com um fator primo fora da lista. Nada sobre o tamanho da lista é suposto, então nenhuma lista finita pode ser completa. O que a demonstração *não* diz é que o número que ela constrói é primo; ela diz apenas que o número tem algum fator primo que é novo.

## A Construção de Euclides

### O Produto Mais Um
Dado qualquer conjunto finito de primos $\{p_1,\dots,p_k\}$, forme

$$N = p_1p_2\cdots p_k + 1$$

A construção tem um único objetivo: fazer com que a divisão por cada primo conhecido deixe resto 1. Se $p_i$ está na lista, então $p_i$ divide o produto $p_1\cdots p_k$, logo, módulo $p_i$, o número $N$ é 1. É tudo o que a demonstração precisa, e é por isso que o $+1$ não pode ser substituído por qualquer outra coisa que não seja ela mesma divisível por algum $p_i$.

### Um Novo Fator Primo
$N$ não é divisível por nenhum $p_i$ (deixa resto 1 na divisão por cada $p_i$). Portanto, ou $N$ é primo, ou $N$ tem um divisor primo que não está no conjunto. Em qualquer dos casos, existe um novo primo.

Os dois casos são exaustivos porque todo inteiro maior que 1 tem um divisor primo, o que é a metade de existência do teorema fundamental da aritmética. Se $N$ é ele mesmo primo, então $N$ é o novo primo. Se $N$ é composto, tome qualquer primo $q\mid N$: o argumento do resto exclui todos os primos da lista, logo $q$ está fora dela. Observe que a demonstração não diz qual dos casos ocorre, e não pode dizer, porque ambos acontecem.

Os números produzidos dessa forma são chamados de primoriais mais um, $p_k\#+1$, e crescem rápido: o produto dos primeiros $k$ primos é aproximadamente $e^{k\log k}$, então o décimo desses números já tem oito dígitos.

## Exemplo

Tome os primos 2, 3, 5: $N=2\cdot3\cdot5+1=31$. 31 não é divisível por 2, 3 ou 5; é primo e é um novo primo.

Tome os primos 2, 3, 5, 7: $N=2\cdot3\cdot5\cdot7+1=211$. 211 é primo.

Tome os primos 2, 3, 5, 7, 11, 13: $N=30031=59\times509$. Tanto 59 quanto 509 são novos primos que não estavam na lista original.

O último caso é o que vale a pena guardar, porque mostra a forma do teorema, e não sua conclusão. O número construído a partir dos seis primeiros primos é composto, e nenhum de seus fatores está na lista; o argumento nunca precisou que $N$ fosse primo, apenas que seus fatores fossem novos. Aplicar a construção novamente aos seis primos mais 59 e 509 produziria outro número, e assim por diante; cada passo acrescenta pelo menos um primo que não estava lá antes.

## Por Que Isso Prova a Infinitude

Se houvesse apenas finitos primos, a construção de Euclides aplicada à lista finita completa produziria um primo fora da lista, contradição.

Escrito por extenso, suponha que os primos sejam exatamente $p_1,\dots,p_k$, e seja $N=p_1\cdots p_k+1$. Todo primo divide o produto, então nenhum divide $N$, mas $N>1$ tem um divisor primo. O divisor é um primo que não é nenhum dos $p_i$, contradizendo a suposição de que a lista era completa. A hipótese é, portanto, falsa, o que é o teorema.

Dois fatos vizinhos merecem ser separados deste. O argumento não fornece nenhuma cota para o menor primo fora de uma lista dada e, de fato, o primeiro primo maior que $p_k$ pode ser bem menor que $N$. E a soma dos inversos dos primos diverge, o que é uma afirmação mais forte que a infinitude: ela diz que os primos são densos o suficiente para que seus inversos se acumulem, e não apenas que existem em quantidade ilimitada. A demonstração de Euclides não chega a essa conclusão, e a de Euler, que chega, é um argumento diferente, sobre produtos envolvendo primos.
